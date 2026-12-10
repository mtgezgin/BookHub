package library_test

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mtgezgin/bookhub/backend/internal/books"
	"github.com/mtgezgin/bookhub/backend/internal/library"
	"github.com/mtgezgin/bookhub/backend/internal/testdb"
)

// addLog, günlüğe doğrudan SQL'le kapanmış bir okuma yazar (servisten bağımsız kurulum). ended boş
// string = bitiş günü bilinmiyor ("zaten okudum").
func addLog(t *testing.T, pool *pgxpool.Pool, user, book int64, outcome, ended string) int64 {
	t.Helper()
	var endedOn *string
	if ended != "" {
		endedOn = &ended
	}
	var id int64
	err := pool.QueryRow(context.Background(),
		`INSERT INTO reading_log (user_id, book_id, outcome, ended_on) VALUES ($1, $2, $3, $4::date) RETURNING id`,
		user, book, outcome, endedOn).Scan(&id)
	if err != nil {
		t.Fatalf("günlük satırı yazılamadı: %v", err)
	}
	return id
}

func mustStats(t *testing.T, repo *library.Repository, user int64, year int32) library.Stats {
	t.Helper()
	s, err := repo.Stats(context.Background(), user, year)
	if err != nil {
		t.Fatalf("özet okunamadı: %v", err)
	}
	return s
}

// TestReadingStatsRealDB: Faz 20'nin sayma kuralları (issue #175, kriter 7–10) gerçek veritabanında.
func TestReadingStatsRealDB(t *testing.T) {
	pool := testdb.Pool(t)
	repo, svc := library.NewRepository(pool), library.NewService(pool)

	t.Run("hiç okuması olmayan okur: sıfırlar, boş ama nil olmayan listeler", func(t *testing.T) { testStatsEmpty(t, pool, repo) })
	t.Run("sayma kuralları: tekrar okuma, yarım bırakma, tarihsiz, yıl sınırı", func(t *testing.T) { testStatsCountingRules(t, pool, repo) })
	t.Run("bitiş günü düzeltilince toplam başka aya ve yıla geçer", func(t *testing.T) { testStatsDateFix(t, pool, repo, svc) })
	t.Run("başkasının okuması görünmez", func(t *testing.T) { testStatsHidesOthers(t, pool, repo) })
	t.Run("arşivlenmiş kitap sayılır, in_catalog false", func(t *testing.T) { testStatsArchivedBook(t, pool, repo) })
	t.Run("liste tavanda kesilir, sayılar tam kalır", func(t *testing.T) { testStatsTruncation(t, pool, repo) })
}

// testStatsEmpty: TestReadingStatsRealDB içindeki "hiç okuması olmayan okur: sıfırlar, boş ama nil olmayan listeler" alt testi.
func testStatsEmpty(t *testing.T, pool *pgxpool.Pool, repo *library.Repository) {
	s := mustStats(t, repo, testdb.CreateUser(t, pool, "Yeni"), 2026)
	if s.FinishedCount != 0 || s.DistinctBooks != 0 || s.UndatedFinishedCount != 0 || s.ByMonth != [12]int64{} {
		t.Errorf("sayılar sıfır olmalıydı: %+v", s)
	}
	if s.Years == nil || s.Items == nil || len(s.Years) != 0 || len(s.Items) != 0 || s.Truncated {
		t.Errorf("listeler boş ve nil olmayan olmalıydı: %+v", s)
	}
}

// testStatsCountingRules: TestReadingStatsRealDB içindeki "sayma kuralları: tekrar okuma, yarım bırakma, tarihsiz, yıl sınırı" alt testi.
func testStatsCountingRules(t *testing.T, pool *pgxpool.Pool, repo *library.Repository) {
	user := testdb.CreateUser(t, pool, "Okur")
	a := testdb.CreateBook(t, pool, "", books.StatusApproved)
	b := testdb.CreateBook(t, pool, "", books.StatusApproved)
	addLog(t, pool, user, a, "FINISHED", "2026-03-05")
	last := addLog(t, pool, user, a, "FINISHED", "2026-12-31") // aynı kitabın ikinci bitişi; yılın son günü
	addLog(t, pool, user, b, "FINISHED", "2026-03-20")
	addLog(t, pool, user, b, "ABANDONED", "2026-04-01") // yarım bırakılan hiçbir sayıya girmez
	addLog(t, pool, user, b, "FINISHED", "")            // tarihi bilinmiyor
	addLog(t, pool, user, b, "FINISHED", "2027-01-01")  // sonraki yılın ilk günü
	addLog(t, pool, user, b, "FINISHED", "2025-12-31")  // önceki yılın son günü

	s := mustStats(t, repo, user, 2026)
	if s.FinishedCount != 3 || s.DistinctBooks != 2 {
		t.Errorf("2026: okuma %d (3), farklı kitap %d (2)", s.FinishedCount, s.DistinctBooks)
	}
	want := [12]int64{}
	want[2], want[11] = 2, 1 // Mart 2, Aralık 1
	if s.ByMonth != want {
		t.Errorf("aylar %v, istenen %v", s.ByMonth, want)
	}
	if s.UndatedFinishedCount != 1 {
		t.Errorf("tarihsiz %d, istenen 1", s.UndatedFinishedCount)
	}
	if len(s.Years) != 3 || s.Years[0] != 2027 || s.Years[1] != 2026 || s.Years[2] != 2025 {
		t.Errorf("yıllar %v, istenen [2027 2026 2025]", s.Years)
	}
	if len(s.Items) != 3 || s.Items[0].LogID != last || s.Items[0].BookID != a || !s.Items[0].InCatalog {
		t.Errorf("liste en yeni bitişle başlamalıydı: %+v", s.Items)
	}
	if got := mustStats(t, repo, user, 2027); got.FinishedCount != 1 || got.ByMonth[0] != 1 || got.UndatedFinishedCount != 1 {
		t.Errorf("2027: %+v", got)
	}
	if got := mustStats(t, repo, user, 2024); got.FinishedCount != 0 || len(got.Items) != 0 || len(got.Years) != 3 {
		t.Errorf("kaydı olmayan yıl: %+v", got)
	}
}

