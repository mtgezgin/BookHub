package authors

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mtgezgin/bookhub/backend/internal/books"
	"github.com/mtgezgin/bookhub/backend/internal/testdb"
)

// createAuthor, benzersiz adresli bir yazar açar ve test bitince siler. Temizlik sırası: t.Cleanup
// ters sırada çalışır; kitaplar yazardan SONRA açıldığı için önce silinir ve bağları da gider
// (kitabı olan yazar silinemez, ON DELETE RESTRICT).
func createAuthor(t *testing.T, pool *pgxpool.Pool, name string) (id int64, slug string) {
	t.Helper()
	slug = testdb.Unique("yazar")
	if err := pool.QueryRow(context.Background(),
		`INSERT INTO authors (name, slug, bio) VALUES ($1, $2, 'Kısa biyografi.') RETURNING id`, name, slug).Scan(&id); err != nil {
		t.Fatalf("yazar açılamadı: %v", err)
	}
	t.Cleanup(func() { testdb.Exec(t, pool, "DELETE FROM authors WHERE id = $1", id) })
	return id, slug
}

func link(t *testing.T, pool *pgxpool.Pool, bookID, authorID int64, position int) {
	t.Helper()
	testdb.Exec(t, pool, `INSERT INTO book_authors (book_id, author_id, position) VALUES ($1, $2, $3)`, bookID, authorID, position)
}

// TestRepositoryRealDB: yazar sayfası yalnız yayındaki kitapları sayar ve listeler; yayında kitabı
// olmayan yazar "yok"tur; kitaplar en yeni önce ve sayfalar kararlı.
func TestRepositoryRealDB(t *testing.T) {
	pool := testdb.Pool(t)
	repo := NewRepository(pool)
	ctx := context.Background()

	authorID, slug := createAuthor(t, pool, "Entegrasyon Yazarı")
	first := testdb.CreateBook(t, pool, "", books.StatusApproved)
	second := testdb.CreateBook(t, pool, "", books.StatusApproved)
	third := testdb.CreateBook(t, pool, "", books.StatusApproved)
	pending := testdb.CreateBook(t, pool, "", books.StatusPending)
	archived := testdb.CreateBook(t, pool, "", books.StatusArchived)
	for _, id := range []int64{first, second, third, pending, archived} {
		link(t, pool, id, authorID, 1)
	}
	// Sıra created_at'e göre; üçü de aynı anda açılmış olabilir, o yüzden açıkça yazılır.
	testdb.Exec(t, pool, `UPDATE books SET created_at = now() - interval '2 days' WHERE id = $1`, first)
	testdb.Exec(t, pool, `UPDATE books SET created_at = now() - interval '1 day' WHERE id = ANY($1)`, []int64{second, third})

	t.Run("yazar: yalnız yayındaki kitaplar sayılır", func(t *testing.T) { repoAuthorCountsPublished(t, repo, ctx, authorID, slug) })

	t.Run("kitaplar: en yeni önce, eşitlikte büyük kimlik önce; bekleyen ve arşivdeki yok", func(t *testing.T) { repoBooksOrder(t, repo, ctx, authorID, first, second, third) })

	t.Run("sayfalama: ikinci sayfa birincinin kaldığı yerden devam eder", func(t *testing.T) { repoBooksPaging(t, repo, ctx, authorID, first, second, third) })

	t.Run("yayında kitabı olmayan yazar → ErrNotFound", func(t *testing.T) { repoHiddenAuthor(t, pool, repo, ctx) })

	t.Run("olmayan adres → ErrNotFound", func(t *testing.T) { repoUnknownSlug(t, repo, ctx) })
}

func repoAuthorCountsPublished(t *testing.T, repo *Repository, ctx context.Context, authorID int64, slug string) {
	a, err := repo.Get(ctx, slug)
	if err != nil {
		t.Fatalf("yazar okunamadı: %v", err)
	}
	if a.ID != authorID || a.Name != "Entegrasyon Yazarı" || a.Bio != "Kısa biyografi." || a.BookCount != 3 {
		t.Errorf("beklenmeyen yazar: %+v (3 kitap bekleniyordu)", a)
	}
}

func repoBooksOrder(t *testing.T, repo *Repository, ctx context.Context, authorID, first, second, third int64) {
	list, err := repo.Books(ctx, authorID, 10, 0)
	if err != nil {
		t.Fatalf("kitaplar okunamadı: %v", err)
	}
	got := make([]int64, 0, len(list))
	for _, b := range list {
		got = append(got, b.ID)
	}
	want := []int64{third, second, first}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] || got[2] != want[2] {
		t.Errorf("sıra = %v, beklenen %v", got, want)
	}
}

