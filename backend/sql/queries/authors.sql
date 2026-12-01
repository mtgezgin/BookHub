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
