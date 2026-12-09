package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/mtgezgin/bookhub/backend/internal/books"
	"github.com/mtgezgin/bookhub/backend/internal/db"
	"github.com/mtgezgin/bookhub/backend/internal/library"
)

type fakeLibrary struct {
	statuses map[int64]string
	rows     []db.ListLibraryRow
	total    int64
	err      error

	gotUser   int64
	gotIDs    []int64
	gotFilter *library.ListFilter
	calls     int

	stats   library.Stats
	gotYear int32
}

func (f *fakeLibrary) Statuses(_ context.Context, user int64, ids []int64) (map[int64]string, error) {
	f.calls++
	f.gotUser, f.gotIDs = user, ids
	return f.statuses, f.err
}
func (f *fakeLibrary) List(_ context.Context, user int64, filter library.ListFilter) ([]db.ListLibraryRow, int64, error) {
	f.calls++
	f.gotUser, f.gotFilter = user, &filter
	return f.rows, f.total, f.err
}

func (f *fakeLibrary) Stats(_ context.Context, user int64, year int32) (library.Stats, error) {
	f.calls++
	f.gotUser, f.gotYear = user, year
	return f.stats, f.err
}

func libraryRouter(fake *fakeLibrary) http.Handler {
	return userRouter(deps{library: fake, books: fakeBooks{}})
}

type putLibraryErrorCase struct {
	name, url, body string
	err             error
	wantStatus      int
	wantCode        string
}

// TestPutLibraryEntry, Faz 15'in PUT {status} ucu: artık raf servisinin komutuna çevrilir (spec 17A
// § 3, Doğrulama 9), cevap şekli değişmez.
func TestPutLibraryEntry(t *testing.T) {
	added := time.Date(2026, 10, 18, 9, 0, 0, 0, time.UTC)

	for status, cmd := range map[string]library.Command{
		"WANT_TO_READ": library.CmdWant, "READING": library.CmdStart, "READ": library.CmdMarkRead, "ABANDONED": library.CmdAbandon,
	} {
		t.Run(status+" → "+string(cmd)+", kullanıcı token'dan", func(t *testing.T) {
			runPutLibraryCommand(t, status, added, cmd)
		})
	}

	tests := []putLibraryErrorCase{
		{"geçersiz durum", "/api/me/library/5", `{"status":"DONE"}`, nil, http.StatusBadRequest, "validation_error"},
		{"durum yok", "/api/me/library/5", `{}`, nil, http.StatusBadRequest, "validation_error"},
		{"bilinmeyen alan", "/api/me/library/5", `{"status":"READ","user_id":9}`, nil, http.StatusBadRequest, "invalid_json"},
		{"bozuk kimlik", "/api/me/library/abc", `{"status":"READ"}`, nil, http.StatusBadRequest, "invalid_id"},
		{"yayında olmayan kitap", "/api/me/library/5", `{"status":"READ"}`, books.ErrNotFound, http.StatusNotFound, "not_found"},
		{"servis hatası 404 değil", "/api/me/library/5", `{"status":"READ"}`, errors.New("db"), http.StatusInternalServerError, "internal"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runPutLibraryErrorCase(t, tt)
		})
	}

	t.Run("komuttan sonra satır yoksa 500 (servis sözleşmesi bozuk)", func(t *testing.T) {
		rec := do(t, shelfRouter(&fakeShelf{shelf: library.Shelf{BookID: 5}}), http.MethodPut, "/api/me/library/5", `{"status":"READ"}`)
		if rec.Code != http.StatusInternalServerError || errorCode(t, rec) != "internal" {
			t.Errorf("status %d (%s)", rec.Code, rec.Body)
		}
	})

	t.Run("token yok → 401", func(t *testing.T) {
		fake := &fakeShelf{}
		rec := do(t, newRouter(deps{shelf: fake, tokens: fakeVerifier{}}), http.MethodPut, "/api/me/library/5", `{"status":"READ"}`)
		if rec.Code != http.StatusUnauthorized || fake.calls != 0 {
			t.Errorf("status %d, servis çağrısı %d; istenen 401 ve 0", rec.Code, fake.calls)
		}
	})
}

