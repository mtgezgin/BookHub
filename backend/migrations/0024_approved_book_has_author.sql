-- 0024_approved_book_has_author.sql — yayındaki kitabın yazar kaydı olur (Faz 19C adım 1, #144). KISIT.
--
-- NE: "yayındaki (APPROVED) kitabın en az bir yazar kaydı var" kuralı bugüne kadar yalnız uygulamadaydı
-- (onayda authors_required, yönetici eklemesinde yazar bağlama). Burada veritabanı kuralı olur:
--   1. 0021'in taşıması bir kez daha koşar: 0021 ile yeni kodun yayını arasında eski kodla yayına
--      alınmış kitap yazarsız kalmış olabilir.
--   2. Hâlâ yazarsız yayında kitap varsa migration HATA VERİR ve hiçbir şey değişmez. Yazarı
--      çözülemeyen kitap (yazar metni boş ya da yalnız noktalama) insan kararıdır; sessizce
--      düzeltilmez. Canlıda 2026-12-08'de sayıldı: 53 yayında kitabın 53'ünün yazar kaydı var.
--   3. Kuralı İŞLEM SONUNDA denetleyen iki kısıt tetikleyicisi gelir.
--
-- NEDEN ERTELENMİŞ (DEFERRABLE INITIALLY DEFERRED): kitap ile yazarları aynı transaction'da, ama ayrı
-- komutlarla yazılır (önce kitap, sonra book_authors; yazar değiştirirken önce sil, sonra ekle). Kural
-- komut sonunda denetlenseydi bu ara durumlar reddedilirdi. COMMIT'te denetlenir.
--
-- NEDEN TETİKLEYİCİ: kural iki tabloya yayılır (books.status ile book_authors'ta satır varlığı); CHECK
-- başka tabloya bakamaz, yabancı anahtar "en az bir" diyemez.
--
-- İKİ YÖN:
--   books         eklenen ya da statüsü değişen satır işlem sonunda APPROVED ise yazarı olmalı;
--   book_authors  silinen (ya da başka kitaba taşınan) satırın kitabı işlem sonunda hâlâ var ve
--                 APPROVED ise en az bir yazarı kalmalı. Kitap silinince bağları CASCADE ile gider;
--                 kitap artık olmadığı için denetim geçer.
-- Fonksiyon kitabın İŞLEM SONUNDAKİ hâlini tablodan okur (tetikleyiciye gelen satır görüntüsünü
-- değil): aynı işlemde "onayla, sonra arşivle" ya da "sil, sonra ekle" yapan kod yanlışlıkla reddedilmez.
--
-- KAPSAM DIŞI STATÜLER: PENDING ve REJECTED (okurun önerisi; yazarı onayda çözülür) ile ARCHIVED.
-- Arşivdeki kitap yazarsız kalabilir; geri yüklenirken (APPROVED) denetlenir.
--
-- HATA: SQLSTATE 23514 (check_violation), kısıt adı books_approved_has_author. Uygulama bunu
-- "kitabın yazar kaydı yok" hatasına çevirir (409 authors_required).
--
-- backfill_book_authors() SİLİNMEZ (0021'in yorumu sileceğini söylüyordu; spec 19C'de karar değişti):
-- demo ve yük testi verisi kitapları migration'lardan SONRA, yazar metniyle ekler; kuralı sağlamak
-- için aynı fonksiyonu kendi transaction'larında çağırırlar. Uygulama kodu çağırmaz.
--
-- GERİYE UYUM: canlıdaki (eski) kod kuralı zaten uygular; bu migration ile yeni kodun yayını arasında
-- kırılan bir yazma yolu yoktur.
--
-- KİLİT: CREATE TRIGGER books ve book_authors'ta kısa bir SHARE ROW EXCLUSIVE kilidi alır (okumayı
-- engellemez). Ön denetim books'u bir kez okur (canlıda 53 satır).

-- +goose Up
SET LOCAL lock_timeout = '5s';

SELECT backfill_book_authors();

-- +goose StatementBegin
DO $$
DECLARE
    missing text;
BEGIN
    SELECT string_agg(b.id::text, ', ' ORDER BY b.id) INTO missing
    FROM books b
    WHERE b.status = 'APPROVED'
      AND NOT EXISTS (SELECT 1 FROM book_authors ba WHERE ba.book_id = b.id);
    IF missing IS NOT NULL THEN
        RAISE EXCEPTION 'yayında olup yazar kaydı olmayan kitaplar var (id: %); yazarları bağlanmadan kural konamaz', missing;
    END IF;
END
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION check_approved_book_has_author() RETURNS trigger
LANGUAGE plpgsql AS $$
DECLARE
    bid bigint;
BEGIN
    IF TG_TABLE_NAME = 'books' THEN
        bid := NEW.id;
    ELSE
        bid := OLD.book_id;
    END IF;
    IF EXISTS (SELECT 1 FROM books b WHERE b.id = bid AND b.status = 'APPROVED')
       AND NOT EXISTS (SELECT 1 FROM book_authors ba WHERE ba.book_id = bid) THEN
        RAISE EXCEPTION 'yayındaki kitabın yazar kaydı yok (kitap=%)', bid
            USING ERRCODE = 'check_violation', CONSTRAINT = 'books_approved_has_author';
    END IF;
    RETURN NULL;
END
$$;
-- +goose StatementEnd

-- WHEN: yayına girmeyen satır için denetim kuyruğa bile girmez (okur önerileri, arşivleme, ret).
CREATE CONSTRAINT TRIGGER books_approved_has_author
    AFTER INSERT OR UPDATE OF status ON books
    DEFERRABLE INITIALLY DEFERRED
    FOR EACH ROW WHEN (NEW.status = 'APPROVED')
    EXECUTE FUNCTION check_approved_book_has_author();

CREATE CONSTRAINT TRIGGER book_authors_approved_has_author
    AFTER DELETE OR UPDATE OF book_id ON book_authors
    DEFERRABLE INITIALLY DEFERRED
    FOR EACH ROW
    EXECUTE FUNCTION check_approved_book_has_author();

-- +goose Down
-- Kural kalkar; veri değişmez (taşımanın bağladığı kitaplar bağlı kalır).
SET LOCAL lock_timeout = '5s';

DROP TRIGGER book_authors_approved_has_author ON book_authors;
DROP TRIGGER books_approved_has_author ON books;
DROP FUNCTION check_approved_book_has_author();
