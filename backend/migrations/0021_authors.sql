-- 0021_authors.sql — yazar ayrı bir kayıt olur (Faz 19A adım 1, #144). GENİŞLETME.
--
-- NE: yazar bugüne kadar kitabın içinde düz metindi (books.author). Burada üç tablo gelir:
--   authors       yazarın kendisi (ad, sayfa adresi, biyografi)
--   author_names  yazarın adı ve yazım çeşitleri; eşleme anahtarı search_fold(name) (0014)
--   book_authors  kitap–yazar ilişkisi, kapaktaki sırayla (çoka çok)
-- ve yayına girmiş kitapların (APPROVED, ARCHIVED) yazar metni bu tablolara taşınır.
--
-- books.author'A DOKUNULMAZ (spec K2): metin, yazar kayıtlarından üretilen bir kopya olarak kalır;
-- arama belgesi (book_search), book_view ve bütün liste sorguları onu okumaya devam eder.
--
-- TAŞIMA KURALI:
--   - metin virgülden bölünür; her parça bir yazar adıdır (baştaki ve sondaki boşluk atılır);
--   - search_fold'u aynı olan adlar AYNI yazardır ("ORHAN KEMAL" = "Orhan Kemal"); kayda geçen yazım,
--     en küçük kimlikli kitaptaki yazımdır;
--   - katlanınca boş kalan parça (", ," ya da yalnız noktalama) atlanır;
--   - aynı kitapta iki kez geçen yazar bir kez bağlanır; sıra ilk geçtiği yerdir.
-- Adında virgül olan TEK kişi ("Brooks, Frederick P.") iki kişiye bölünür. Canlıdaki 45 yazar
-- metninde böyle bir yazım yok (2026-12-01'de bakıldı); test bu davranışı belgeler.
--
-- NEDEN YALNIZ YAYINA GİRMİŞ KİTAPLAR: bekleyen ve reddedilen önerilerdeki yazar metni okurun
-- yazdığı, kimsenin bakmadığı metindir. Onlardan kayıt açılsaydı sonraki öneriler o kayıtlarla
-- eşleşirdi (spec K3). Bekleyen önerinin yazarı onay sırasında yöneticinin önünde çözülür.
--
-- SLUG: internal/slug.Make'in SQL'deki karşılığı (NFD ayrıştırma, birleşik işaretleri atma, özel
-- harfler, ASCII dışı her şey tire). lower() BİLEREK yok: Türkçe yerel ayarlı bir veritabanında
-- lower('I') = 'ı' olurdu; büyük harfler translate ile iner. İki kuralın aynı sonucu verdiği
-- migrate_0021_integration_test.go'da slug.Make'e karşı sınanır. Farklar: slug boş kalırsa (Latin
-- olmayan ad) 'yazar' kullanılır; 100 karakterden uzunsa kesilir (kelime sınırı aranmaz).
-- Çakışan slug sayı alır ("strasse", "strasse-2"); sıra katlanmış ada göre, yani kararlıdır.
--
-- GERİYE UYUM: yalnız yeni tablolar. Şu an canlıda çalışan kod onları bilmez; kitap ekleme sorgusu
-- testte 0021'den sonra çalıştırılır. Bu migration ile yeni kodun yayını arasında eski kodla
-- yayına alınan kitap yazarsız kalır; daraltma migration'ı taşımayı bir kez daha koşar (19C).
--
-- KİLİT: books yalnız okunur. Tablolar yeni, kilit beklemez.

-- +goose Up
SET LOCAL lock_timeout = '5s';

CREATE TABLE authors (
    id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name       text NOT NULL CHECK (length(btrim(name)) > 0),
    slug       text NOT NULL UNIQUE CHECK (slug ~ '^[a-z0-9]+(-[a-z0-9]+)*$' AND length(slug) <= 120),
    bio        text NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

-- name_fold birincil anahtar: aynı yazım iki yazara ait olamaz; eşleme tek index'ten okunur.
CREATE TABLE author_names (
    name_fold text PRIMARY KEY CHECK (length(name_fold) > 0),
    author_id bigint NOT NULL REFERENCES authors (id) ON DELETE CASCADE,
    name      text NOT NULL
);
CREATE INDEX author_names_author_idx ON author_names (author_id);

-- ON DELETE RESTRICT: kitabı olan yazar silinemez. Kitap silinirse ilişkisi de gider.
CREATE TABLE book_authors (
    book_id   bigint NOT NULL REFERENCES books (id) ON DELETE CASCADE,
    author_id bigint NOT NULL REFERENCES authors (id) ON DELETE RESTRICT,
    position  smallint NOT NULL CHECK (position >= 1),
    PRIMARY KEY (book_id, author_id),
    UNIQUE (book_id, position)
);
-- "Bu yazarın kitapları" sorgusu için (birincil anahtar book_id ile başlar, bu yönde işe yaramaz).
CREATE INDEX book_authors_author_idx ON book_authors (author_id, book_id);

-- +goose StatementBegin
DO $$
DECLARE
    rec     record;
    cand    text;
    n       integer;
    new_id  bigint;
BEGIN
    CREATE TEMP TABLE m0021_parts ON COMMIT DROP AS
    SELECT b.id AS book_id, p.ord, btrim(p.raw) AS name, search_fold(p.raw) AS fold
    FROM books b
    CROSS JOIN LATERAL regexp_split_to_table(b.author, ',') WITH ORDINALITY AS p(raw, ord)
    WHERE b.status IN ('APPROVED', 'ARCHIVED')
      AND length(search_fold(p.raw)) > 0;

    FOR rec IN
        SELECT f.fold, f.name,
               COALESCE(NULLIF(rtrim(left(btrim(regexp_replace(
                   translate(
                       replace(replace(replace(replace(replace(
                           regexp_replace(normalize(f.name, NFD), '[\u0300-\u036f]', '', 'g'),
                           'ß', 'ss'), 'æ', 'ae'), 'Æ', 'ae'), 'œ', 'oe'), 'Œ', 'oe'),
                       'ıøØłŁđĐABCDEFGHIJKLMNOPQRSTUVWXYZ',
                       'ioollddabcdefghijklmnopqrstuvwxyz'),
                   '[^a-z0-9]+', '-', 'g'), '-'), 100), '-'), ''), 'yazar') AS base
        FROM (SELECT DISTINCT ON (fold) fold, name FROM m0021_parts ORDER BY fold, book_id, ord) f
        ORDER BY f.fold
    LOOP
        cand := rec.base;
        n := 1;
        WHILE EXISTS (SELECT 1 FROM authors a WHERE a.slug = cand) LOOP
            n := n + 1;
            cand := rec.base || '-' || n;
        END LOOP;
        INSERT INTO authors (name, slug) VALUES (rec.name, cand) RETURNING id INTO new_id;
        INSERT INTO author_names (name_fold, author_id, name) VALUES (rec.fold, new_id, rec.name);
    END LOOP;

    INSERT INTO book_authors (book_id, author_id, position)
    SELECT x.book_id, x.author_id, row_number() OVER (PARTITION BY x.book_id ORDER BY x.ord)
    FROM (
        SELECT p.book_id, an.author_id, min(p.ord) AS ord
        FROM m0021_parts p
        JOIN author_names an ON an.name_fold = p.fold
        GROUP BY p.book_id, an.author_id
    ) x;
END
$$;
-- +goose StatementEnd

-- +goose Down
-- Yazar kayıtları silinir; books.author hiç değişmediği için kitaplar bugünkü hâline döner.
SET LOCAL lock_timeout = '5s';

DROP TABLE book_authors;
DROP TABLE author_names;
DROP TABLE authors;
