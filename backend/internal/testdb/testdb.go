// Package testdb, entegrasyon testlerinin ORTAK Postgres kurulumu.
//
// Neden ayrı paket: her entegrasyon testi aynı ~15 satırı (env kontrolü, havuz, Ping,
// temizlik) kopyalıyordu — kopyalar zamanla ayrışır (birinde timeout değişir, diğerinde
// değişmez). Tek kaynak, tek davranış.
package testdb

import (
	"context"
	"fmt"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mtgezgin/bookhub/backend/internal/database"
)

var (
	migrateOnce sync.Once
	migrateErr  error
	counter     atomic.Int64

	authorOnce sync.Once
	authorID   int64
	authorErr  error
)

// Pool, TEST_DATABASE_URL'e bağlı, şeması güncel bir havuz döner; değişken tanımlı
// değilse testi ATLAR (DB'siz `go test ./...` yeşil kalsın — CI bunu böyle koşar).
// Migration'lar süreç başına BİR kez uygulanır.
func Pool(t *testing.T) *pgxpool.Pool {
	t.Helper()

	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL tanımlı değil → entegrasyon testi atlanıyor")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	migrateOnce.Do(func() { migrateErr = database.Migrate(ctx, dsn) })
	if migrateErr != nil {
		t.Fatalf("test veritabanına migration uygulanamadı (docker compose up -d çalıştı mı?): %v", migrateErr)
	}

	pool, err := database.New(ctx, dsn, 0)
	if err != nil {
		t.Fatalf("test veritabanına bağlanılamadı: %v", err)
	}
	t.Cleanup(pool.Close)
	return pool
}

// Unique, test verisi için çakışmasız bir sonek üretir (slug/e-posta gibi UNIQUE
// alanlar). Zaman + süreç kimliği + sayaç: `go test ./...` her paketi AYRI bir süreçte, paralel ve
// aynı veritabanına karşı koşar; sayaç yalnız süreç içinde tekildir. Zaman tek başına yetmez:
// Windows'ta saat kaba (ölçüldü, 2026-11-24: sıkı döngüde 100.000 çağrının 99.996'sı aynı değer),
// iki paketin ilk kullanıcısı aynı "user-<zaman>-1" e-postasına çarpıyordu (ratings testi, aralıklı).
func Unique(prefix string) string {
	return fmt.Sprintf("%s-%d-%d-%d", prefix, time.Now().UnixNano(), os.Getpid(), counter.Add(1))
}

// Exec, temizlik gibi yardımcı sorgular için; hata testi düşürür.
// Temizlikte kendi context'ini kullanır: test context'i iptal olsa bile satır kalmasın.
func Exec(t *testing.T, pool *pgxpool.Pool, sql string, args ...any) {
	t.Helper()
	if _, err := pool.Exec(context.Background(), sql, args...); err != nil {
		t.Errorf("yardımcı sorgu başarısız (%s): %v", sql, err)
	}
}

// CreateUser, benzersiz e-postalı bir test kullanıcısı açar (giriş yapamaz: parola özeti geçersiz)
// ve test bitince siler. Paketler bunu kopyalıyordu; kopyalar ayrışmasın diye burada tek kaynak.
func CreateUser(t *testing.T, pool *pgxpool.Pool, displayName string) int64 {
	t.Helper()
	var id int64
	err := pool.QueryRow(context.Background(),
		`INSERT INTO users (email, display_name, password_hash) VALUES ($1, $2, 'x') RETURNING id`,
		Unique("user")+"@example.com", displayName).Scan(&id)
	if err != nil {
		t.Fatalf("kullanıcı açılamadı: %v", err)
	}
	t.Cleanup(func() { Exec(t, pool, "DELETE FROM users WHERE id = $1", id) })
	return id
}

