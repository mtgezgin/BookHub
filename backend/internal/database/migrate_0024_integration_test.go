package database

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
)

// TestMigration0024ApprovedBookHasAuthor: "yayındaki kitabın yazar kaydı var" veritabanı kuralı olur
// (Faz 19C adım 1). Veritabanı 0023'e kadar kurulur; kitaplar 0021'in taşımasından SONRA yazılır
// (0021 ile yeni kodun yayını arasında eski kodla eklenmiş kitap gibi). Sınananlar:
//   - yazarı çözülemeyen yayında kitap varken migration durur ve hiçbir şey değişmez;
//   - sorun giderilince taşıma kalan kitapları bağlar, kural konur;
//   - kural COMMIT'te denetlenir: yazarsız yayına giriş ve son yazarın silinmesi reddedilir, aynı
//     işlemdeki "kitap + yazar" ve "sil + ekle" geçer;
//   - yayında olmayan kitap (bekleyen, arşivdeki) kuralın dışındadır; kitap silinebilir;
//   - hata ayırt edilebilir (23514, books_approved_has_author).
//
// Down kuralı kaldırır; veri ve taşıma fonksiyonu kalır.
func TestMigration0024ApprovedBookHasAuthor(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	conn, provider := migratedTo(ctx, t, "bookhub_m0024", 23)
	db := schemaDB{ctx: ctx, t: t, conn: conn}

	db.must(`INSERT INTO books (title, slug, author, language, status) VALUES
		('Suç ve Ceza', 'suc-ve-ceza', 'Fyodor Dostoyevski', 'tr', 'APPROVED'),
		('Yazarı Okunamayan', 'yazarsiz', ' , ', 'tr', 'APPROVED'),
		('Arşivdeki', 'arsivdeki', ' , ', 'tr', 'ARCHIVED'),
		('Bekleyen', 'bekleyen', 'Okurun Yazdığı', 'tr', 'PENDING')`)
	unresolved := db.count(`SELECT id FROM books WHERE slug = 'yazarsiz'`)

	_, err := provider.UpTo(ctx, 24)
	if err == nil {
		t.Fatal("yazarı çözülemeyen yayında kitap varken 0024 uygulanmamalı")
	}
	if !strings.Contains(err.Error(), "yazar kaydı olmayan kitaplar") {
		t.Errorf("hata nedeni söylemeli: %v", err)
	}
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || !strings.Contains(pgErr.Message, "(id: "+strconv.Itoa(unresolved)+")") {
		t.Errorf("hata yalnız yazarsız YAYINDAKİ kitabın kimliğini saymalı (id=%d): %v", unresolved, err)
	}
	if db.count(`SELECT count(*) FROM pg_trigger WHERE tgname LIKE '%approved_has_author'`) != 0 {
		t.Error("başarısız migration tetikleyici bırakmamalı")
	}
	if db.count(`SELECT count(*) FROM book_authors`) != 0 {
		t.Error("başarısız migration taşımayı da geri almalı")
	}

	// İnsan düzeltir (canlıda: yönetici yazarı bağlar); migration yeniden koşar.
	db.must(`UPDATE books SET author = 'Lev Tolstoy' WHERE slug = 'yazarsiz'`)
	if _, err := provider.UpTo(ctx, 24); err != nil {
		t.Fatalf("0024 uygulanamadı: %v", err)
	}
	if db.count(`SELECT count(DISTINCT book_id) FROM book_authors`) != 2 {
		t.Error("taşıma yayındaki iki kitabı bağlamalı; arşivdeki (adsız) ve bekleyen bağsız kalır")
	}

	assertRejects0024(t, db)
	assertAllows0024(t, db)

	if _, err := provider.DownTo(ctx, 23); err != nil {
		t.Fatalf("0024 geri alınamadı: %v", err)
	}
	if err := db.try(`INSERT INTO books (title, slug, author, language, status) VALUES ('Down Sonrası', 'down-sonrasi', 'Y', 'tr', 'APPROVED')`); err != nil {
		t.Errorf("Down kuralı kaldırmalı: %v", err)
	}
	if db.count(`SELECT count(*) FROM pg_proc WHERE proname = 'check_approved_book_has_author'`) != 0 {
		t.Error("Down denetim fonksiyonunu kaldırmalı")
	}
	if db.count(`SELECT count(*) FROM pg_proc WHERE proname = 'backfill_book_authors'`) != 1 {
		t.Error("taşıma fonksiyonu 0021'e aittir; 0024'ün Down'ı ona dokunmamalı")
	}
	if db.count(`SELECT count(*) FROM book_authors ba JOIN books b ON b.id = ba.book_id WHERE b.slug = 'suc-ve-ceza'`) != 1 {
		t.Error("Down taşımanın bağladığı kitapları çözmemeli")
	}
}