func repoBooksPaging(t *testing.T, repo *Repository, ctx context.Context, authorID, first, second, third int64) {
	page1, err := repo.Books(ctx, authorID, 2, 0)
	if err != nil {
		t.Fatal(err)
	}
	page2, err := repo.Books(ctx, authorID, 2, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(page1) != 2 || len(page2) != 1 || page1[0].ID != third || page1[1].ID != second || page2[0].ID != first {
		t.Errorf("sayfalar beklenmedik: %d + %d kitap", len(page1), len(page2))
	}
}

func repoHiddenAuthor(t *testing.T, pool *pgxpool.Pool, repo *Repository, ctx context.Context) {
	hiddenID, hiddenSlug := createAuthor(t, pool, "Görünmeyen Yazar")
	only := testdb.CreateBook(t, pool, "", books.StatusPending)
	link(t, pool, only, hiddenID, 1)
	if _, err := repo.Get(ctx, hiddenSlug); !errors.Is(err, ErrNotFound) {
		t.Errorf("yalnız bekleyen kitabı olan yazar: istenen ErrNotFound, gelen %v", err)
	}
}

func repoUnknownSlug(t *testing.T, repo *Repository, ctx context.Context) {
	if _, err := repo.Get(ctx, testdb.Unique("yok")); !errors.Is(err, ErrNotFound) {
		t.Errorf("istenen ErrNotFound, gelen %v", err)
	}
}

// TestBookAuthorsOrderRealDB: kitabın yazarları kapaktaki sırayla döner (ada ya da kimliğe göre değil);
// yazar kaydı olmayan kitapta liste boştur.
func TestBookAuthorsOrderRealDB(t *testing.T) {
	pool := testdb.Pool(t)
	bookRepo := books.NewRepository(pool)
	ctx := context.Background()

	// Kimlik ve ad sırası kapak sırasının TERSİ olsun: sıralama gerçekten position'a göre mi?
	secondID, _ := createAuthor(t, pool, "Aaa İkinci Yazar")
	firstID, firstSlug := createAuthor(t, pool, "Zzz Birinci Yazar")
	book := testdb.CreateBook(t, pool, "", books.StatusApproved)
	link(t, pool, book, firstID, 1)
	link(t, pool, book, secondID, 2)

	list, err := bookRepo.Authors(ctx, book)
	if err != nil {
		t.Fatalf("yazarlar okunamadı: %v", err)
	}
	if len(list) != 2 || list[0].ID != firstID || list[0].Slug != firstSlug || list[0].Name != "Zzz Birinci Yazar" || list[1].ID != secondID {
		t.Errorf("kapak sırası bekleniyordu: %+v", list)
	}

	bare := testdb.CreateBook(t, pool, "", books.StatusApproved)
	none, err := bookRepo.Authors(ctx, bare)
	if err != nil || len(none) != 0 {
		t.Errorf("yazar kaydı olmayan kitap: boş liste bekleniyordu, gelen %+v (%v)", none, err)
	}
}

// TestAuthorLiteratureRealDB: yazar sayfası edebiyatı adı ve adresiyle taşır (Faz 19B); edebiyatsız
// yazarda alan nil'dir, edebiyat silinince yazar edebiyatsız kalır.
func TestAuthorLiteratureRealDB(t *testing.T) {
	pool := testdb.Pool(t)
	repo := NewRepository(pool)
	ctx := context.Background()

	authorID, slug := createAuthor(t, pool, "Edebiyatlı Yazar")
	link(t, pool, testdb.CreateBook(t, pool, "", books.StatusApproved), authorID, 1)

	if a, err := repo.Get(ctx, slug); err != nil || a.Literature != nil {
		t.Fatalf("edebiyatsız yazar: Literature nil olmalı (%+v, %v)", a.Literature, err)
	}

	litSlug := testdb.Unique("edebiyat")
	var litID int64
	if err := pool.QueryRow(ctx, `INSERT INTO literatures (name, slug) VALUES ($1, $2) RETURNING id`, "Edebiyat "+litSlug, litSlug).Scan(&litID); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { testdb.Exec(t, pool, "DELETE FROM literatures WHERE id = $1", litID) })
	testdb.Exec(t, pool, `UPDATE authors SET literature_id = $1 WHERE id = $2`, litID, authorID)

	a, err := repo.Get(ctx, slug)
	if err != nil || a.Literature == nil || a.Literature.Slug != litSlug || a.Literature.Name != "Edebiyat "+litSlug || a.BookCount != 1 {
		t.Fatalf("edebiyatlı yazar: %+v (%+v), %v", a, a.Literature, err)
	}

	testdb.Exec(t, pool, "DELETE FROM literatures WHERE id = $1", litID)
	if a, err := repo.Get(ctx, slug); err != nil || a.Literature != nil {
		t.Errorf("edebiyat silinince yazar kalmalı ve edebiyatsız olmalı (%+v, %v)", a.Literature, err)
	}
}
