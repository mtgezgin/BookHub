package database

import (
	"context"
	"testing"
	"time"

	"github.com/mtgezgin/bookhub/backend/migrations"
)

// TestMigration0023DemoLiteratures: veri migration'ı edebiyatları açar, adı eşleşen yazarları bağlar ve
// boş biyografileri doldurur (Faz 19B adım 2). Veritabanı 0022'ye kadar kurulur; yazarlar 0021'in
// taşımasından gelir (canlıdaki gibi). Sınananlar:
//   - adı eşleşen yazar (büyük harfle yazılmış olsa da) edebiyatına bağlanır ve biyografisi dolar;
//   - listede olmayan yazara (yazılım kitabı) dokunulmaz;
//   - editörün yazdığına dokunulmaz: dolu biyografi ve elle atanmış edebiyat kalır;
//   - yöneticinin aynı adla açtığı edebiyat ikinci kez açılmaz;
//   - dosya yeniden çalıştırılabilir (make demo-seed psql ile böyle yapar): sonradan eklenen yazar
//     bağlanır, editörün sonradan yaptığı değişiklik kalır.
func TestMigration0023DemoLiteratures(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	conn, provider := migratedTo(ctx, t, "bookhub_m0023", 20)
	db := schemaDB{ctx: ctx, t: t, conn: conn}

	db.must(`INSERT INTO books (title, slug, author, language, status) VALUES
		('Suç ve Ceza', 'suc-ve-ceza', 'Fyodor Dostoyevski', 'tr', 'APPROVED'),
		('Anna Karenina', 'anna-karenina', 'LEV TOLSTOY', 'tr', 'APPROVED'),
		('Dönüşüm', 'donusum', 'Franz Kafka', 'tr', 'APPROVED'),
		('Tutunamayanlar', 'tutunamayanlar', 'Oğuz Atay', 'tr', 'APPROVED'),
		('İnce Memed', 'ince-memed', 'YAŞAR KEMAL', 'tr', 'APPROVED'),
		('Go', 'go', 'Alan Donovan, Brian Kernighan', 'en', 'APPROVED')`)
	if _, err := provider.UpTo(ctx, 22); err != nil {
		t.Fatalf("0022 uygulanamadı: %v", err)
	}
	// 0023'ten ÖNCE yöneticinin yaptıkları: bir biyografi, bir edebiyat ataması, aynı adlı bir edebiyat.
	db.must(`UPDATE authors SET bio = 'Editörün yazdığı.' WHERE slug = 'oguz-atay'`)
	db.must(`INSERT INTO literatures (name, slug) VALUES ('Çek edebiyatı', 'cek-edebiyati'), ('RUS EDEBİYATI', 'rus')`)
	db.must(`UPDATE authors SET literature_id = (SELECT id FROM literatures WHERE slug = 'cek-edebiyati') WHERE slug = 'franz-kafka'`)

	if _, err := provider.UpTo(ctx, 23); err != nil {
		t.Fatalf("0023 uygulanamadı: %v", err)
	}
	assertFirstRun0023(t, db)

	// Yeniden çalıştırma (psql'in yaptığı): dosyanın tamamı. Öncesinde editör bir biyografiyi
	// değiştirir; seed yeni bir kitap ve yazar ekler.
	db.must(`UPDATE authors SET bio = 'Sonradan düzenlendi.' WHERE slug = 'yasar-kemal'`)
	db.must(`INSERT INTO books (title, slug, author, language, status) VALUES ('Yabancı', 'yabanci', 'Albert Camus', 'tr', 'APPROVED')`)
	db.must(`SELECT backfill_book_authors()`)
	sql, err := migrations.FS.ReadFile("0023_demo_literatures.sql")
	if err != nil {
		t.Fatal(err)
	}
	lits := db.count(`SELECT count(*) FROM literatures`)
	db.must(string(sql))
	if got := db.count(`SELECT count(*) FROM literatures`); got != lits {
		t.Errorf("yeniden çalıştırma edebiyat eklememeli: %d → %d", lits, got)
	}
	if db.count(`SELECT count(*) FROM authors a JOIN literatures l ON l.id = a.literature_id
		WHERE a.slug = 'albert-camus' AND l.slug = 'fransiz-edebiyati' AND a.bio = 'Fransız yazar ve filozof (1913–1960).'`) != 1 {
		t.Error("sonradan eklenen yazar yeniden çalıştırmada bağlanmalı ve biyografisi dolmalı")
	}
	if db.count(`SELECT count(*) FROM authors WHERE slug = 'yasar-kemal' AND bio = 'Sonradan düzenlendi.'`) != 1 {
		t.Error("editörün sonradan düzenlediği biyografi yeniden çalıştırmada kalmalı")
	}
	assertEditorKept0023(t, db)
}

func assertFirstRun0023(t *testing.T, db schemaDB) {
	t.Helper()
	// 12 edebiyattan 11'i açılır: "Rus edebiyatı" adı yöneticinin kaydıyla çakışır (katlanmış ad aynı).
	if got := db.count(`SELECT count(*) FROM literatures`); got != 13 {
		t.Errorf("yöneticinin 2 + dosyanın 11 edebiyatı bekleniyordu: %d", got)
	}
	if db.count(`SELECT count(*) FROM literatures WHERE slug = 'rus-edebiyati'`) != 0 {
		t.Error("aynı adlı edebiyat varken ikincisi açılmamalı")
	}
	if db.count(`SELECT count(*) FROM authors a JOIN literatures l ON l.id = a.literature_id
		WHERE a.slug = 'yasar-kemal' AND l.slug = 'turk-edebiyati' AND a.bio = 'Türk yazar ve şair (1923–2015).'`) != 1 {
		t.Error("adı eşleşen yazar (farklı yazımla da) edebiyatına bağlanmalı ve biyografisi dolmalı")
	}
	// Edebiyatı açılmadığı için (yöneticinin kaydının adresi farklı) yazarlarına hiç dokunulmaz.
	if db.count(`SELECT count(*) FROM authors WHERE slug IN ('lev-tolstoy', 'fyodor-dostoyevski') AND literature_id IS NULL AND bio = ''`) != 2 {
		t.Error("atlanan edebiyatın yazarlarına dokunulmamalı")
	}
	if db.count(`SELECT count(*) FROM authors WHERE slug IN ('alan-donovan', 'brian-kernighan') AND literature_id IS NULL AND bio = ''`) != 2 {
		t.Error("listede olmayan yazarlara dokunulmamalı")
	}
	assertEditorKept0023(t, db)
}

// assertEditorKept0023: 0023'ten önce editörün yazdığı biyografi ve yaptığı atama yerinde.
func assertEditorKept0023(t *testing.T, db schemaDB) {
	t.Helper()
	if db.count(`SELECT count(*) FROM authors a JOIN literatures l ON l.id = a.literature_id
		WHERE a.slug = 'oguz-atay' AND l.slug = 'turk-edebiyati' AND a.bio = 'Editörün yazdığı.'`) != 1 {
		t.Error("editörün yazdığı biyografi değişmemeli; edebiyat yine atanmalı")
	}
	if db.count(`SELECT count(*) FROM authors a JOIN literatures l ON l.id = a.literature_id
		WHERE a.slug = 'franz-kafka' AND l.slug = 'cek-edebiyati' AND a.bio = 'Praglı roman ve öykü yazarı (1883–1924).'`) != 1 {
		t.Error("editörün atadığı edebiyat kalmalı; boş biyografi yine dolmalı")
	}
}
