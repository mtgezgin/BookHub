package database

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/mtgezgin/bookhub/backend/internal/richtext"
)

// 0020 uygulanırken canlıda çalışan kodun (17C, 0019 dönemi) yazım sorguları; internal/db/reviews.sql.go'nun
// o günkü hâlinden aynen. Daraltmanın sözü "şu an canlıdaki kod çalışmaya devam eder".
const (
	liveInsertReview = `INSERT INTO reviews (user_id, book_id, body, has_spoiler, body_doc)
SELECT $1, b.id, $2, $3, $4
FROM books b
WHERE b.id = $5 AND b.status = 'APPROVED'
ON CONFLICT (user_id, book_id) DO NOTHING
RETURNING id, user_id, book_id, body, has_spoiler, version, created_at, edited_at, hidden_at, hidden_by, hidden_reason, body_doc`
	liveUpdateReview = `UPDATE reviews
SET body = $1, has_spoiler = $2, body_doc = $3,
    edited_at = now(), version = version + 1
WHERE id = $4
RETURNING id, user_id, book_id, body, has_spoiler, version, created_at, edited_at, hidden_at, hidden_by, hidden_reason, body_doc`
)

// TestMigration0020ReviewDocRequired: incelemenin belgesi zorunlu olur (Faz 17C adım 8, daraltma).
// Veritabanı 0019'a kadar kurulur; belgesiz incelemeler (0018 dönemi kodun yazdığı gibi) ve belgeli bir
// inceleme yazılır; 0020 uygulanır. Sınananlar:
//   - belgesiz her satır, okurken yapılan çevirinin (richtext.FromPlain) AYNI belgesine çevrilir;
//   - body, has_spoiler, version ve edited_at değişmez (çeviri bir düzenleme değildir);
//   - belgesi olan satıra dokunulmaz;
//   - canlıdaki kodun yazım ve düzenleme sorguları 0020'den sonra çalışır;
//   - belgesiz yazım ve belgeyi boşaltmak artık reddedilir.
//
// Down zorunluluğu kaldırır; belgeler kalır.
func TestMigration0020ReviewDocRequired(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	conn, provider := migratedTo(ctx, t, "bookhub_m0020", 19)
	db := schemaDB{ctx: ctx, t: t, conn: conn}

	// Belgesiz incelemeler: çevirinin her kuralı için bir satır. Postgres metninde NUL olamaz; öteki
	// denetim karakterleri olabilir.
	plain := []struct {
		name, body string
		spoiler    bool
	}{
		{"tek-satir", "Güzel bir kitap.", false},
		{"spoiler", "Katil uşak.", true},
		{"bos-satir", "bir\n\niki", false},
		{"cok-satirli-spoiler", "Sonu şöyle:\n\nherkes ölür", true},
		{"windows", "bir\r\niki\rüç", false},
		{"denetim", "a\x01b\tc\x7fd\u0085e", false},
		{"sonda-satir-sonu", "biter\n", false},
		{"html", "<script>alert(1)</script> & \"tırnak\"", false},
		{"emoji", "📚 şiir gibi", true},
	}
	db.must(`INSERT INTO books (title, slug, author, language, status) VALUES ('Kitap', 'kitap', 'Yazar', 'tr', 'APPROVED')`)
	for _, c := range plain {
		db.must(`INSERT INTO users (email, display_name, password_hash, role) VALUES ($1, $2, 'x', 'USER')`, c.name+"@example.test", c.name)
		db.must(oldInsertReview, userID(db, c.name), c.body, c.spoiler, bookID(db))
	}
	// Belgeli inceleme (17C kodunun yazdığı): metni kalın; çeviri onu düzleştirmemeli.
	const richDoc = `{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","marks":[{"type":"bold"}],"text":"Belgeli."}]}]}`
	db.must(`INSERT INTO users (email, display_name, password_hash, role) VALUES ('belgeli@example.test', 'Belgeli', 'x', 'USER')`)
	db.must(liveInsertReview, userID(db, "belgeli"), "Belgeli.", false, richDoc, bookID(db))

	if _, err := provider.UpTo(ctx, 20); err != nil {
		t.Fatalf("0020 uygulanamadı: %v", err)
	}

	for _, c := range plain {
		id := reviewID(db, c.name)
		t.Run(c.name, func(t *testing.T) { assertConverted0020(ctx, t, conn, id, c.body, c.spoiler) })
	}

	// Biçimi bir kez de açıkça: karşılaştırma yalnız FromPlain'e yaslanmasın.
	var literal string
	if err := conn.QueryRowContext(ctx, `SELECT body_doc::text FROM reviews WHERE id = $1`, reviewID(db, "cok-satirli-spoiler")).Scan(&literal); err != nil {
		t.Fatal(err)
	}
	const wantLiteral = `{"type": "doc", "content": [` +
		`{"type": "paragraph", "content": [{"text": "Sonu şöyle:", "type": "text", "marks": [{"type": "spoiler"}]}]}, ` +
		`{"type": "paragraph"}, ` +
		`{"type": "paragraph", "content": [{"text": "herkes ölür", "type": "text", "marks": [{"type": "spoiler"}]}]}]}`
	if literal != wantLiteral {
		t.Errorf("çevrilen belge:\n%s\nbeklenen:\n%s", literal, wantLiteral)
	}

	if db.count(`SELECT count(*) FROM reviews WHERE id = $1 AND body_doc = $2::jsonb AND version = 1`, reviewID(db, "belgeli"), richDoc) != 1 {
		t.Error("belgesi olan incelemeye dokunulmamalı")
	}

	assertLiveCodeAfter0020(t, db)

	if _, err := provider.DownTo(ctx, 19); err != nil {
		t.Fatalf("0020 geri alınamadı: %v", err)
	}
	if err := db.try(`UPDATE reviews SET body_doc = NULL WHERE id = $1`, reviewID(db, "belgeli")); err != nil {
		t.Errorf("Down'dan sonra belge boşaltılabilmeli: %v", err)
	}
	// Çevrilen dokuz satır + "sonra"; "belgeli" az önce boşaltıldı.
	want := len(plain) + 1
	if got := db.count(`SELECT count(*) FROM reviews WHERE body_doc IS NOT NULL`); got != want {
		t.Errorf("Down çevrilen belgeleri silmemeli: %d belgeli satır, beklenen %d", got, want)
	}
}

