package literatures

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mtgezgin/bookhub/backend/internal/books"
	"github.com/mtgezgin/bookhub/backend/internal/testdb"
)

// createLiterature, benzersiz adlı ve adresli bir edebiyat açar, test bitince siler (yazarları
// edebiyatsız kalır: ON DELETE SET NULL).
func createLiterature(t *testing.T, pool *pgxpool.Pool) (id int64, slug string) {
	t.Helper()
	slug = testdb.Unique("edebiyat")
	if err := pool.QueryRow(context.Background(),
		`INSERT INTO literatures (name, slug, description) VALUES ($1, $2, 'Kısa açıklama.') RETURNING id`, "Edebiyat "+slug, slug).Scan(&id); err != nil {
		t.Fatalf("edebiyat açılamadı: %v", err)
	}
	t.Cleanup(func() { testdb.Exec(t, pool, "DELETE FROM literatures WHERE id = $1", id) })
	return id, slug
}

// createAuthor, edebiyata bağlı (literatureID nil ise edebiyatsız) bir yazar açar. Temizlik sırası:
// kitaplar yazardan SONRA açılır ki önce silinsin (kitabı olan yazar silinemez).
func createAuthor(t *testing.T, pool *pgxpool.Pool, name string, literatureID *int64) int64 {
	t.Helper()
	var id int64
	if err := pool.QueryRow(context.Background(),
		`INSERT INTO authors (name, slug, literature_id) VALUES ($1, $2, $3) RETURNING id`, name, testdb.Unique("yazar"), literatureID).Scan(&id); err != nil {
		t.Fatalf("yazar açılamadı: %v", err)
	}
	t.Cleanup(func() { testdb.Exec(t, pool, "DELETE FROM authors WHERE id = $1", id) })
	return id
}

func link(t *testing.T, pool *pgxpool.Pool, bookID, authorID int64, position int) {
	t.Helper()
	testdb.Exec(t, pool, `INSERT INTO book_authors (book_id, author_id, position) VALUES ($1, $2, $3)`, bookID, authorID, position)
}

// litFixture, TestRepositoryRealDB'nin kurduğu dünya.
type litFixture struct {
	id        int64
	slug      string
	zeynep    int64 // "Zzz Zeynep": solo + ortak (2 yayında kitap)
	ali       int64 // "Aaa Ali": ortak + bekleyen (1 yayında kitap)
	solo      int64 // eski kitap, yalnız Zeynep
	shared    int64 // yeni kitap, Zeynep ve Ali birlikte
	emptySlug string
	hidden    string // yalnız bekleyen kitaplı yazarı olan edebiyat
}

// TestRepositoryRealDB: edebiyatın sayıları ve listeleri yalnız yayındaki kitaplara bakar; ortak
// yazarlı kitap bir kez sayılır ve bir kez listelenir; boş edebiyat "yok"tur.
func TestRepositoryRealDB(t *testing.T) {
	pool := testdb.Pool(t)
	repo := NewRepository(pool)
	ctx := context.Background()

	var f litFixture
	f.id, f.slug = createLiterature(t, pool)
	_, f.emptySlug = createLiterature(t, pool)
	hiddenID, hiddenSlug := createLiterature(t, pool)
	f.hidden = hiddenSlug

	f.zeynep = createAuthor(t, pool, "Zzz Zeynep", &f.id)
	f.ali = createAuthor(t, pool, "Aaa Ali", &f.id)
	waiting := createAuthor(t, pool, "Mmm Bekleyen", &f.id)   // yalnız bekleyen kitabı var: sayılmaz
	outsider := createAuthor(t, pool, "Edebiyatsız", nil)     // başka kitap, edebiyat yok
	hiddenAuthor := createAuthor(t, pool, "Gizli", &hiddenID) // edebiyatının tek yazarı, kitabı bekliyor

	f.solo = testdb.CreateBook(t, pool, "", books.StatusApproved)
	f.shared = testdb.CreateBook(t, pool, "", books.StatusApproved)
	alisPending := testdb.CreateBook(t, pool, "", books.StatusPending)
	archived := testdb.CreateBook(t, pool, "", books.StatusArchived)
	waitingBook := testdb.CreateBook(t, pool, "", books.StatusPending)
	other := testdb.CreateBook(t, pool, "", books.StatusApproved)
	hiddenBook := testdb.CreateBook(t, pool, "", books.StatusPending)
	link(t, pool, f.solo, f.zeynep, 1)
	link(t, pool, f.shared, f.zeynep, 1)
	link(t, pool, f.shared, f.ali, 2)
	link(t, pool, alisPending, f.ali, 1)
	link(t, pool, archived, f.zeynep, 1)
	link(t, pool, waitingBook, waiting, 1)
	link(t, pool, other, outsider, 1)
	link(t, pool, hiddenBook, hiddenAuthor, 1)
	testdb.Exec(t, pool, `UPDATE books SET created_at = now() - interval '2 days' WHERE id = $1`, f.solo)

	t.Run("sayılar: yayında kitabı olan 2 yazar, 2 kitap (ortak kitap bir kez)", func(t *testing.T) { repoCounts(t, repo, ctx, f) })
	t.Run("liste: dolu edebiyat var; boş ve yalnız bekleyen kitaplı edebiyat yok", func(t *testing.T) { repoList(t, repo, ctx, f) })
	t.Run("yazarlar: ada göre, kitap sayılarıyla; bekleyen kitaplı yazar yok; sayfalı", func(t *testing.T) { repoAuthors(t, repo, ctx, f) })
	t.Run("kitaplar: en yeni önce, ortak kitap bir kez; bekleyen ve arşivdeki yok; sayfalı", func(t *testing.T) { repoBooks(t, repo, ctx, f) })
	t.Run("boş, gizli ve olmayan edebiyat → ErrNotFound", func(t *testing.T) { repoNotFound(t, repo, ctx, f) })
	t.Run("önbellek: sayılar süre dolana kadar eski, sonra taze", func(t *testing.T) { repoCache(t, pool, ctx, f) })
}