// testStatsDateFix: TestReadingStatsRealDB içindeki "bitiş günü düzeltilince toplam başka aya ve yıla geçer" alt testi.
func testStatsDateFix(t *testing.T, pool *pgxpool.Pool, repo *library.Repository, svc *library.Service) {
	ctx := context.Background()
	f := newFixture(t, pool)
	putState(t, pool, f, library.StatusReading)
	sh, err := svc.Do(ctx, f.user, f.book, library.CommandInput{Command: library.CmdFinish, EndedOn: day(t, "2026-11-23")})
	if err != nil {
		t.Fatal(err)
	}
	if s := mustStats(t, repo, f.user, 2026); s.FinishedCount != 1 || s.ByMonth[10] != 1 {
		t.Fatalf("bitirince Kasım 1 olmalıydı: %+v", s)
	}
	if _, err := svc.UpdateLogDates(ctx, f.user, sh.Log[0].ID, nil, day(t, "2026-12-02")); err != nil {
		t.Fatal(err)
	}
	if s := mustStats(t, repo, f.user, 2026); s.ByMonth[10] != 0 || s.ByMonth[11] != 1 || s.FinishedCount != 1 {
		t.Errorf("Aralık'a geçmeliydi: %+v", s)
	}
	if _, err := svc.UpdateLogDates(ctx, f.user, sh.Log[0].ID, day(t, "2025-01-01"), day(t, "2025-01-10")); err != nil {
		t.Fatal(err)
	}
	if s := mustStats(t, repo, f.user, 2026); s.FinishedCount != 0 || len(s.Items) != 0 {
		t.Errorf("2026'dan çıkmalıydı: %+v", s)
	}
	if s := mustStats(t, repo, f.user, 2025); s.FinishedCount != 1 || s.ByMonth[0] != 1 || s.Items[0].StartedOn == nil {
		t.Errorf("2025 Ocak'a girmeliydi: %+v", s)
	}
}

// testStatsHidesOthers: TestReadingStatsRealDB içindeki "başkasının okuması görünmez" alt testi.
func testStatsHidesOthers(t *testing.T, pool *pgxpool.Pool, repo *library.Repository) {
	alice, bob := testdb.CreateUser(t, pool, "Ali"), testdb.CreateUser(t, pool, "Bora")
	book := testdb.CreateBook(t, pool, "", books.StatusApproved)
	addLog(t, pool, alice, book, "FINISHED", "2026-06-01")
	addLog(t, pool, alice, book, "FINISHED", "")
	if s := mustStats(t, repo, bob, 2026); s.FinishedCount != 0 || s.UndatedFinishedCount != 0 || len(s.Years) != 0 || len(s.Items) != 0 {
		t.Errorf("başkasının kaydı sızdı: %+v", s)
	}
}

// testStatsArchivedBook: TestReadingStatsRealDB içindeki "arşivlenmiş kitap sayılır, in_catalog false" alt testi.
func testStatsArchivedBook(t *testing.T, pool *pgxpool.Pool, repo *library.Repository) {
	user := testdb.CreateUser(t, pool, "Okur")
	book := testdb.CreateBook(t, pool, "", books.StatusApproved)
	addLog(t, pool, user, book, "FINISHED", "2026-02-02")
	testdb.Exec(t, pool, `UPDATE books SET status = $2 WHERE id = $1`, book, books.StatusArchived)
	s := mustStats(t, repo, user, 2026)
	if s.FinishedCount != 1 || len(s.Items) != 1 || s.Items[0].InCatalog {
		t.Errorf("arşivlenmiş kitap: %+v", s)
	}
}

// testStatsTruncation: TestReadingStatsRealDB içindeki "liste tavanda kesilir, sayılar tam kalır" alt testi.
func testStatsTruncation(t *testing.T, pool *pgxpool.Pool, repo *library.Repository) {
	user := testdb.CreateUser(t, pool, "Çok okuyan")
	book := testdb.CreateBook(t, pool, "", books.StatusApproved)
	testdb.Exec(t, pool, `INSERT INTO reading_log (user_id, book_id, outcome, ended_on)
		SELECT $1, $2, 'FINISHED', '2026-05-01' FROM generate_series(1, $3)`, user, book, library.MaxFinishedItems+1)
	s := mustStats(t, repo, user, 2026)
	if !s.Truncated || len(s.Items) != library.MaxFinishedItems {
		t.Errorf("kesilme: truncated %v, %d satır", s.Truncated, len(s.Items))
	}
	if s.FinishedCount != library.MaxFinishedItems+1 || s.DistinctBooks != 1 || s.ByMonth[4] != library.MaxFinishedItems+1 {
		t.Errorf("sayılar listeden bağımsız tam olmalıydı: %d %d %d", s.FinishedCount, s.DistinctBooks, s.ByMonth[4])
	}
}