// assertConverted0020: belgesiz yazılmış bir inceleme 0020'den sonra okurken yapılan çevirinin
// (richtext.FromPlain) aynı belgesini taşır; body, has_spoiler, version ve edited_at değişmemiştir.
func assertConverted0020(ctx context.Context, t *testing.T, conn *sql.DB, id int, wantBody string, wantSpoiler bool) {
	t.Helper()
	var (
		body, stored string
		spoiler      bool
		version      int
		edited       *time.Time
	)
	row := conn.QueryRowContext(ctx, `SELECT body, has_spoiler, body_doc::text, version, edited_at FROM reviews WHERE id = $1`, id)
	if err := row.Scan(&body, &spoiler, &stored, &version, &edited); err != nil {
		t.Fatal(err)
	}
	if body != wantBody || spoiler != wantSpoiler || version != 1 || edited != nil {
		t.Errorf("çeviri body, has_spoiler, version ve edited_at'e dokunmamalı: body=%q spoiler=%v version=%d edited=%v", body, spoiler, version, edited)
	}
	want, err := richtext.Parse(richtext.FromPlain(wantBody, wantSpoiler).JSON())
	if err != nil {
		t.Fatalf("beklenen belge kurulamadı: %v", err)
	}
	got, err := richtext.Parse([]byte(stored))
	if err != nil {
		t.Fatalf("çevrilen belge doğrulamadan geçmeli: %v\nbelge: %s", err, stored)
	}
	if !richtext.Equal(got, want) {
		t.Errorf("SQL çevirisi okurken yapılan çeviriyle aynı olmalı\nSQL:       %s\nFromPlain: %s", stored, want.JSON())
	}
	if got.HasSpoiler() != wantSpoiler {
		t.Errorf("spoiler işareti = %v, beklenen %v", got.HasSpoiler(), wantSpoiler)
	}
}

// assertLiveCodeAfter0020: canlıdaki kodun yazımı ve düzenlemesi yeni şemada çalışır; belgesiz yazım ve
// belgeyi boşaltmak reddedilir.
func assertLiveCodeAfter0020(t *testing.T, db schemaDB) {
	t.Helper()
	db.must(`INSERT INTO users (email, display_name, password_hash, role) VALUES ('sonra@example.test', 'Sonra', 'x', 'USER')`)
	db.must(liveInsertReview, userID(db, "sonra"), "0020'den sonra.", false, `{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"0020'den sonra."}]}]}`, bookID(db))
	db.must(liveUpdateReview, "Düzenlendi.", false, `{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"Düzenlendi."}]}]}`, reviewID(db, "sonra"))
	if db.count(`SELECT count(*) FROM reviews WHERE body = 'Düzenlendi.' AND version = 2`) != 1 {
		t.Error("canlıdaki kodun düzenlemesi uygulanmalı")
	}

	// Belgesiz yazım ve belgeyi boşaltmak artık yok.
	db.must(`INSERT INTO users (email, display_name, password_hash, role) VALUES ('belgesiz@example.test', 'Belgesiz', 'x', 'USER')`)
	if err := db.try(oldInsertReview, userID(db, "belgesiz"), "Belgesiz.", false, bookID(db)); err == nil {
		t.Error("belgesiz inceleme reddedilmeli (NOT NULL)")
	}
	if err := db.try(`UPDATE reviews SET body_doc = NULL WHERE id = $1`, reviewID(db, "belgeli")); err == nil {
		t.Error("belgeyi boşaltmak reddedilmeli (NOT NULL)")
	}
	if err := db.try(`UPDATE reviews SET body_doc = 'null'::jsonb WHERE id = $1`, reviewID(db, "belgeli")); err == nil {
		t.Error("JSON null hâlâ reddedilmeli (0019'un kısıtı)")
	}
}
