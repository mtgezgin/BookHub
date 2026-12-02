package database

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/mtgezgin/bookhub/backend/internal/slug"
)

// 0021 uygulanırken canlıda çalışan kodun kitap ekleme sorgusu; internal/db/books.sql.go'nun o günkü
// hâlinden aynen. Genişletmenin sözü "şu an canlıdaki kod çalışmaya devam eder".
const liveCreateBook = `INSERT INTO books (
    title, slug, author, description, publication_year, language, status, submitted_by
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8
) RETURNING id`

// m0021Book, taşımadan önce yazılan bir kitap. Kitabın slug'ı sırasından üretilir.
type m0021Book struct {
	author, status string
}

// m0021Books: taşıma kuralının her maddesi için bir kitap. Sıra önemli: "kayda geçen yazım en küçük
// kimlikli kitaptaki yazımdır" kuralı ORHAN KEMAL / Orhan Kemal çiftiyle sınanır.
var m0021Books = []m0021Book{
	{"Fyodor Dostoyevski", "APPROVED"},
	{"Fyodor Dostoyevski", "APPROVED"},            // aynı yazarın ikinci kitabı
	{"Alan Donovan, Brian Kernighan", "APPROVED"}, // ortak yazarlı
	{"ORHAN KEMAL", "APPROVED"},                   // yalnız büyük harf farkı: aynı yazar
	{"Orhan Kemal", "APPROVED"},
	{"Oğuz Atay, oğuz atay", "APPROVED"},              // aynı kitapta iki kez: tek bağ
	{" Yaşar Kemal ,, . ", "APPROVED"},                // boş ve yalnız noktalama olan parçalar atlanır
	{"Straße", "APPROVED"},                            // slug çakışması: ikisi de "strasse"
	{"Strasse", "APPROVED"},                           //
	{"老子", "APPROVED"},                                // Latin olmayan ad: slug "yazar"
	{"Stanisław Lem", "ARCHIVED"},                     // arşivdeki kitap da yayına girmişti
	{"Brooks, Frederick P.", "APPROVED"},              // BELGELENEN SINIR: virgüllü tek kişi ikiye bölünür
	{"Bekleyen Yazar, Fyodor Dostoyevski", "PENDING"}, // bekleyen öneri taşınmaz
	{"Reddedilen Yazar", "REJECTED"},
}

// m0021Authors: taşımadan sonra beklenen yazarlar (ad → slug). Slug'ı slug.Make'ten FARKLI olması
// beklenenler (çakışma, yedek ad) ayrıca işaretli.
var m0021Authors = []struct {
	name, slug string
	sameAsGo   bool
}{
	{"Fyodor Dostoyevski", "fyodor-dostoyevski", true},
	{"Alan Donovan", "alan-donovan", true},
	{"Brian Kernighan", "brian-kernighan", true},
	{"ORHAN KEMAL", "orhan-kemal", true},
	{"Oğuz Atay", "oguz-atay", true},
	{"Yaşar Kemal", "yasar-kemal", true},
	{"Straße", "strasse", true},
	{"Strasse", "strasse-2", false}, // çakışma: katlanmış ad sırasında ("strase" < "strasse") ikinci
	{"老子", "yazar", false},
	{"Stanisław Lem", "stanislaw-lem", true},
	{"Brooks", "brooks", true},
	{"Frederick P.", "frederick-p", true},
}

