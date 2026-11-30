-- 0020_review_doc_required.sql — incelemenin belgesi zorunlu olur (Faz 17C adım 8, #141). DARALTMA.
--
-- NE: 0019 body_doc'u boş olabilir eklemişti ("belgesi yok, body'den çevrilir"). Burada belgesi
-- olmayan satırlar KALICI olarak çevrilir ve kolon NOT NULL olur. Bundan sonra okuyan kod çeviri
-- yapmaz; her incelemenin belgesi veritabanındadır.
--
-- ÇEVİRİ, okurken yapılan çevirinin (richtext.FromPlain) SQL'deki aynısıdır:
--   - satır sonları "\n"e iner (\r\n ve tek \r);
--   - her satır bir paragraf; boş satır içeriksiz paragraf;
--   - sekme dışındaki denetim karakterleri (Unicode Cc: U+0001–U+001F, U+007F–U+009F) atılır;
--   - has_spoiler ise her metin düğümü spoiler işareti alır.
-- İki çevirinin aynı belgeyi ürettiği migrate_0020_integration_test.go'da FromPlain'e karşı sınanır.
-- body ve has_spoiler DEĞİŞMEZ (spec karar 5: belgeden türetilmiş hâlleri olarak kalırlar).
--
-- GERİYE UYUM: şu an canlıda çalışan kod (17C) her yazımda belgeyi de yazar (eski gövdeyle gelen
-- isteği bile belgeye çevirir), bu yüzden NOT NULL onu kırmaz; o kodun sorgu metinleri testte
-- 0020'den sonra çalıştırılır. Kırılan tek şey belgesiz INSERT'tir: onu yalnız 0018 dönemi kod yapardı
-- ve o kod 2026-11-28'den beri canlıda değil.
--
-- KİLİT: UPDATE yalnız belgesiz satırlara dokunur (canlıda en çok birkaç satır). SET NOT NULL tabloyu
-- bir kez tarar; reviews küçük. reviews_body_doc_is_object kısıtı (0019) yerinde kalır: "IS NULL OR"
-- dalı artık hiç gerçekleşmez ama kısıtı yeniden kurmak ikinci bir tarama demek.

-- +goose Up
SET LOCAL lock_timeout = '5s';

UPDATE reviews r
SET body_doc = jsonb_build_object('type', 'doc', 'content', (
    -- Paragraf bir kez kurulur; içerik (satır boş değilse) ve spoiler işareti (varsa) `||` ile eklenir.
    SELECT jsonb_agg(
               jsonb_build_object('type', 'paragraph') || CASE
                   WHEN length(l.line) = 0 THEN '{}'::jsonb
                   ELSE jsonb_build_object('content', jsonb_build_array(
                       jsonb_build_object('type', 'text', 'text', l.line) || CASE
                           WHEN r.has_spoiler
                               THEN jsonb_build_object('marks', jsonb_build_array(jsonb_build_object('type', 'spoiler')))
                           ELSE '{}'::jsonb
                       END))
               END
               ORDER BY l.n)
    FROM (
        SELECT s.n, regexp_replace(s.raw, '[\u0001-\u0008\u000B-\u001F\u007F-\u009F]', '', 'g') AS line
        FROM regexp_split_to_table(replace(replace(r.body, E'\r\n', E'\n'), E'\r', E'\n'), E'\n')
             WITH ORDINALITY AS s(raw, n)
    ) l
))
WHERE r.body_doc IS NULL;

ALTER TABLE reviews ALTER COLUMN body_doc SET NOT NULL;

-- +goose Down
-- Belgeler yerinde kalır: geri dönüş yalnız zorunluluğu kaldırır (0019'un hâli). Çevrilen satırları
-- yeniden "belgesiz" yapmak mümkün değil ve gerekli de değil; okurken çeviri aynı belgeyi üretirdi.
SET LOCAL lock_timeout = '5s';

ALTER TABLE reviews ALTER COLUMN body_doc DROP NOT NULL;
