-- reading_log.sql — kapanmış okumalar (Faz 17A-1): bitirilen ve yarım bırakılan okumaların günlüğü.
-- Durum günlükten türetilmez (kavram 3); günlüğü yalnız internal/library servisi yazar.
-- Her sorgu user_id ile süzülür: başkasının kaydı "yok" görünür → 404 (IDOR yok).

-- name: InsertReadingLog :exec
INSERT INTO reading_log (user_id, book_id, edition_id, outcome, unit, progress, total_pages, started_on, ended_on)
VALUES (sqlc.arg('user_id'), sqlc.arg('book_id'), sqlc.narg('edition_id'), sqlc.arg('outcome'),
        sqlc.narg('unit'), sqlc.narg('progress'), sqlc.narg('total_pages'), sqlc.narg('started_on'),
        sqlc.narg('ended_on'));

-- Kitap sayfasındaki geçmiş, en yeni önce. LIMIT bir emniyet: bir kitabın yüz kapanmış okuması
-- gerçekçi değil; sayfalama gerekirse ayrı karar.
-- name: ListReadingLog :many
SELECT * FROM reading_log
WHERE user_id = $1 AND book_id = $2
ORDER BY created_at DESC, id DESC
LIMIT 100;

-- "Devam et" (resume): en son kapanan okuma. Servis sonucu ABANDONED ise geri açar ve satırı
-- siler; son kayıt FINISHED ise ya da hiç yoksa (Faz 15'ten kalan yarım bırakma) baştan başlatır.
-- name: LatestReadingLog :one
SELECT * FROM reading_log
WHERE user_id = $1 AND book_id = $2
ORDER BY created_at DESC, id DESC
LIMIT 1
FOR UPDATE;

-- Günlük kaydı hangi kitabın? Servis önce bunu kilitsiz okur, sonra o kitabın raf kilidini alır,
-- en son satırı kilitler: komutlarla AYNI kilit sırası (raf → günlük), yoksa "Devam et" ile
-- "geçmişten sil" birbirini bekleyip kilitlenebilirdi (deadlock).
-- name: GetReadingLog :one
SELECT * FROM reading_log WHERE id = $1 AND user_id = $2;

-- Tarih düzeltmesi: servis kilitli satırın üstüne yalnız gönderilen alanları uygular.
-- name: LockReadingLog :one
SELECT * FROM reading_log WHERE id = $1 AND user_id = $2 FOR UPDATE;

-- Bitiş başlangıçtan önceyse tablonun CHECK'i reddeder (servis önce kendisi 400 der).
-- name: UpdateReadingLogDates :one
UPDATE reading_log
SET started_on = sqlc.narg('started_on'), ended_on = sqlc.narg('ended_on')
WHERE id = sqlc.arg('id') AND user_id = sqlc.arg('user_id')
RETURNING *;

-- 0 satır = yok ya da başkasının → 404.
-- name: DeleteReadingLog :execrows
DELETE FROM reading_log WHERE id = $1 AND user_id = $2;

-- OKUMA ÖZETİ (Faz 20). Özet saklanmaz, her istekte buradan türetilir: bir bitiş günü düzeltilince
-- toplam kendiliğinden değişir. Yalnız BİTEN okumalar sayılır (yarım bırakılan hiçbir sayıya girmez).
-- Yıl aralığı kolona fonksiyon uygulamadan yazılır (ended_on >= yıl başı AND < sonraki yıl başı).
-- ended_on bir takvim günüdür ve "bugün"ü istemci söyler: yıl sınırı okurun kendi gününe göredir.

-- Tek satır, üç sayı. Tekrar okuma finished_count'ta iki, distinct_books'ta bir sayılır.
-- undated: bitiş günü bilinmeyen ("zaten okudum") okumalar; yıla bağlanamaz, BÜTÜN zamanların sayısı.
-- name: ReadingStatsTotals :one
SELECT count(*) FILTER (WHERE ended_on >= make_date(sqlc.arg('year')::int, 1, 1)
                          AND ended_on < make_date(sqlc.arg('year')::int + 1, 1, 1)) AS finished_count,
       count(DISTINCT book_id) FILTER (WHERE ended_on >= make_date(sqlc.arg('year')::int, 1, 1)
                                         AND ended_on < make_date(sqlc.arg('year')::int + 1, 1, 1)) AS distinct_books,
       count(*) FILTER (WHERE ended_on IS NULL) AS undated_finished_count
FROM reading_log
WHERE user_id = sqlc.arg('user_id') AND outcome = 'FINISHED';

-- Yalnız okuması olan aylar döner; 12 elemanlı diziyi (boş ay = 0) depo doldurur.
-- name: ReadingStatsByMonth :many
SELECT EXTRACT(MONTH FROM ended_on)::int AS month, count(*) AS finished
FROM reading_log
WHERE user_id = sqlc.arg('user_id') AND outcome = 'FINISHED'
  AND ended_on >= make_date(sqlc.arg('year')::int, 1, 1)
  AND ended_on < make_date(sqlc.arg('year')::int + 1, 1, 1)
GROUP BY 1
ORDER BY 1;

-- Yıl seçicinin seçenekleri: bitiş günü bilinen biten okuması olan yıllar, yeniden eskiye.
-- name: ReadingStatsYears :many
SELECT DISTINCT EXTRACT(YEAR FROM ended_on)::int AS year
FROM reading_log
WHERE user_id = sqlc.arg('user_id') AND outcome = 'FINISHED' AND ended_on IS NOT NULL
ORDER BY 1 DESC;

-- O yıl bitenler, en yeni önce. Kitap arşivlenmiş olabilir (in_catalog = false): okuma yine sayılır,
-- arayüz bağlantı vermez. LIMIT'i çağıran verir (tavan + 1: listenin kesildiği böyle anlaşılır).
-- name: ListFinishedInYear :many
SELECT rl.id, rl.started_on, rl.ended_on,
       b.id AS book_id, b.title, b.slug, b.author, b.cover_url,
       (b.status = 'APPROVED')::boolean AS in_catalog
FROM reading_log rl
JOIN book_view b ON b.id = rl.book_id
WHERE rl.user_id = sqlc.arg('user_id') AND rl.outcome = 'FINISHED'
  AND rl.ended_on >= make_date(sqlc.arg('year')::int, 1, 1)
  AND rl.ended_on < make_date(sqlc.arg('year')::int + 1, 1, 1)
ORDER BY rl.ended_on DESC, rl.id DESC
LIMIT sqlc.arg('limit');
