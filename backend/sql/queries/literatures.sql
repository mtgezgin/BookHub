-- literatures.sql — edebiyat sayfaları (Faz 19B). Herkese açık okumalar.
--
-- GÖRÜNÜRLÜK: her sayım ve liste yalnız YAYINDAKİ (APPROVED) kitaplara bakar. Yayında kitabı olan
-- yazarı kalmamış edebiyat listelenmez ve sayfası 404'tür (yazar sayfasındaki kuralın aynısı).

-- Bütün edebiyatlar, yazar ve kitap sayılarıyla. TEK gruplu sorgu: edebiyat başına ayrı sayım
-- (LATERAL) 500 bin kitapta 1.032 ms, bu biçim 235–270 ms (spec 19B adım 3). Yine de pahalı; sonuç
-- süreç içinde 60 sn tutulur (internal/literatures) ve tek edebiyatın sayfası da oradan okunur.
-- Ortak yazarlı kitap edebiyatta BİR kez sayılır (count DISTINCT). Sıra katlanmış ada göre:
-- veritabanının harf sırası ayarından bağımsız ("İngiliz", "Italyan"dan önce değil, "i" ile).
-- name: ListLiteratures :many
SELECT l.id, l.name, l.slug, l.description, c.author_count, c.book_count
FROM literatures l
JOIN (
    SELECT a.literature_id,
           count(DISTINCT a.id)       AS author_count,
           count(DISTINCT ba.book_id) AS book_count
    FROM authors a
    JOIN book_authors ba ON ba.author_id = a.id
    JOIN books b ON b.id = ba.book_id
    WHERE a.literature_id IS NOT NULL AND b.status = 'APPROVED'
    GROUP BY a.literature_id
) c ON c.literature_id = l.id
ORDER BY search_fold(l.name) ASC, l.id ASC;

-- Edebiyatın yazarları, ada göre; id ikincil anahtar (kararlı sayfalama). Yalnız yayında kitabı
-- olan yazarlar. Önce sayfa seçilir (authors_literature_idx sıralı okunur: literature_id, name, id),
-- kitap sayısı yalnız o sayfanın yazarları için hesaplanır. Sayımla birlikte sıralamak 15.600
-- yazarlı edebiyatta 49 ms, bu biçim 0,6 ms.
-- name: ListAuthorsByLiterature :many
WITH page AS (
    SELECT a.id, a.name, a.slug
    FROM authors a
    WHERE a.literature_id = sqlc.arg('literature_id')::bigint
      AND EXISTS (
          SELECT 1 FROM book_authors ba
          JOIN books b ON b.id = ba.book_id
          WHERE ba.author_id = a.id AND b.status = 'APPROVED'
      )
    ORDER BY a.name, a.id
    LIMIT sqlc.arg('limit') OFFSET sqlc.arg('offset')
)
SELECT p.id, p.name, p.slug,
       (SELECT count(*) FROM book_authors ba
        JOIN books b ON b.id = ba.book_id
        WHERE ba.author_id = p.id AND b.status = 'APPROVED')::bigint AS book_count
FROM page p
ORDER BY p.name, p.id;

-- Edebiyatın yayındaki kitapları (yazarlarından en az biri o edebiyatta), en yeni önce; id ikincil
-- anahtar. EXISTS: iki yazarı da aynı edebiyatta olan kitap bir kez gelir.
--
-- BİÇİM, ListBooksByAuthor'ın TERSİ ve bilerek: orada küme önce toplanır (MATERIALIZED), burada
-- planlayıcı serbest bırakılır. Edebiyat bir yazardan çok daha büyük olabilir; kümeyi toplamak
-- 136 bin kitaplı edebiyatta 240 ms sürer, en yeniler index'inde yürümek 0,4 ms. Küçük edebiyatta
-- planlayıcı kendiliğinden yazarlardan başlar (uygulama plan_cache_mode = force_custom_plan ile
-- çalışır, her çağrı gerçek kimliğe göre planlanır). Ölçülen en kötü durum 32 ms (24 bin kitaplı
-- edebiyat, 11. sayfa); tablo spec 19B adım 3'te.
-- name: ListBooksByLiterature :many
WITH page AS (
    SELECT b.id, b.created_at
    FROM books b
    WHERE b.status = 'APPROVED'
      AND EXISTS (
          SELECT 1 FROM book_authors ba
          JOIN authors a ON a.id = ba.author_id
          WHERE ba.book_id = b.id AND a.literature_id = sqlc.arg('literature_id')::bigint
      )
    ORDER BY b.created_at DESC, b.id DESC
    LIMIT sqlc.arg('limit') OFFSET sqlc.arg('offset')
)
SELECT sqlc.embed(v) FROM page p
JOIN book_view v ON v.id = p.id
ORDER BY p.created_at DESC, p.id DESC;

-- Yönetici yazımları (Faz 19B adım 4). Ad katlanmış hâliyle, adres olduğu gibi benzersiz (0022).

-- name: CreateLiterature :one
INSERT INTO literatures (name, slug, description) VALUES ($1, $2, $3)
RETURNING *;

-- Kısmi güncelleme: NULL = dokunma.
-- name: UpdateLiterature :one
UPDATE literatures
SET name        = COALESCE(sqlc.narg('name'), name),
    slug        = COALESCE(sqlc.narg('slug'), slug),
    description = COALESCE(sqlc.narg('description'), description),
    updated_at  = now()
WHERE id = sqlc.arg('id')
RETURNING *;

-- Yöneticinin seçim listesi: boş edebiyatlar da (herkese açık liste onları göstermez).
-- name: ListAllLiteratures :many
SELECT id, name, slug, description, created_at, updated_at
FROM literatures
ORDER BY search_fold(name) ASC, id ASC;
