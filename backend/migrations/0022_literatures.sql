-- 0022_literatures.sql — edebiyat ayrı bir kayıt olur; yazar bir edebiyata bağlanır (Faz 19B adım 1, #144).
-- GENİŞLETME.
--
-- NE:
--   literatures            edebiyatın kendisi (ad, sayfa adresi, kısa açıklama): "Rus edebiyatı"
--   authors.literature_id  yazarın edebiyatı; yazar başına EN ÇOK BİR, boş olabilir (spec K1)
--
-- NEDEN YAZARA (kitaba değil): edebiyat bir yazarın yazdığı gelenektir; canlıdaki 50 yazarın hepsinde
-- tek cevabı var, teknik kitap yazarlarında boş kalır. Kitaba bağlamak her kitap için ayrı veri girişi
-- isterdi. İki dilde yazan yazar (Nabokov, Beckett) kapsam dışı; şema sonradan books.literature_id
-- eklemeye engel değil.
--
-- AD BENZERSİZ, KATLANMIŞ HÂLİYLE: "Rus Edebiyatı" ile "rus edebiyatı" aynı kayıttır. Yazarlardaki
-- kuralın aynısı (0021, author_names.name_fold); burada yazım çeşidi tablosu yok, o yüzden ifade
-- index'i yeter. search_fold IMMUTABLE (0014), index'te kullanılabilir.
--
-- ON DELETE SET NULL: edebiyat silinirse yazarları silinmez, edebiyatsız kalır. Yazar silinince
-- edebiyata bir şey olmaz.
--
-- INDEX KISMİ VE SIRALI: yazarların çoğu edebiyatsız olabilir (teknik kitaplar); "bu edebiyatın
-- yazarları" ve yabancı anahtar denetimi yalnız dolu satırlara bakar (0015'teki comments.deleted_by
-- ile aynı kalıp; kural testte: TestEveryForeignKeyHasIndex). İkinci ve üçüncü kolon (name, id)
-- edebiyatın yazar listesinin sırasıdır: sayfa index'ten sıralı okunur, sıralama adımı olmaz
-- (ölçüm, 15.600 yazarlı edebiyatta ilk sayfa: 24 ms → 0,6 ms; spec 19B adım 3).
--
-- GERİYE UYUM: yeni tablo ve BOŞ BIRAKILABİLEN yeni bir kolon. Canlıdaki kod authors'ı kolon adlarıyla
-- okur ve yazar (sqlc `*`'ı üretim anında açar); yeni kolonu görmez, yazarken de vermez (NULL kalır).
-- Canlıdaki kodun yazar sorguları testte 0022'den sonra çalıştırılır. authors'ı okuyan görünüm yok.
--
-- KİLİT: ADD COLUMN (varsayılansız, boş bırakılabilir) tabloyu yeniden yazmaz; authors'ta kısa bir
-- ACCESS EXCLUSIVE kilidi alır. Yabancı anahtarın doğrulaması bütün satırları okur; kolon yeni ve
-- hepsi NULL olduğu için anlıktır (canlıda 50 yazar).

-- +goose Up
SET LOCAL lock_timeout = '5s';

CREATE TABLE literatures (
    id          bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name        text NOT NULL CHECK (length(btrim(name)) > 0),
    slug        text NOT NULL UNIQUE CHECK (slug ~ '^[a-z0-9]+(-[a-z0-9]+)*$' AND length(slug) <= 120),
    description text NOT NULL DEFAULT '',
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX literatures_name_fold_key ON literatures (search_fold(name));

ALTER TABLE authors ADD COLUMN literature_id bigint REFERENCES literatures (id) ON DELETE SET NULL;
CREATE INDEX authors_literature_idx ON authors (literature_id, name, id) WHERE literature_id IS NOT NULL;

-- +goose Down
-- Edebiyatlar ve yazarların edebiyat bağı silinir; yazarlar ve kitaplar yerinde kalır.
SET LOCAL lock_timeout = '5s';

DROP INDEX authors_literature_idx;
ALTER TABLE authors DROP COLUMN literature_id;
DROP TABLE literatures;