// runPutLibraryCommand: TestPutLibraryEntry içindeki tablo satırlarının (döngünün) alt testi.
func runPutLibraryCommand(t *testing.T, status string, added time.Time, cmd library.Command) {
	fake := &fakeShelf{shelf: library.Shelf{BookID: 5, Entry: &db.LibraryEntry{UserID: 7, BookID: 5, Status: status, CreatedAt: added, UpdatedAt: added}}}
	rec := do(t, shelfRouter(fake), http.MethodPut, "/api/me/library/5", `{"status":"`+status+`"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d (%s)", rec.Code, rec.Body)
	}
	if fake.gotUser != 7 || fake.gotBook != 5 || fake.gotIn == nil || *fake.gotIn != (library.CommandInput{Command: cmd}) {
		t.Errorf("servise giden: user %d book %d girdi %+v", fake.gotUser, fake.gotBook, fake.gotIn)
	}
	var body map[string]json.RawMessage
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	// Faz 15'in sözleşmesi aynen: yayın penceresindeki eski arayüz bu alanları okur.
	checkContract(t, body, []string{"book_id", "status", "added_at", "updated_at"})
}

// runPutLibraryErrorCase: TestPutLibraryEntry içindeki tablo satırlarının (döngünün) alt testi.
func runPutLibraryErrorCase(t *testing.T, tt putLibraryErrorCase) {
	fake := &fakeShelf{err: tt.err}
	rec := do(t, shelfRouter(fake), http.MethodPut, tt.url, tt.body)
	if rec.Code != tt.wantStatus || errorCode(t, rec) != tt.wantCode {
		t.Errorf("status %d kod %q, istenen %d %q (%s)", rec.Code, errorCode(t, rec), tt.wantStatus, tt.wantCode, rec.Body)
	}
	if tt.err == nil && fake.calls != 0 {
		t.Errorf("geçersiz istek servise ulaşmamalı (%d çağrı)", fake.calls)
	}
}

// TestRemoveLibraryEntry, DELETE /api/me/library/{id}: "çıkar" komutu, Faz 15'teki gibi gövdesiz 204.
func TestRemoveLibraryEntry(t *testing.T) {
	fake := &fakeShelf{shelf: library.Shelf{BookID: 5}}
	rec := do(t, shelfRouter(fake), http.MethodDelete, "/api/me/library/5", "")
	if rec.Code != http.StatusNoContent || rec.Body.Len() != 0 || fake.gotUser != 7 || fake.gotBook != 5 {
		t.Errorf("status %d gövde %q, user %d, book %d", rec.Code, rec.Body, fake.gotUser, fake.gotBook)
	}
	if fake.gotIn == nil || *fake.gotIn != (library.CommandInput{Command: library.CmdRemove}) {
		t.Errorf("servise giden girdi %+v", fake.gotIn)
	}
	rec = do(t, shelfRouter(&fakeShelf{err: errors.New("db")}), http.MethodDelete, "/api/me/library/5", "")
	if rec.Code != http.StatusInternalServerError || errorCode(t, rec) != "internal" {
		t.Errorf("servis hatası: %d %s", rec.Code, rec.Body)
	}
}

func TestLibraryStatuses(t *testing.T) {
	t.Run("boş parametre → boş nesne, depo çağrılmaz", func(t *testing.T) {
		fake := &fakeLibrary{}
		rec := do(t, libraryRouter(fake), http.MethodGet, "/api/me/library/statuses?book_ids=", "")
		if rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != `{"statuses":{}}` || fake.calls != 0 {
			t.Errorf("status %d gövde %s çağrı %d", rec.Code, rec.Body, fake.calls)
		}
	})

	t.Run("tekrarlar ayıklanır, kimlik anahtarlı nesne döner", testLibraryStatusesDedup)

	many := make([]string, 101)
	for i := range many {
		many[i] = strconv.Itoa(i + 1)
	}
	for _, raw := range []string{"1,,2", "0", "-1", "x", "1.5", strings.Join(many, ",")} {
		t.Run("bozuk book_ids "+raw[:min(len(raw), 10)], func(t *testing.T) {
			fake := &fakeLibrary{}
			rec := do(t, libraryRouter(fake), http.MethodGet, "/api/me/library/statuses?book_ids="+raw, "")
			if rec.Code != http.StatusBadRequest || errorCode(t, rec) != "invalid_id" || fake.calls != 0 {
				t.Errorf("status %d kod %q çağrı %d", rec.Code, errorCode(t, rec), fake.calls)
			}
		})
	}
}

// testLibraryStatusesDedup: TestLibraryStatuses içindeki "tekrarlar ayıklanır, kimlik anahtarlı nesne döner" alt testi.
func testLibraryStatusesDedup(t *testing.T) {
	fake := &fakeLibrary{statuses: map[int64]string{3: "READ"}}
	rec := do(t, libraryRouter(fake), http.MethodGet, "/api/me/library/statuses?book_ids=3,3,4", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d (%s)", rec.Code, rec.Body)
	}
	if !slices.Equal(fake.gotIDs, []int64{3, 4}) || fake.gotUser != 7 {
		t.Errorf("depoya giden kimlikler %v, kullanıcı %d", fake.gotIDs, fake.gotUser)
	}
	if strings.TrimSpace(rec.Body.String()) != `{"statuses":{"3":"READ"}}` {
		t.Errorf("gövde %s", rec.Body)
	}
}

func TestListLibrary(t *testing.T) {
	t.Run("geçerli parametreler süzgece aynen gider", testListLibraryFilterParams)

	for _, q := range []string{"status=DONE", "rated=maybe", "sort=year", "limit=0", "genre=Bilim%20Kurgu", "q=" + strings.Repeat("a", 101), "q=%FF", "q=a%00b"} {
		t.Run("geçersiz "+q[:min(len(q), 12)], func(t *testing.T) {
			fake := &fakeLibrary{}
			rec := do(t, libraryRouter(fake), http.MethodGet, "/api/me/library?"+q, "")
			if rec.Code != http.StatusBadRequest || errorCode(t, rec) != "validation_error" || fake.calls != 0 {
				t.Errorf("status %d kod %q çağrı %d", rec.Code, errorCode(t, rec), fake.calls)
			}
		})
	}

	t.Run("öğe: kitap, durum, puanım ve katalog bilgisi", testListLibraryItem)

	t.Run("ilerleme yalnız okurken; başka durumdaki bayat değer gitmez", testListLibraryProgress)

	t.Run("boş kitaplık → items boş dizi", func(t *testing.T) {
		rec := do(t, libraryRouter(&fakeLibrary{}), http.MethodGet, "/api/me/library", "")
		if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"items":[]`) {
			t.Errorf("status %d gövde %s", rec.Code, rec.Body)
		}
	})
}

