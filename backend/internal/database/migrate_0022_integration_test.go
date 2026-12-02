package database

import (
	"context"
	"testing"
	"time"
)

// 0022 uygulanırken canlıda çalışan kodun yazar sorguları; internal/db/authors.sql.go'nun o günkü
// (Faz 19A) hâlinden aynen. Genişletmenin sözü "şu an canlıdaki kod çalışmaya devam eder": kod
// authors'ı kolon adlarıyla okur ve yazar, yeni kolonu bilmez.
const (
	liveCreateAuthor = `INSERT INTO authors (name, slug, bio) VALUES ($1, $2, $3)
RETURNING id, name, slug, bio, created_at, updated_at`
	liveLockAuthor   = `SELECT id, name, slug, bio, created_at, updated_at FROM authors WHERE id = $1 FOR UPDATE`
	liveUpdateAuthor = `UPDATE authors
SET name       = COALESCE($1, name),
    slug       = COALESCE($2, slug),
    bio        = COALESCE($3, bio),
    updated_at = now()
WHERE id = $4
RETURNING id, name, slug, bio, created_at, updated_at`
)

// TestMigration0022Literatures: edebiyat ayrı bir kayıt olur, yazar en çok bir edebiyata bağlanır
// (Faz 19B adım 1, genişletme). Veritabanı 0021'e kadar kurulur (yazarlar taşınmış hâlde), 0022
// uygulanır. Sınananlar:
//   - var olan yazarlar edebiyatsız kalır, başka hiçbir alanları değişmez;
//   - canlıdaki kodun yazar sorguları 0022'den sonra çalışır ve edebiyat bağına dokunmaz;
//   - kısıtlar: ad katlanmış hâliyle benzersiz, boş ad ve kalıba uymayan adres reddedilir, olmayan
//     edebiyata yazar bağlanamaz;
//   - edebiyat silinince yazarı silinmez, edebiyatsız kalır.
//
// Down tabloyu ve kolonu kaldırır; yazarlar ve kitap bağları yerinde kalır.
func TestMigration0022Literatures(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	conn, provider := migratedTo(ctx, t, "bookhub_m0022", 20)
	db := schemaDB{ctx: ctx, t: t, conn: conn}

	db.must(`INSERT INTO books (title, slug, author, language, status) VALUES
		('Suç ve Ceza', 'suc-ve-ceza', 'Fyodor Dostoyevski', 'tr', 'APPROVED'),
		('Anna Karenina', 'anna-karenina', 'Lev Tolstoy', 'tr', 'APPROVED'),
		('Go', 'go', 'Alan Donovan, Brian Kernighan', 'en', 'APPROVED')`)
	if _, err := provider.UpTo(ctx, 21); err != nil {
		t.Fatalf("0021 uygulanamadı: %v", err)
	}
	before := db.count(`SELECT count(*) FROM authors`)
	links := db.count(`SELECT count(*) FROM book_authors`)

	if _, err := provider.UpTo(ctx, 22); err != nil {
		t.Fatalf("0022 uygulanamadı: %v", err)
	}

	if got := db.count(`SELECT count(*) FROM authors WHERE literature_id IS NULL`); got != before || before != 4 {
		t.Errorf("var olan dört yazar edebiyatsız kalmalı: %d / %d", got, before)
	}
	if db.count(`SELECT count(*) FROM book_authors`) != links {
		t.Error("0022 kitap–yazar bağlarına dokunmamalı")
	}

	assertConstraints0022(t, db)
	assertLiveCodeAfter0022(t, db)
	assertLiteratureDelete0022(t, db)

	if _, err := provider.DownTo(ctx, 21); err != nil {
		t.Fatalf("0022 geri alınamadı: %v", err)
	}
	if db.count(`SELECT count(*) FROM information_schema.tables WHERE table_name = 'literatures'`) != 0 {
		t.Error("Down edebiyat tablosunu kaldırmalı")
	}
	if db.count(`SELECT count(*) FROM information_schema.columns WHERE table_name = 'authors' AND column_name = 'literature_id'`) != 0 {
		t.Error("Down authors.literature_id kolonunu kaldırmalı")
	}
	// Testte canlı kodun sorgusuyla bir yazar eklendi.
	if got := db.count(`SELECT count(*) FROM authors`); got != before+1 {
		t.Errorf("Down yazarlara dokunmamalı: %d yazar, beklenen %d", got, before+1)
	}
	if db.count(`SELECT count(*) FROM book_authors`) != links {
		t.Error("Down kitap–yazar bağlarına dokunmamalı")
	}
}