// TestMigration0021Authors: yazar ayrı bir kayıt olur (Faz 19A adım 1, genişletme). Veritabanı 0020'ye
// kadar kurulur, kitaplar yazılır, 0021 uygulanır. Sınananlar:
//   - yayına girmiş her kitabın yazar metni kayıtlara taşınır; bekleyen ve reddedilen taşınmaz;
//   - katlanmış adı aynı olan yazımlar tek yazardır; ortak yazarlar kapaktaki sırayla bağlanır;
//   - slug, internal/slug.Make ile aynıdır (çakışma ve Latin olmayan ad dışında);
//   - books.author hiç değişmez;
//   - canlıdaki kodun kitap ekleme sorgusu 0021'den sonra çalışır;
//   - kısıtlar: aynı yazım iki yazara verilemez, kitabı olan yazar silinemez, kitap silinince bağı gider.
//
// Down üç tabloyu kaldırır; kitaplar yerinde kalır.
func TestMigration0021Authors(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	conn, provider := migratedTo(ctx, t, "bookhub_m0021", 20)
	db := schemaDB{ctx: ctx, t: t, conn: conn}

	for i, b := range m0021Books {
		db.must(`INSERT INTO books (title, slug, author, language, status) VALUES ($1, $2, $3, 'tr', $4)`,
			"Kitap", m0021Slug(i), b.author, b.status)
	}

	if _, err := provider.UpTo(ctx, 21); err != nil {
		t.Fatalf("0021 uygulanamadı: %v", err)
	}

	assertAuthors0021(t, db)
	assertBookAuthors0021(t, db)
	assertSlugCollision0021(t, db)
	for i, b := range m0021Books {
		if db.count(`SELECT count(*) FROM books WHERE slug = $1 AND author = $2`, m0021Slug(i), b.author) != 1 {
			t.Errorf("books.author değişmemeli: %q", b.author)
		}
	}
	assertLiveCodeAfter0021(t, db)
	assertBackfillRepeatable0021(t, db)
	assertConstraints0021(t, db)

	if _, err := provider.DownTo(ctx, 20); err != nil {
		t.Fatalf("0021 geri alınamadı: %v", err)
	}
	if db.count(`SELECT count(*) FROM information_schema.tables WHERE table_name IN ('authors', 'author_names', 'book_authors')`) != 0 {
		t.Error("Down üç tabloyu da kaldırmalı")
	}
	if db.count(`SELECT count(*) FROM pg_proc WHERE proname = 'backfill_book_authors'`) != 0 {
		t.Error("Down taşıma fonksiyonunu da kaldırmalı")
	}
	// Testte bir kitap silindi, üç kitap eklendi.
	if got := db.count(`SELECT count(*) FROM books`); got != len(m0021Books)+2 {
		t.Errorf("Down kitaplara dokunmamalı: %d kitap, beklenen %d", got, len(m0021Books)+2)
	}
}

func m0021Slug(i int) string { return slug.Numbered("kitap", i+1) }

// assertAuthors0021: beklenen yazarlar, beklenen slug'larla; fazlası yok. Her yazarın bir yazım satırı var.
func assertAuthors0021(t *testing.T, db schemaDB) {
	t.Helper()
	if got := db.count(`SELECT count(*) FROM authors`); got != len(m0021Authors) {
		t.Errorf("%d yazar açıldı, beklenen %d", got, len(m0021Authors))
	}
	for _, a := range m0021Authors {
		var got string
		err := db.conn.QueryRowContext(db.ctx, `SELECT slug FROM authors WHERE name = $1`, a.name).Scan(&got)
		if err != nil {
			t.Errorf("yazar %q: %v", a.name, err)
			continue
		}
		if got != a.slug {
			t.Errorf("yazar %q: slug = %q, beklenen %q", a.name, got, a.slug)
		}
		if a.sameAsGo && got != slug.Make(a.name) {
			t.Errorf("yazar %q: SQL slug'ı %q, slug.Make %q; ikisi aynı olmalı", a.name, got, slug.Make(a.name))
		}
	}
	if db.count(`SELECT count(*) FROM authors a
		WHERE (SELECT count(*) FROM author_names n WHERE n.author_id = a.id AND n.name = a.name AND n.name_fold = search_fold(a.name)) <> 1`) != 0 {
		t.Error("her yazarın, adının katlanmış hâliyle tam bir yazım satırı olmalı")
	}
	if db.count(`SELECT count(*) FROM author_names WHERE name_fold IN (search_fold('Bekleyen Yazar'), search_fold('Reddedilen Yazar'))`) != 0 {
		t.Error("bekleyen ve reddedilen önerilerin yazarı kayda geçmemeli")
	}
}