// testListLibraryFilterParams: TestListLibrary içindeki "geçerli parametreler süzgece aynen gider" alt testi.
func testListLibraryFilterParams(t *testing.T) {
	fake := &fakeLibrary{}
	rec := do(t, libraryRouter(fake), http.MethodGet,
		"/api/me/library?status=READ&q=dune&genre=bilim-kurgu&rated=no&sort=title&limit=12&offset=24", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d (%s)", rec.Code, rec.Body)
	}
	want := library.ListFilter{Status: "READ", Query: "dune", Genre: "bilim-kurgu", Rated: "no", Sort: "title", Limit: 12, Offset: 24}
	if fake.gotFilter == nil || *fake.gotFilter != want || fake.gotUser != 7 {
		t.Errorf("süzgeç %+v, kullanıcı %d; istenen %+v", fake.gotFilter, fake.gotUser, want)
	}
}

// testListLibraryItem: TestListLibrary içindeki "öğe: kitap, durum, puanım ve katalog bilgisi" alt testi.
func testListLibraryItem(t *testing.T) {
	added := time.Date(2026, 10, 18, 9, 0, 0, 0, time.UTC)
	fake := &fakeLibrary{total: 2, rows: []db.ListLibraryRow{
		{BookView: db.BookView{ID: 1, Title: "Dune"}, Status: "READ", AddedAt: added, MyRating: ptr(int16(8)), InCatalog: true},
		{BookView: db.BookView{ID: 2, Title: "Vakıf"}, Status: "READING", AddedAt: added, InCatalog: false},
	}}
	rec := do(t, libraryRouter(fake), http.MethodGet, "/api/me/library", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d (%s)", rec.Code, rec.Body)
	}
	var page struct {
		Items []struct {
			Book      struct{ ID int64 } `json:"book"`
			Status    string             `json:"status"`
			MyRating  *int               `json:"my_rating"`
			InCatalog bool               `json:"in_catalog"`
		} `json:"items"`
		Total  int64 `json:"total"`
		Limit  int32 `json:"limit"`
		Offset int32 `json:"offset"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &page); err != nil {
		t.Fatal(err)
	}
	if page.Total != 2 || page.Limit != defaultPageLimit || len(page.Items) != 2 {
		t.Fatalf("sayfa %+v", page)
	}
	first, second := page.Items[0], page.Items[1]
	if first.Book.ID != 1 || first.Status != "READ" || first.MyRating == nil || *first.MyRating != 8 || !first.InCatalog {
		t.Errorf("ilk öğe %+v", first)
	}
	if second.MyRating != nil || second.InCatalog {
		t.Errorf("ikinci öğe puansız ve katalog dışı olmalı: %+v", second)
	}
	if !strings.Contains(rec.Body.String(), `"my_rating":null`) {
		t.Errorf("puansız öğede my_rating null olmalı: %s", rec.Body)
	}
}

// testListLibraryProgress: TestListLibrary içindeki "ilerleme yalnız okurken; başka durumdaki bayat değer gitmez" alt testi.
func testListLibraryProgress(t *testing.T) {
	fake := &fakeLibrary{total: 3, rows: []db.ListLibraryRow{
		{BookView: db.BookView{ID: 1}, Status: "READING", Unit: new("page"), Progress: new(int32(42)), TotalPages: new(int32(310)), Version: 4},
		{BookView: db.BookView{ID: 2}, Status: "READING", Version: 1}, // Faz 15'ten kalan: ilerleme girilmemiş
		{BookView: db.BookView{ID: 3}, Status: "READ", Unit: new("page"), Progress: new(int32(99)), TotalPages: new(int32(310)), Version: 7},
	}}
	rec := do(t, libraryRouter(fake), http.MethodGet, "/api/me/library", "")
	var page struct {
		Items []struct {
			Unit       *string `json:"unit"`
			Progress   *int32  `json:"progress"`
			TotalPages *int32  `json:"total_pages"`
			Version    *int32  `json:"version"`
		} `json:"items"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &page); err != nil || len(page.Items) != 3 {
		t.Fatalf("cevap çözülemedi: %v (%s)", err, rec.Body)
	}
	if it := page.Items[0]; it.Unit == nil || *it.Unit != "page" || *it.Progress != 42 || *it.TotalPages != 310 {
		t.Errorf("okunan kitabın ilerlemesi eksik: %+v", it)
	}
	for i, it := range page.Items[1:] {
		if it.Unit != nil || it.Progress != nil || it.TotalPages != nil {
			t.Errorf("%d. öğede ilerleme null olmalı: %+v", i+2, it)
		}
	}
	// Sürüm (Faz 20, hızlı ilerleme): okunan her kitapta dolu (ilerleme girilmemiş olsa da), başka durumda null.
	if v0, v1, v2 := page.Items[0].Version, page.Items[1].Version, page.Items[2].Version; v0 == nil || *v0 != 4 || v1 == nil || *v1 != 1 || v2 != nil {
		t.Errorf("sürümler: %v %v %v; istenen 4, 1, null", v0, v1, v2)
	}
}

func TestLibraryStoreErrors(t *testing.T) {
	dbErr := errors.New("db")
	tests := []struct {
		name, method, url, body string
		books                   fakeBooks
		fake                    *fakeLibrary
	}{
		{"durum sorgusu depo hatası", http.MethodGet, "/api/me/library/statuses?book_ids=3", "", fakeBooks{}, &fakeLibrary{err: dbErr}},
		{"liste depo hatası", http.MethodGet, "/api/me/library", "", fakeBooks{}, &fakeLibrary{err: dbErr}},
		{"liste tür yüklemesi hatası", http.MethodGet, "/api/me/library", "", fakeBooks{genreErr: dbErr}, &fakeLibrary{total: 1, rows: []db.ListLibraryRow{{BookView: db.BookView{ID: 1, Title: "Dune"}, Status: "READ"}}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := do(t, userRouter(deps{library: tt.fake, books: tt.books}), tt.method, tt.url, tt.body)
			if rec.Code != http.StatusInternalServerError || errorCode(t, rec) != "internal" {
				t.Errorf("500 internal bekleniyordu: %d %s", rec.Code, rec.Body)
			}
		})
	}
}