func assertConstraints0022(t *testing.T, db schemaDB) {
	t.Helper()
	db.must(`INSERT INTO literatures (name, slug, description) VALUES ('Rus edebiyatı', 'rus-edebiyati', 'Kısa açıklama.')`)
	db.must(`INSERT INTO literatures (name, slug) VALUES ('Türk edebiyatı', 'turk-edebiyati')`)
	if db.count(`SELECT count(*) FROM literatures WHERE slug = 'turk-edebiyati' AND description = ''`) != 1 {
		t.Error("açıklama verilmezse boş metin olmalı")
	}
	for name, q := range map[string]string{
		"aynı ad, farklı büyük/küçük harf": `INSERT INTO literatures (name, slug) VALUES ('RUS EDEBİYATI', 'rus-edebiyati-2')`,
		"aynı adres":                       `INSERT INTO literatures (name, slug) VALUES ('Başka', 'rus-edebiyati')`,
		"kalıba uymayan adres":             `INSERT INTO literatures (name, slug) VALUES ('Başka', 'Rus Edebiyatı')`,
		"boş ad":                           `INSERT INTO literatures (name, slug) VALUES ('   ', 'bos-ad')`,
		"olmayan edebiyata bağlanan yazar": `UPDATE authors SET literature_id = 999999 WHERE slug = 'lev-tolstoy'`,
	} {
		if db.try(q) == nil {
			t.Errorf("%s reddedilmeli", name)
		}
	}
	// İki yazar aynı edebiyatta olabilir; bir yazarın tek edebiyatı vardır (kolon, ara tablo değil).
	db.must(`UPDATE authors SET literature_id = (SELECT id FROM literatures WHERE slug = 'rus-edebiyati')
		WHERE slug IN ('fyodor-dostoyevski', 'lev-tolstoy')`)
	if got := db.count(`SELECT count(*) FROM authors a JOIN literatures l ON l.id = a.literature_id WHERE l.slug = 'rus-edebiyati'`); got != 2 {
		t.Errorf("Rus edebiyatında iki yazar bekleniyordu: %d", got)
	}
}

// assertLiveCodeAfter0022: canlıdaki kod yazar açar, okur ve günceller; edebiyat bağını bilmez ve
// bozmaz (açtığı yazar edebiyatsızdır, güncellediği yazarın edebiyatı yerinde kalır).
func assertLiveCodeAfter0022(t *testing.T, db schemaDB) {
	t.Helper()
	db.must(liveCreateAuthor, "Yeni Yazar", "yeni-yazar", "")
	if db.count(`SELECT count(*) FROM authors WHERE slug = 'yeni-yazar' AND literature_id IS NULL`) != 1 {
		t.Error("eski kodun açtığı yazar edebiyatsız olmalı")
	}
	id := db.count(`SELECT id FROM authors WHERE slug = 'lev-tolstoy'`)
	db.must(liveLockAuthor, id)
	db.must(liveUpdateAuthor, nil, nil, "Rus romancı.", id)
	if db.count(`SELECT count(*) FROM authors a JOIN literatures l ON l.id = a.literature_id
		WHERE a.id = $1 AND a.bio = 'Rus romancı.' AND l.slug = 'rus-edebiyati'`, id) != 1 {
		t.Error("eski kodun güncellemesi biyografiyi yazmalı, edebiyat bağını bozmamalı")
	}
}

// assertLiteratureDelete0022: edebiyat silinince yazarları kalır ve edebiyatsız olur (ON DELETE SET NULL);
// kitap bağları etkilenmez.
func assertLiteratureDelete0022(t *testing.T, db schemaDB) {
	t.Helper()
	db.must(`DELETE FROM literatures WHERE slug = 'rus-edebiyati'`)
	if db.count(`SELECT count(*) FROM authors WHERE slug IN ('fyodor-dostoyevski', 'lev-tolstoy') AND literature_id IS NULL`) != 2 {
		t.Error("edebiyat silinince yazarları silinmemeli, edebiyatsız kalmalı")
	}
	if db.count(`SELECT count(*) FROM book_authors ba JOIN authors a ON a.id = ba.author_id WHERE a.slug = 'lev-tolstoy'`) != 1 {
		t.Error("edebiyat silinince yazarın kitap bağı kalmalı")
	}
}
