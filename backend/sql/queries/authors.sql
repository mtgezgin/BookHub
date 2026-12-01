-- authors.sql — yazar kayıtları ve kitap ↔ yazar ilişkisi (Faz 19A; tablolar 0021_authors.sql'de).

-- HERKESE AÇIK yazar sayfası. book_count yalnız YAYINDAKİ kitapları sayar ve sıfırsa satır dönmez:
-- yalnız onaylanmamış (ya da arşivlenmiş) kitabı olan yazarın sayfası 404'tür. Yoksa bekleyen bir
-- önerinin yazarı, adresi tahmin eden herkese görünürdü (GetApprovedBook'taki kuralın aynısı).
-- Sayım book_authors_author_idx (author_id, book_id) üzerinden; kitap satırına yalnız statü için gidilir.
-- name: GetPublicAuthor :one
SELECT a.id, a.name, a.slug, a.bio, c.book_count
FROM authors a
CROSS JOIN LATERAL (
    SELECT count(*) AS book_count
    FROM book_authors ba
    JOIN books b ON b.id = ba.book_id
    WHERE ba.author_id = a.id AND b.status = 'APPROVED'
) c
WHERE a.slug = $1
  AND c.book_count > 0;

-- Yazarın yayındaki kitapları, en yeni önce; id ikincil anahtar (kararlı sayfalama).
-- Katalogdaki "önce kimlik, sonra görünüm" kalıbı (books.sql ListBooks): sayfa dar tablolarda
-- seçilir, book_view'a yalnız o sayfanın satırları için gidilir.
-- name: ListBooksByAuthor :many
WITH page AS (
    SELECT b.id, b.created_at
    FROM book_authors ba
    JOIN books b ON b.id = ba.book_id
    WHERE ba.author_id = sqlc.arg('author_id') AND b.status = 'APPROVED'
    ORDER BY b.created_at DESC, b.id DESC
    LIMIT sqlc.arg('limit') OFFSET sqlc.arg('offset')
)
SELECT sqlc.embed(v) FROM page p
JOIN book_view v ON v.id = p.id
ORDER BY p.created_at DESC, p.id DESC;

-- Bir kitabın yazarları, kapaktaki sırayla (kitap detayı için). Kitabın statüsüne bakmaz: çağıran
-- kitabı zaten görünürlük kuralından geçirerek okumuştur.
-- name: ListAuthorsForBook :many
SELECT a.id, a.name, a.slug
FROM book_authors ba
JOIN authors a ON a.id = ba.author_id
WHERE ba.book_id = $1
ORDER BY ba.position;

-- ---------------------------------------------------------------------------------------------
-- YAZMA YOLU (adım 3). Kitap ↔ yazar ilişkisine dokunan her şey internal/authors'taki
-- fonksiyonlardan geçer ve books.author metnini AYNI işlemde yeniden üretir (spec K2).
-- ---------------------------------------------------------------------------------------------

-- Bir yazar metnini adlara böler ve her adı kayıtlı yazımlarla eşler (spec K3). Kural 0021'deki
-- taşımanın aynısı: virgülden böl, baştaki ve sondaki boşluğu at, katlanınca boş kalan parçayı
-- atla, search_fold'u aynı olan yazım aynı yazardır. Eşleşmeyen adda author_id NULL döner.
-- Benzerlik (bulanık) eşlemesi BİLEREK yok: yanlış kişiye bağlamak, bağlamamaktan kötüdür.
-- name: MatchAuthorNames :many
SELECT p.ord::int AS ord, btrim(p.raw)::text AS name, an.author_id
FROM regexp_split_to_table(sqlc.arg('author')::text, ',') WITH ORDINALITY AS p(raw, ord)
LEFT JOIN author_names an ON an.name_fold = search_fold(p.raw)
WHERE length(search_fold(p.raw)) > 0
ORDER BY p.ord;

-- name: CountBookAuthors :one
SELECT count(*) FROM book_authors WHERE book_id = $1;

-- name: ClearBookAuthors :exec
DELETE FROM book_authors WHERE book_id = $1;

-- Sıra dizideki yerdir (WITH ORDINALITY 1'den sayar). Olmayan yazar kimliği FK ihlalidir (23503).
-- name: AddBookAuthors :exec
INSERT INTO book_authors (book_id, author_id, position)
SELECT sqlc.arg('book_id')::bigint, t.author_id, t.ord::smallint
FROM unnest(sqlc.arg('author_ids')::bigint[]) WITH ORDINALITY AS t(author_id, ord);

-- Kitabın author metnini yazar kayıtlarından yeniden üretir: adlar kapak sırasıyla, ", " ile.
-- Metin zaten aynıysa satıra dokunmaz (arama belgesinin tetikleyicisi boşuna çalışmasın).
-- Yazarı olmayan kitapta hiçbir şey yapmaz: metin okurun yazdığı hâliyle kalır.
-- name: SyncBookAuthorText :exec
UPDATE books b
SET author = x.names, updated_at = now()
FROM (
    SELECT string_agg(a.name, ', ' ORDER BY ba.position) AS names
    FROM book_authors ba
    JOIN authors a ON a.id = ba.author_id
    WHERE ba.book_id = sqlc.arg('book_id')
) x
WHERE b.id = sqlc.arg('book_id') AND x.names IS NOT NULL AND b.author IS DISTINCT FROM x.names;

-- Bir yazarın adı değişince: o yazarın geçtiği BÜTÜN kitapların metni (ortak yazarlılar dahil).
-- name: SyncAuthorTextForAuthor :exec
UPDATE books b
SET author = x.names, updated_at = now()
FROM (
    SELECT ba.book_id, string_agg(a.name, ', ' ORDER BY ba.position) AS names
    FROM book_authors ba
    JOIN authors a ON a.id = ba.author_id
    WHERE ba.book_id IN (SELECT o.book_id FROM book_authors o WHERE o.author_id = sqlc.arg('author_id'))
    GROUP BY ba.book_id
) x
WHERE b.id = x.book_id AND b.author IS DISTINCT FROM x.names;

-- name: AuthorSlugExists :one
SELECT EXISTS (SELECT 1 FROM authors WHERE slug = $1);

-- name: CreateAuthor :one
INSERT INTO authors (name, slug, bio) VALUES ($1, $2, $3)
RETURNING *;

-- Yazım satırı; name_fold sunucuda hesaplanır (tek tanım: search_fold). Aynı katlanmış ad başka
-- bir satırda varsa birincil anahtar ihlali (23505).
-- name: AddAuthorName :exec
INSERT INTO author_names (name_fold, author_id, name)
VALUES (search_fold(sqlc.arg('name')::text), sqlc.arg('author_id'), sqlc.arg('name'));

-- Bir yazımın sahibi (yoksa satır dönmez).
-- name: AuthorIDByName :one
SELECT author_id FROM author_names WHERE name_fold = search_fold(sqlc.arg('name')::text);

-- Yönetici okuması ve düzenleme kilidi: yayında kitabı olsun olmasın.
-- name: LockAuthor :one
SELECT * FROM authors WHERE id = $1 FOR UPDATE;

-- Kısmi güncelleme: NULL = dokunma (UpdateBookDetails'teki desen).
-- name: UpdateAuthor :one
UPDATE authors
SET name       = COALESCE(sqlc.narg('name'), name),
    slug       = COALESCE(sqlc.narg('slug'), slug),
    bio        = COALESCE(sqlc.narg('bio'), bio),
    updated_at = now()
WHERE id = sqlc.arg('id')
RETURNING *;

-- Yönetici araması (moderasyonda "var olan yazarı seç"): katlanmış adın içinde geçen metin; yazım
-- çeşitleri de aranır. Katlanmış metinde % ve _ kalmaz (noktalama boşluğa döner), joker olamaz.
-- Sıra taraması: yazar tablosu küçük ve bu uç yalnız yöneticiye açık.
-- name: SearchAuthors :many
SELECT a.id, a.name, a.slug
FROM authors a
WHERE EXISTS (
    SELECT 1 FROM author_names n
    WHERE n.author_id = a.id AND n.name_fold LIKE '%' || search_fold(sqlc.arg('query')::text) || '%'
)
ORDER BY a.name, a.id
LIMIT sqlc.arg('limit');