// assertBookAuthors0021: her kitabın yazarları, sırayla ("ad|ad"). Taşınmayan kitapta bağ yok.
func assertBookAuthors0021(t *testing.T, db schemaDB) {
	t.Helper()
	want := []string{
		"Fyodor Dostoyevski", "Fyodor Dostoyevski", "Alan Donovan|Brian Kernighan",
		"ORHAN KEMAL", "ORHAN KEMAL", "Oğuz Atay", "Yaşar Kemal", "Straße", "Strasse", "老子",
		"Stanisław Lem", "Brooks|Frederick P.", "", "",
	}
	for i, w := range want {
		var got sql.NullString
		err := db.conn.QueryRowContext(db.ctx, `
			SELECT string_agg(a.name, '|' ORDER BY ba.position)
			FROM books b
			LEFT JOIN book_authors ba ON ba.book_id = b.id
			LEFT JOIN authors a ON a.id = ba.author_id
			WHERE b.slug = $1`, m0021Slug(i)).Scan(&got)
		if err != nil {
			t.Fatal(err)
		}
		if got.String != w {
			t.Errorf("kitap %d (%q): yazarlar = %q, beklenen %q", i+1, m0021Books[i].author, got.String, w)
		}
	}
	if db.count(`SELECT count(*) FROM book_authors ba
		WHERE ba.position <> (SELECT count(*) FROM book_authors o WHERE o.book_id = ba.book_id AND o.position <= ba.position)`) != 0 {
		t.Error("sıra 1'den başlamalı ve boşluksuz olmalı")
	}
}

// assertSlugCollision0021: iki ayrı yazarın slug'ı çakışınca biri sayı alır ve ikisi de geçerli kalır.
// Hangisinin sayı aldığı katlanmış ad sırasına bağlıdır: "strase" < "strasse", yani "Straße" önce
// işlenir ve sayısız adresi alır (beklenen tablo m0021Authors'ta).
func assertSlugCollision0021(t *testing.T, db schemaDB) {
	t.Helper()
	if db.count(`SELECT count(*) FROM authors WHERE slug IN ('strasse', 'strasse-2')`) != 2 {
		t.Error("çakışan iki yazar 'strasse' ve 'strasse-2' adreslerini almalı")
	}
	if db.count(`SELECT count(*) FROM authors WHERE slug !~ '^[a-z0-9]+(-[a-z0-9]+)*$'`) != 0 {
		t.Error("bütün slug'lar adres kalıbına uymalı")
	}
}

// assertLiveCodeAfter0021: canlıdaki kod kitap eklemeye devam eder; eklediği kitap yazarsız kalır
// (yeni kod yayına girene kadar; daraltma taşımayı yeniden koşar).
func assertLiveCodeAfter0021(t *testing.T, db schemaDB) {
	t.Helper()
	db.must(liveCreateBook, "Sonradan", "sonradan", "Yeni Yazar", "", nil, "tr", "APPROVED", nil)
	if db.count(`SELECT count(*) FROM book_authors ba JOIN books b ON b.id = ba.book_id WHERE b.slug = 'sonradan'`) != 0 {
		t.Error("eski kodun eklediği kitabın yazar bağı olmamalı")
	}
}