// assertRejects0024: kuralı çiğneyen yazımlar COMMIT'te reddedilir.
func assertRejects0024(t *testing.T, db schemaDB) {
	t.Helper()
	rejected := func(what, q string) {
		t.Helper()
		err := db.try(q)
		var pgErr *pgconn.PgError
		if !errors.As(err, &pgErr) || pgErr.Code != "23514" || pgErr.ConstraintName != "books_approved_has_author" {
			t.Errorf("%s reddedilmeli (23514, books_approved_has_author): %v", what, err)
		}
	}
	rejected("yazarsız yayında kitap ekleme",
		`INSERT INTO books (title, slug, author, language, status) VALUES ('Yeni', 'yeni', 'Y', 'tr', 'APPROVED')`)
	rejected("yazarsız bekleyen kitabı onaylama",
		`UPDATE books SET status = 'APPROVED' WHERE slug = 'bekleyen'`)
	rejected("yazarsız arşiv kitabını geri yükleme",
		`UPDATE books SET status = 'APPROVED' WHERE slug = 'arsivdeki'`)
	rejected("yayındaki kitabın son yazarını silme",
		`DELETE FROM book_authors WHERE book_id = (SELECT id FROM books WHERE slug = 'suc-ve-ceza')`)
	rejected("yayındaki kitabın tek yazarını başka kitaba taşıma",
		`UPDATE book_authors SET book_id = (SELECT id FROM books WHERE slug = 'bekleyen')
		 WHERE book_id = (SELECT id FROM books WHERE slug = 'suc-ve-ceza')`)
	// Reddedilen işlemler iz bırakmadı.
	if db.count(`SELECT count(*) FROM books WHERE slug = 'yeni' OR (slug IN ('bekleyen', 'arsivdeki') AND status = 'APPROVED')`) != 0 {
		t.Error("reddedilen yazımlar geri alınmalı")
	}
}

// assertAllows0024: ara durumu olan ama işlem sonunda kurala uyan yazımlar ve kural dışı statüler.
func assertAllows0024(t *testing.T, db schemaDB) {
	t.Helper()
	allowed := func(what, q string) {
		t.Helper()
		if err := db.try(q); err != nil {
			t.Errorf("%s geçmeli: %v", what, err)
		}
	}
	// Tek Exec, argümansız: basit protokol, komutlar tek (örtük) transaction'da çalışır.
	allowed("aynı işlemde kitap + yazar", `
		INSERT INTO books (title, slug, author, language, status) VALUES ('Savaş ve Barış', 'savas-ve-baris', 'Lev Tolstoy', 'tr', 'APPROVED');
		INSERT INTO book_authors (book_id, author_id, position)
		SELECT b.id, a.id, 1 FROM books b, authors a WHERE b.slug = 'savas-ve-baris' AND a.slug = 'lev-tolstoy'`)
	allowed("aynı işlemde sil + ekle (yazar değiştirme)", `
		DELETE FROM book_authors WHERE book_id = (SELECT id FROM books WHERE slug = 'suc-ve-ceza');
		INSERT INTO book_authors (book_id, author_id, position)
		SELECT b.id, a.id, 1 FROM books b, authors a WHERE b.slug = 'suc-ve-ceza' AND a.slug = 'lev-tolstoy'`)
	allowed("aynı işlemde onayla + geri al", `
		UPDATE books SET status = 'APPROVED' WHERE slug = 'bekleyen';
		UPDATE books SET status = 'PENDING' WHERE slug = 'bekleyen'`)
	allowed("iki yazardan birini silme", `
		INSERT INTO book_authors (book_id, author_id, position)
		SELECT b.id, a.id, 2 FROM books b, authors a WHERE b.slug = 'suc-ve-ceza' AND a.slug = 'fyodor-dostoyevski';
		DELETE FROM book_authors WHERE position = 1 AND book_id = (SELECT id FROM books WHERE slug = 'suc-ve-ceza')`)
	allowed("bekleyen kitap ekleme (yazarsız)",
		`INSERT INTO books (title, slug, author, language, status) VALUES ('Öneri', 'oneri', 'Y', 'tr', 'PENDING')`)
	allowed("arşivle, sonra yazarlarını sil", `
		UPDATE books SET status = 'ARCHIVED' WHERE slug = 'savas-ve-baris';
		DELETE FROM book_authors WHERE book_id = (SELECT id FROM books WHERE slug = 'savas-ve-baris')`)
	allowed("yayındaki kitabı silme (bağları CASCADE ile gider)",
		`DELETE FROM books WHERE slug = 'yazarsiz'`)
	allowed("yayındaki kitabın başka alanını değiştirme",
		`UPDATE books SET title = 'Suç ve Ceza (yeni çeviri)' WHERE slug = 'suc-ve-ceza'`)
}