func repoCounts(t *testing.T, repo *Repository, ctx context.Context, f litFixture) {
	l, err := repo.Get(ctx, f.slug)
	if err != nil {
		t.Fatalf("edebiyat okunamadı: %v", err)
	}
	if l.ID != f.id || l.Name != "Edebiyat "+f.slug || l.Description != "Kısa açıklama." || l.AuthorCount != 2 || l.BookCount != 2 {
		t.Errorf("beklenmeyen edebiyat: %+v (2 yazar, 2 kitap bekleniyordu)", l)
	}
}

func repoList(t *testing.T, repo *Repository, ctx context.Context, f litFixture) {
	list, err := repo.List(ctx)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, l := range list {
		seen[l.Slug] = true
		if l.BookCount == 0 || l.AuthorCount == 0 {
			t.Errorf("listede boş edebiyat olmamalı: %+v", l)
		}
	}
	if !seen[f.slug] || seen[f.emptySlug] || seen[f.hidden] {
		t.Errorf("dolu=%v boş=%v gizli=%v; istenen true, false, false", seen[f.slug], seen[f.emptySlug], seen[f.hidden])
	}
}

func repoAuthors(t *testing.T, repo *Repository, ctx context.Context, f litFixture) {
	list, err := repo.Authors(ctx, f.id, 10, 0)
	if err != nil {
		t.Fatalf("yazarlar okunamadı: %v", err)
	}
	if len(list) != 2 || list[0].ID != f.ali || list[0].BookCount != 1 || list[1].ID != f.zeynep || list[1].BookCount != 2 {
		t.Fatalf("istenen [Ali: 1 kitap, Zeynep: 2 kitap], gelen %+v", list)
	}
	page2, err := repo.Authors(ctx, f.id, 1, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(page2) != 1 || page2[0].ID != f.zeynep {
		t.Errorf("ikinci sayfa Zeynep olmalı: %+v", page2)
	}
}

func repoBooks(t *testing.T, repo *Repository, ctx context.Context, f litFixture) {
	list, err := repo.Books(ctx, f.id, 10, 0)
	if err != nil {
		t.Fatalf("kitaplar okunamadı: %v", err)
	}
	if len(list) != 2 || list[0].ID != f.shared || list[1].ID != f.solo {
		t.Fatalf("istenen [ortak, solo], gelen %d kitap", len(list))
	}
	page2, err := repo.Books(ctx, f.id, 1, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(page2) != 1 || page2[0].ID != f.solo {
		t.Errorf("ikinci sayfa eski kitap olmalı: %+v", page2)
	}
}

func repoNotFound(t *testing.T, repo *Repository, ctx context.Context, f litFixture) {
	for name, slug := range map[string]string{"boş": f.emptySlug, "gizli": f.hidden, "olmayan": testdb.Unique("yok")} {
		if _, err := repo.Get(ctx, slug); !errors.Is(err, ErrNotFound) {
			t.Errorf("%s edebiyat: istenen ErrNotFound, gelen %v", name, err)
		}
	}
}

// repoCache: önbellek açıkken yeni yayınlanan kitap sayıya süre dolunca yansır; kitap listesi
// önbelleğe alınmaz, hemen görünür.
func repoCache(t *testing.T, pool *pgxpool.Pool, ctx context.Context, f litFixture) {
	repo := NewRepository(pool)
	repo.UseCache(time.Minute)
	clock := time.Now()
	repo.cache.now = func() time.Time { return clock }

	if l, err := repo.Get(ctx, f.slug); err != nil || l.BookCount != 2 {
		t.Fatalf("ilk okuma: %+v, %v", l, err)
	}
	fresh := testdb.CreateBook(t, pool, "", books.StatusApproved)
	link(t, pool, fresh, f.ali, 1)

	if l, _ := repo.Get(ctx, f.slug); l.BookCount != 2 {
		t.Errorf("süre dolmadan sayı değişmemeli: %d", l.BookCount)
	}
	if list, err := repo.Books(ctx, f.id, 10, 0); err != nil || len(list) != 3 || list[0].ID != fresh {
		t.Errorf("yeni kitap listede hemen ve en başta görünmeli: %d kitap, %v", len(list), err)
	}
	// Dönen liste çağıranındır: bozulursa önbellek etkilenmez.
	list, _ := repo.List(ctx)
	for i := range list {
		list[i].BookCount = -1
	}
	if l, _ := repo.Get(ctx, f.slug); l.BookCount != 2 {
		t.Errorf("çağıranın değişikliği önbelleğe sızdı: %d", l.BookCount)
	}

	clock = clock.Add(time.Minute + time.Second)
	if l, _ := repo.Get(ctx, f.slug); l.BookCount != 3 {
		t.Errorf("süre dolunca sayı tazelenmeli: %d", l.BookCount)
	}
}