// assertBackfillRepeatable0021: taşıma fonksiyonu yeniden çağrılabilir. Bağlı kitaplara ve var olan
// yazarlara dokunmaz; yalnız sonradan eklenmiş bağsız kitapları bağlar (demo verisi ve daraltma
// migration'ı böyle kullanır). Eski kodun eklediği "sonradan" kitabı da burada bağlanır.
func assertBackfillRepeatable0021(t *testing.T, db schemaDB) {
	t.Helper()
	before := db.count(`SELECT count(*) FROM authors`)
	links := db.count(`SELECT count(*) FROM book_authors`)
	// Var olan bir yazar (farklı yazımla) + yeni bir yazar; bekleyen kitap yine taşınmaz.
	db.must(`INSERT INTO books (title, slug, author, language, status) VALUES
		('Yeni', 'yeni-kitap', 'FYODOR DOSTOYEVSKİ, Yepyeni Yazar', 'tr', 'APPROVED'),
		('Bekleyen', 'yeni-bekleyen', 'Hâlâ Bekleyen', 'tr', 'PENDING')`)
	if got := db.count(`SELECT backfill_book_authors()`); got != 2 {
		t.Errorf("iki bağsız kitap bağlanmalı (sonradan + yeni-kitap): %d", got)
	}
	if got := db.count(`SELECT count(*) FROM authors`); got != before+2 {
		t.Errorf("yalnız iki yeni yazar açılmalı (Yeni Yazar, Yepyeni Yazar): %d → %d", before, got)
	}
	if got := db.count(`SELECT count(*) FROM book_authors`); got != links+3 {
		t.Errorf("üç yeni bağ bekleniyordu: %d → %d", links, got)
	}
	if db.count(`SELECT count(*) FROM book_authors ba JOIN books b ON b.id = ba.book_id JOIN authors a ON a.id = ba.author_id
		WHERE b.slug = 'yeni-kitap' AND a.slug = 'fyodor-dostoyevski' AND ba.position = 1`) != 1 {
		t.Error("var olan yazar farklı yazımla da eşleşmeli ve yeniden açılmamalı")
	}
	if got := db.count(`SELECT backfill_book_authors()`); got != 0 {
		t.Errorf("ikinci çağrı hiçbir şey yapmamalı: %d", got)
	}
	if db.count(`SELECT count(*) FROM authors`) != before+2 || db.count(`SELECT count(*) FROM book_authors`) != links+3 {
		t.Error("ikinci çağrı yazar ya da bağ eklememeli")
	}
}

func assertConstraints0021(t *testing.T, db schemaDB) {
	t.Helper()
	db.must(`INSERT INTO authors (name, slug) VALUES ('İkinci Dostoyevski', 'ikinci-dostoyevski')`)
	if db.try(`INSERT INTO author_names (name_fold, author_id, name)
		SELECT search_fold('FYODOR DOSTOYEVSKİ'), id, 'FYODOR DOSTOYEVSKİ' FROM authors WHERE slug = 'ikinci-dostoyevski'`) == nil {
		t.Error("aynı yazım iki yazara verilememeli")
	}
	if db.try(`INSERT INTO authors (name, slug) VALUES ('Kötü Adres', 'Kötü Adres')`) == nil {
		t.Error("kalıba uymayan slug reddedilmeli")
	}
	if db.try(`INSERT INTO authors (name, slug) VALUES ('   ', 'bos-ad')`) == nil {
		t.Error("boş ad reddedilmeli")
	}
	if db.try(`DELETE FROM authors WHERE slug = 'fyodor-dostoyevski'`) == nil {
		t.Error("kitabı olan yazar silinememeli")
	}
	db.must(`DELETE FROM books WHERE slug = $1`, m0021Slug(2)) // ortak yazarlı kitap
	if db.count(`SELECT count(*) FROM book_authors ba JOIN authors a ON a.id = ba.author_id WHERE a.slug IN ('alan-donovan', 'brian-kernighan')`) != 0 {
		t.Error("kitap silinince yazar bağları da gitmeli")
	}
	db.must(`DELETE FROM authors WHERE slug = 'alan-donovan'`) // artık kitabı yok: silinebilir
	if db.count(`SELECT count(*) FROM author_names WHERE name_fold = search_fold('Alan Donovan')`) != 0 {
		t.Error("yazar silinince yazımları da gitmeli")
	}
}