// CreateBook, benzersiz slug'lı bir kitap açar ve test bitince siler. Başlık boşsa slug başlık olur.
// Yayındaki (APPROVED) kitap ortak test yazarına bağlanır: yazarsız yayında kitabı veritabanı
// reddeder (0024). Başka statüdeki kitap bağsız kalır.
func CreateBook(t *testing.T, pool *pgxpool.Pool, title, status string) int64 {
	t.Helper()
	if status == "APPROVED" {
		return CreateBookBy(t, pool, title, status, sharedAuthor(t, pool))
	}
	return CreateBookBy(t, pool, title, status)
}

// CreateBookBy, CreateBook gibi bir kitap açar ve onu AYNI İŞLEMDE verilen yazarlara, verilen
// sırayla (kapak sırası) bağlar. Yazarları testin kendisi kuruyorsa bu kullanılır.
func CreateBookBy(t *testing.T, pool *pgxpool.Pool, title, status string, authorIDs ...int64) int64 {
	t.Helper()
	ctx := context.Background()
	slug := Unique("book")
	if title == "" {
		title = slug
	}
	var id int64
	err := database.WithTx(ctx, pool, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx,
			`INSERT INTO books (title, slug, author, status) VALUES ($1, $2, 'Yazar', $3) RETURNING id`,
			title, slug, status).Scan(&id); err != nil {
			return err
		}
		for i, authorID := range authorIDs {
			if _, err := tx.Exec(ctx, `INSERT INTO book_authors (book_id, author_id, position) VALUES ($1, $2, $3)`,
				id, authorID, i+1); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("kitap açılamadı: %v", err)
	}
	t.Cleanup(func() { Exec(t, pool, "DELETE FROM books WHERE id = $1", id) })
	return id
}

// WithAuthor, write'ı tek bir transaction'da çalıştırır ve döndürdüğü kitabı aynı işlemde ortak test
// yazarına bağlar. Yayındaki kitabı uygulamanın yazar yolundan (moderation) geçmeden açan ya da
// yayına alan testler içindir: "yayındaki kitabın yazar kaydı var" kuralı COMMIT'te denetlenir
// (0024), kitap ile bağı aynı işlemde yazılmalıdır. Kitap zaten bağlıysa dokunmaz.
//
// books.author METNİNE dokunmaz (testin yazdığı metin kalır; arama testleri ona bakar). Gerçek
// yolda metin kayıtlardan üretilir; bunu sınayan testler authors/moderation paketlerindedir.
func WithAuthor(t *testing.T, pool *pgxpool.Pool, write func(tx pgx.Tx) (bookID int64)) {
	t.Helper()
	ctx := context.Background()
	author := sharedAuthor(t, pool)
	err := database.WithTx(ctx, pool, func(tx pgx.Tx) error {
		bookID := write(tx)
		_, err := tx.Exec(ctx, `INSERT INTO book_authors (book_id, author_id, position)
			SELECT $1, $2, 1 WHERE NOT EXISTS (SELECT 1 FROM book_authors WHERE book_id = $1)`, bookID, author)
		return err
	})
	if err != nil {
		t.Fatalf("kitap test yazarına bağlanamadı: %v", err)
	}
}

// sharedAuthor, bütün testlerin paylaştığı yazar kaydı (süreç başına bir kez bakılır; paralel koşan
// paketler aynı satırı bulur). Silinmez: kitapları silinince kitapsız kalır, herkese açık
// listelerde görünmez.
func sharedAuthor(t *testing.T, pool *pgxpool.Pool) int64 {
	t.Helper()
	authorOnce.Do(func() {
		ctx := context.Background()
		if _, authorErr = pool.Exec(ctx, `INSERT INTO authors (name, slug) VALUES ('Test Yazarı', 'test-yazari')
			ON CONFLICT (slug) DO NOTHING`); authorErr != nil {
			return
		}
		authorErr = pool.QueryRow(ctx, `SELECT id FROM authors WHERE slug = 'test-yazari'`).Scan(&authorID)
	})
	if authorErr != nil {
		t.Fatalf("ortak test yazarı açılamadı: %v", authorErr)
	}
	return authorID
}
