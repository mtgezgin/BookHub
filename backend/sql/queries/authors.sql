-- authors.sql — yazar kayıtları ve kitap ↔ yazar ilişkisi (Faz 19A; tablolar 0021_authors.sql'de).

-- HERKESE AÇIK yazar sayfası. book_count yalnız YAYINDAKİ kitapları sayar ve sıfırsa satır dönmez:
-- yalnız onaylanmamış (ya da arşivlenmiş) kitabı olan yazarın sayfası 404'tür. Yoksa bekleyen bir
-- önerinin yazarı, adresi tahmin eden herkese görünürdü (GetApprovedBook'taki kuralın aynısı).
-- Sayım book_authors_author_idx (author_id, book_id) üzerinden; kitap satırına yalnız statü için gidilir.
-- Edebiyat (Faz 19B) yoksa iki alan da NULL'dır. Yayında kitabı olan yazarın edebiyatı da boş
-- değildir (en az bu yazar ve kitapları var), yani bağlantı her zaman açılan bir sayfaya gider.
-- name: GetPublicAuthor :one
SELECT a.id, a.name, a.slug, a.bio, c.book_count,
       l.name AS literature_name, l.slug AS literature_slug
FROM authors a
LEFT JOIN literatures l ON l.id = a.literature_id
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
-- NEDEN `mine` MATERIALIZED: sıralama ve LIMIT yazarın kitaplarıyla aynı sorgu düzeyinde olunca
-- planlayıcı, kitabı çok ama katalogun küçük bir parçası olan yazarda "en yeniler" index'inde yürüyüp
-- her kitapta yazarı aramayı seçiyor (500 bin kitapta 865–1.155 kitaplı yazar: 30–34 ms; 16c'deki
-- "nadir tür" tuzağı). Çit, önce yazarın kitaplarını (book_authors_author_idx) okutur; maliyet yazarın
-- kitap sayısıyla sınırlı kalır: aynı yazarlarda 2–6 ms, en çok kitaplı yazarda (3.113) 11 ms.
-- Bedeli: o tek yazarın ilk sayfası 4 → 11 ms (Faz 19A adım 5 ölçümü).
-- name: ListBooksByAuthor :many
WITH mine AS MATERIALIZED (
    SELECT b.id, b.created_at
    FROM book_authors ba
    JOIN books b ON b.id = ba.book_id
    WHERE ba.author_id = sqlc.arg('author_id') AND b.status = 'APPROVED'
), page AS (
    SELECT m.id, m.created_at
    FROM mine m
    ORDER BY m.created_at DESC, m.id DESC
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
-- NEDEN unnest(string_to_array) (taşımadaki regexp_split_to_table değil): planlayıcı o fonksiyonun
-- kaç satır döneceğini bilmez (1000 varsayar) ve author_names'in TAMAMINI okuyup karma birleştirme
-- kurar; dizinin boyunu ise bilir ve her adı birincil anahtardan arar. 52 bin yazarda 12,6 → 0,1 ms
-- (Faz 19A adım 5 ölçümü). Düz ayırıcıda ikisi aynı parçaları verir.
-- name: MatchAuthorNames :many
SELECT p.ord::int AS ord, btrim(p.raw)::text AS name, an.author_id
FROM unnest(string_to_array(sqlc.arg('author')::text, ',')) WITH ORDINALITY AS p(raw, ord)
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

-- Kısmi güncelleme: NULL = dokunma (UpdateBookDetails'teki desen). Edebiyat (Faz 19B) NULL'a da
-- çekilebildiği için ayrı bir bayrakla gelir: set_literature true ise literature_id yazılır (NULL =
-- edebiyatsız), false ise dokunulmaz.
-- name: UpdateAuthor :one
UPDATE authors
SET name          = COALESCE(sqlc.narg('name'), name),
    slug          = COALESCE(sqlc.narg('slug'), slug),
    bio           = COALESCE(sqlc.narg('bio'), bio),
    literature_id = CASE WHEN sqlc.arg('set_literature')::boolean THEN sqlc.narg('literature_id') ELSE literature_id END,
    updated_at    = now()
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
