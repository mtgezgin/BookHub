package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/mtgezgin/bookhub/backend/internal/library"
)

// TestReadingStats: GET /api/me/reading-stats sözleşmesi (Faz 20). Sayma kuralları depo testinde
// (internal/library, gerçek veritabanı); burada sınır doğrulaması, kimlik ve cevabın biçimi.
func TestReadingStats(t *testing.T) {
	t.Run("geçersiz yıl 400, depoya gidilmez", testReadingStatsBadYear)
	t.Run("token yok → 401, depoya gidilmez", testReadingStatsNoToken)
	t.Run("depo hatası 500, ayrıntı sızmaz", testReadingStatsStoreError)
	t.Run("boş özet: 12 sıfır ve boş diziler (null değil)", testReadingStatsEmpty)
	t.Run("dolu özet: kullanıcı token'dan, yıl sorgudan, günler YYYY-AA-GG", testReadingStatsFull)
}

// testReadingStatsBadYear: TestReadingStats içindeki "geçersiz yıl 400, depoya gidilmez" alt testi.
func testReadingStatsBadYear(t *testing.T) {
	for _, q := range []string{"", "?year=", "?year=abc", "?year=999", "?year=10000", "?year=-2026", "?year=2026.5", "?year=20%2026"} {
		fake := &fakeLibrary{}
		rec := do(t, libraryRouter(fake), http.MethodGet, "/api/me/reading-stats"+q, "")
		if rec.Code != http.StatusBadRequest || errorCode(t, rec) != "validation_error" || fake.calls != 0 {
			t.Errorf("%q: status %d (%s), depo çağrısı %d", q, rec.Code, rec.Body, fake.calls)
		}
	}
}

// testReadingStatsNoToken: TestReadingStats içindeki "token yok → 401, depoya gidilmez" alt testi.
func testReadingStatsNoToken(t *testing.T) {
	fake := &fakeLibrary{}
	rec := do(t, newRouter(deps{library: fake, tokens: fakeVerifier{}}), http.MethodGet, "/api/me/reading-stats?year=2026", "")
	if rec.Code != http.StatusUnauthorized || fake.calls != 0 {
		t.Errorf("status %d, depo çağrısı %d; istenen 401 ve 0", rec.Code, fake.calls)
	}
}

// testReadingStatsStoreError: TestReadingStats içindeki "depo hatası 500, ayrıntı sızmaz" alt testi.
func testReadingStatsStoreError(t *testing.T) {
	rec := do(t, libraryRouter(&fakeLibrary{err: errors.New("pg: bağlantı koptu")}), http.MethodGet, "/api/me/reading-stats?year=2026", "")
	if rec.Code != http.StatusInternalServerError || errorCode(t, rec) != "internal" || strings.Contains(rec.Body.String(), "pg:") {
		t.Errorf("status %d (%s)", rec.Code, rec.Body)
	}
}

// testReadingStatsEmpty: TestReadingStats içindeki "boş özet: 12 sıfır ve boş diziler (null değil)" alt testi.
func testReadingStatsEmpty(t *testing.T) {
	rec := do(t, libraryRouter(&fakeLibrary{stats: library.Stats{Year: 2026}}), http.MethodGet, "/api/me/reading-stats?year=2026", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d (%s)", rec.Code, rec.Body)
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(rec.Body.Bytes(), &raw); err != nil {
		t.Fatal(err)
	}
	if string(raw["by_month"]) != "[0,0,0,0,0,0,0,0,0,0,0,0]" || string(raw["years"]) != "[]" || string(raw["items"]) != "[]" {
		t.Errorf("by_month %s, years %s, items %s", raw["by_month"], raw["years"], raw["items"])
	}
	// Sözleşme: kişisel bir cevap; kullanıcı kimliği gibi bir alan sızmamalı (GO_CONVENTIONS §11).
	checkContract(t, raw, []string{"year", "finished_count", "distinct_books", "by_month", "undated_finished_count", "years", "items", "items_truncated"})
}

// testReadingStatsFull: TestReadingStats içindeki "dolu özet: kullanıcı token'dan, yıl sorgudan, günler YYYY-AA-GG" alt testi.
func testReadingStatsFull(t *testing.T) {
	started := time.Date(2026, 11, 2, 0, 0, 0, 0, time.UTC)
	stats := library.Stats{
		Year: 2026, FinishedCount: 3, DistinctBooks: 2, UndatedFinishedCount: 1, Years: []int32{2026, 2025}, Truncated: true,
		Items: []library.FinishedReading{
			{LogID: 41, StartedOn: &started, EndedOn: time.Date(2026, 11, 20, 0, 0, 0, 0, time.UTC), BookID: 5, Title: "1984", Slug: "1984", Author: "George Orwell", CoverURL: "https://ornek.test/k.jpg", InCatalog: true},
			{LogID: 40, EndedOn: time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC), BookID: 9, Title: "Arşivde"},
		},
	}
	stats.ByMonth[2], stats.ByMonth[10] = 1, 2
	fake := &fakeLibrary{stats: stats}
	rec := do(t, libraryRouter(fake), http.MethodGet, "/api/me/reading-stats?year=2026", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d (%s)", rec.Code, rec.Body)
	}
	if fake.gotUser != 7 || fake.gotYear != 2026 {
		t.Errorf("depoya giden: kullanıcı %d, yıl %d", fake.gotUser, fake.gotYear)
	}
	var got readingStatsResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	var raw struct {
		Items []map[string]json.RawMessage `json:"items"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &raw); err != nil || len(raw.Items) != 2 {
		t.Fatalf("cevap çözülemedi: %v (%s)", err, rec.Body)
	}
	checkContract(t, raw.Items[0], []string{"log_id", "ended_on", "started_on", "in_catalog", "book"})
	var book map[string]json.RawMessage
	if err := json.Unmarshal(raw.Items[0]["book"], &book); err != nil {
		t.Fatal(err)
	}
	checkContract(t, book, []string{"id", "title", "slug", "author", "cover_url"})
	if got.Year != 2026 || got.FinishedCount != 3 || got.DistinctBooks != 2 || got.UndatedFinishedCount != 1 || !got.ItemsTruncated {
		t.Errorf("sayılar: %+v", got)
	}
	if got.ByMonth[2] != 1 || got.ByMonth[10] != 2 || len(got.Years) != 2 || len(got.Items) != 2 {
		t.Errorf("aylar %v, yıllar %v, %d satır", got.ByMonth, got.Years, len(got.Items))
	}
	first, second := got.Items[0], got.Items[1]
	if first.LogID != 41 || first.EndedOn != "2026-11-20" || first.StartedOn == nil || *first.StartedOn != "2026-11-02" || !first.InCatalog {
		t.Errorf("ilk satır: %+v", first)
	}
	if first.Book != (statsBookResponse{ID: 5, Title: "1984", Slug: "1984", Author: "George Orwell", CoverURL: "https://ornek.test/k.jpg"}) {
		t.Errorf("ilk satırın kitabı: %+v", first.Book)
	}
	if second.StartedOn != nil || second.InCatalog || !strings.Contains(rec.Body.String(), `"started_on":null`) {
		t.Errorf("ikinci satır: %+v", second)
	}
}
