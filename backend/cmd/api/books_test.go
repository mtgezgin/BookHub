package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/mtgezgin/bookhub/backend/internal/authors"
	"github.com/mtgezgin/bookhub/backend/internal/books"
	"github.com/mtgezgin/bookhub/backend/internal/db"
	"github.com/mtgezgin/bookhub/backend/internal/ratings"
)

// fakeBooks, bookStore'un SAHTE uygulaması: ne dönmesi söylendiyse onu döner.
// Gerçek DB yok → saf birim testi. (Interface'i tüketen tarafta tanımlamanın meyvesi.)
type fakeBooks struct {
	book     db.BookView
	list     []db.BookView
	total    int64
	filter   *books.ListFilter // List'e gelen filtreyi yakalamak için (nil = yakalama)
	genres   map[int64][]db.Genre
	err      error
	setErr   error
	genreErr error
	// Faz 16: detay uçlarının baskı listesi.
	editions    []db.Edition
	editionsErr error
	// Faz 19A: detayın yazar kayıtları.
	authors    []books.AuthorRef
	authorsErr error
}

func (f fakeBooks) Get(context.Context, int64) (db.BookView, error) { return f.book, f.err }
func (f fakeBooks) List(_ context.Context, lf books.ListFilter) ([]db.BookView, int64, error) {
	if f.filter != nil {
		*f.filter = lf
	}
	return f.list, f.total, f.err
}

// Search, List ile aynı sahte veriyi arama biçiminde döner: kitaplar f.list'ten, türleri f.genres'ten.
func (f fakeBooks) Search(_ context.Context, lf books.ListFilter) ([]books.SearchHit, int64, error) {
	if f.filter != nil {
		*f.filter = lf
	}
	hits := make([]books.SearchHit, 0, len(f.list))
	for _, b := range f.list {
		hits = append(hits, books.SearchHit{Book: b, Genres: f.genres[b.ID]})
	}
	return hits, f.total, f.err
}
func (f fakeBooks) GenresForBook(_ context.Context, id int64) ([]db.Genre, error) {
	return f.genres[id], f.genreErr
}
func (f fakeBooks) GenresForBooks(context.Context, []int64) (map[int64][]db.Genre, error) {
	return f.genres, f.genreErr
}
func (f fakeBooks) SetGenres(context.Context, int64, []int64) error { return f.setErr }
func (f fakeBooks) Editions(context.Context, int64) ([]db.Edition, error) {
	return f.editions, f.editionsErr
}
func (f fakeBooks) Authors(context.Context, int64) ([]books.AuthorRef, error) {
	return f.authors, f.authorsErr
}

func do(t *testing.T, h http.Handler, method, url, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, url, strings.NewReader(body))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func errorCode(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	var env errorBody
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		t.Fatalf("hata cevabı geçerli JSON değil: %v (gövde: %s)", err, rec.Body)
	}
	return env.Error.Code
}

// TestHandleGetBook, GET /api/books/{id}'nin hata HARİTALAMASINI doğrular:
// geçersiz girdi → 400, yok → 404, repo hatası → 500, var → 200 + DTO.
func TestHandleGetBook(t *testing.T) {
	tests := []struct {
		name       string
		url        string
		fake       fakeBooks
		wantStatus int
		wantCode   string // "" = başarı beklenir
	}{
		{name: "geçerli id → 200", url: "/api/books/1", fake: fakeBooks{book: db.BookView{ID: 1, Title: "Clean Code"}}, wantStatus: http.StatusOK},
		{name: "olmayan id → 404", url: "/api/books/999", fake: fakeBooks{err: books.ErrNotFound}, wantStatus: http.StatusNotFound, wantCode: "not_found"},
		{name: "sayı olmayan id → 400 (sorguya gitmeden)", url: "/api/books/abc", wantStatus: http.StatusBadRequest, wantCode: "invalid_id"},
		{name: "sıfır id → 400", url: "/api/books/0", wantStatus: http.StatusBadRequest, wantCode: "invalid_id"},
		{name: "repo hatası → 500", url: "/api/books/1", fake: fakeBooks{err: errors.New("x")}, wantStatus: http.StatusInternalServerError, wantCode: "internal"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := do(t, newRouter(deps{books: tt.fake}), http.MethodGet, tt.url, "")
			if rec.Code != tt.wantStatus {
				t.Fatalf("durum kodu: istenen %d, gelen %d (gövde: %s)", tt.wantStatus, rec.Code, rec.Body)
			}
			if tt.wantCode != "" {
				if got := errorCode(t, rec); got != tt.wantCode {
					t.Errorf("error.code: istenen %q, gelen %q", tt.wantCode, got)
				}
				return
			}
			var got bookResponse
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatalf("kitap cevabı geçerli JSON değil: %v", err)
			}
			if got.ID != tt.fake.book.ID || got.Title != tt.fake.book.Title {
				t.Errorf("kitap yanlış: istenen %+v, gelen %+v", tt.fake.book, got)
			}
		})
	}
}

// TestHandlersDoNotLeakInternalErrors, "detay log'a, istemciye değil" kuralını ÜÇ uç
// için GÖVDE üzerinden kanıtlar: error.code'un "internal" olması yetmez — sürücü/şema
// bilgisi taşıyan metnin cevabın hiçbir yerinde geçmemesi gerekir.
func TestHandlersDoNotLeakInternalErrors(t *testing.T) {
	const driverDetail = `ERROR: relation "books" does not exist (SQLSTATE 42P01) @ 10.0.0.7:5432`
	fake := fakeBooks{err: fmt.Errorf("kitap sorgusu (id=1): %w", errors.New(driverDetail))}
	// admin token'ı public uçlarda etkisiz, admin ucunda gerekli.
	router := adminRouter(deps{books: fake, moderation: &fakeModeration{err: fake.err}})

	for _, c := range []struct{ method, url, body string }{
		{http.MethodGet, "/api/books/1", ""},
		{http.MethodGet, "/api/books", ""},
		{http.MethodPost, "/api/admin/books", `{"title":"T","slug":"t","author_ids":[1]}`},
	} {
		t.Run(c.method+" "+c.url, func(t *testing.T) {
			rec := do(t, router, c.method, c.url, c.body)
			if rec.Code != http.StatusInternalServerError {
				t.Fatalf("durum kodu: istenen 500, gelen %d", rec.Code)
			}
			body := rec.Body.String()
			for _, leak := range []string{"relation", "SQLSTATE", "42P01", "10.0.0.7", "5432", "kitap sorgusu"} {
				if strings.Contains(body, leak) {
					t.Errorf("iç detay gövdeye sızdı (%q): %s", leak, body)
				}
			}
		})
	}
}

// TestHandleListBooks: boş sayfada items "[]" (null DEĞİL); dolu sayfada İÇERİK, SIRA ve
// sayfalama bilgisi korunur (yalnızca eleman sayısına bakmak, boş kayıtlar dönen bir
// hatayı kaçırırdı).
func TestHandleListBooks(t *testing.T) {
	t.Run("boş sayfa → items [] (null değil)", func(t *testing.T) {
		rec := do(t, newRouter(deps{books: fakeBooks{}}), http.MethodGet, "/api/books", "")
		if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"items":[]`) {
			t.Fatalf("istenen 200 + items:[], gelen %d %s", rec.Code, rec.Body)
		}
	})

	t.Run("dolu sayfa → içerik, sıra ve toplam korunur", func(t *testing.T) {
		fake := fakeBooks{total: 42, list: []db.BookView{
			{ID: 7, Title: "The Go Programming Language"},
			{ID: 3, Title: "Clean Code"},
		}}
		rec := do(t, newRouter(deps{books: fake}), http.MethodGet, "/api/books", "")
		var got bookPage
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil || rec.Code != http.StatusOK {
			t.Fatalf("istenen 200 + JSON, gelen %d %v", rec.Code, err)
		}
		if len(got.Items) != 2 || got.Items[0].ID != 7 || got.Items[1].ID != 3 {
			t.Errorf("içerik/sıra bozuldu: %+v", got.Items)
		}
		if got.Total != 42 || got.Limit != defaultPageLimit || got.Offset != 0 {
			t.Errorf("sayfa bilgisi yanlış: total=%d limit=%d offset=%d", got.Total, got.Limit, got.Offset)
		}
	})
}

// TestListBooksQueryParams, sorgu parametrelerinin filtreye DOĞRU aktarıldığını ve
// geçersiz değerlerin sorguya hiç gitmeden 400 aldığını doğrular.
func TestListBooksQueryParams(t *testing.T) {
	valid := []struct {
		url  string
		want books.ListFilter
	}{
		{"/api/books", books.ListFilter{Limit: 20}},
		{"/api/books?genre=bilim-kurgu&q=%20dune%20&limit=5&offset=10", books.ListFilter{Genre: "bilim-kurgu", Query: "dune", Limit: 5, Offset: 10}},
		{"/api/books?limit=100", books.ListFilter{Limit: 100}},
		{"/api/books?sort=newest", books.ListFilter{Limit: 20}},
		// Puan sırası ağırlıklı skor ister: m router'dan (config), oy yokken C'nin yerine geçen
		// değer ratings'ten gelir (books, ratings'i içe aktaramaz: ratings books'u aktarıyor).
		{"/api/books?sort=rating", books.ListFilter{Sort: books.SortRating, ColdStart: ratings.ColdStartMean, Limit: 20}},
		// Aramada sıra: verilmezse (ya da relevance) varsayılan = ilgi sırası; newest ve rating açıkça taşınır.
		{"/api/books?q=dune", books.ListFilter{Query: "dune", Limit: 20}},
		{"/api/books?q=dune&sort=relevance", books.ListFilter{Query: "dune", Limit: 20}},
		{"/api/books?q=dune&sort=newest", books.ListFilter{Query: "dune", Sort: books.SortNewest, Limit: 20}},
		{"/api/books?q=dune&sort=rating", books.ListFilter{Query: "dune", Sort: books.SortRating, ColdStart: ratings.ColdStartMean, Limit: 20}},
		// Aramasız istekte relevance'ın karşılığı yok: adreste kalmış değer 400 üretmez, varsayılana düşer.
		{"/api/books?sort=relevance", books.ListFilter{Limit: 20}},
	}
	for _, tc := range valid {
		t.Run(tc.url, func(t *testing.T) {
			var got books.ListFilter
			rec := do(t, newRouter(deps{books: fakeBooks{filter: &got}}), http.MethodGet, tc.url, "")
			if rec.Code != http.StatusOK {
				t.Fatalf("durum kodu: istenen 200, gelen %d (%s)", rec.Code, rec.Body)
			}
			if got != tc.want {
				t.Errorf("filtre: istenen %+v, gelen %+v", tc.want, got)
			}
		})
	}

	for _, url := range []string{
		"/api/books?limit=0", "/api/books?limit=101", "/api/books?limit=abc",
		"/api/books?offset=-1", "/api/books?offset=10001",
		"/api/books?genre=Kötü%20Slug", "/api/books?q=" + strings.Repeat("a", maxQueryLen+1),
		"/api/books?sort=title",
		// Geçersiz UTF-8 ve NUL: veritabanına ulaşsaydı 500 olurdu (REVIEW_FEEDBACK F30).
		"/api/books?q=%FF", "/api/books?q=a%00b", "/api/books?q=a%C3",
	} {
		t.Run("400: "+url[:min(len(url), 40)], func(t *testing.T) {
			rec := do(t, newRouter(deps{books: fakeBooks{}}), http.MethodGet, url, "")
			if rec.Code != http.StatusBadRequest || errorCode(t, rec) != "validation_error" {
				t.Errorf("istenen 400 validation_error, gelen %d %s", rec.Code, rec.Body)
			}
		})
	}
}

// TestHandleCreateBook, create ucunun girdi doğrulamasını ve hata haritalamasını doğrular.
// "status gönderilirse 400" bir REGRESYON testidir: bu uç bir ara istemcinin status
// yollayıp kitabını kendi yayına almasına izin veriyordu (mass-assignment).
func TestHandleCreateBook(t *testing.T) {
	const valid = `{"title":"The Go Programming Language","slug":"gopl","author_ids":[1]}`
	long := strings.Repeat("ş", maxTitleLen+1) // rune sayar: "ş" 2 bayt ama 1 karakter

	tests := []struct {
		name       string
		body       string
		fake       fakeModeration
		wantStatus int
		wantCode   string // "" = başarı
	}{
		{name: "geçerli gövde → 201", body: valid, fake: fakeModeration{book: db.BookView{ID: 7}}, wantStatus: http.StatusCreated},
		{name: "yayın yılı alt sınırı 1450 kabul", body: `{"title":"T","slug":"t","author_ids":[1],"publication_year":1450}`, wantStatus: http.StatusCreated},
		{name: "tam sınırda başlık (300 karakter) kabul", body: `{"title":"` + strings.Repeat("ş", maxTitleLen) + `","slug":"t","author_ids":[1]}`, wantStatus: http.StatusCreated},

		{name: "REGRESYON: istemci status yollarsa → 400", body: `{"title":"S","slug":"s","author_ids":[1],"status":"APPROVED"}`, wantStatus: http.StatusBadRequest, wantCode: "invalid_json"},
		{name: "bilinmeyen alan (typo) → 400", body: `{"titel":"Y","slug":"y","author_ids":[1]}`, wantStatus: http.StatusBadRequest, wantCode: "invalid_json"},
		{name: "yarım JSON → 400", body: `{"title": "yarım`, wantStatus: http.StatusBadRequest, wantCode: "invalid_json"},
		{name: "söz dizimi hatası → 400", body: `{"title":,}`, wantStatus: http.StatusBadRequest, wantCode: "invalid_json"},
		{name: "yanlış tip → 400", body: `{"title":123,"slug":"s","author_ids":[1]}`, wantStatus: http.StatusBadRequest, wantCode: "invalid_json"},
		{name: "boş gövde → 400", body: ``, wantStatus: http.StatusBadRequest, wantCode: "invalid_json"},
		{name: "iki JSON nesnesi → 400", body: valid + `{"title":"ikinci"}`, wantStatus: http.StatusBadRequest, wantCode: "invalid_json"},

		{name: "zorunlu alanlar eksik → 400", body: `{"description":"x"}`, wantStatus: http.StatusBadRequest, wantCode: "validation_error"},
		{name: "yalnız boşluk başlık → 400", body: `{"title":"   ","slug":"s","author_ids":[1]}`, wantStatus: http.StatusBadRequest, wantCode: "validation_error"},
		{name: "301 karakterlik başlık → 400", body: `{"title":"` + long + `","slug":"s","author_ids":[1]}`, wantStatus: http.StatusBadRequest, wantCode: "validation_error"},
		{name: "geçersiz slug → 400", body: `{"title":"T","slug":"Kötü Slug!","author_ids":[1]}`, wantStatus: http.StatusBadRequest, wantCode: "validation_error"},
		{name: "javascript: kapak URL'si → 400 (XSS)", body: `{"title":"T","slug":"t","author_ids":[1],"cover_url":"javascript:alert(1)"}`, wantStatus: http.StatusBadRequest, wantCode: "validation_error"},
		{name: "geçersiz dil kodu → 400", body: `{"title":"T","slug":"t","author_ids":[1],"language":"türkçe"}`, wantStatus: http.StatusBadRequest, wantCode: "validation_error"},
		{name: "page_count 0 → 400", body: `{"title":"T","slug":"t","author_ids":[1],"page_count":0}`, wantStatus: http.StatusBadRequest, wantCode: "validation_error"},
		{name: "yayın yılı 1449 → 400", body: `{"title":"T","slug":"t","author_ids":[1],"publication_year":1449}`, wantStatus: http.StatusBadRequest, wantCode: "validation_error"},
		{name: "yayın yılı 9999 → 400", body: `{"title":"T","slug":"t","author_ids":[1],"publication_year":9999}`, wantStatus: http.StatusBadRequest, wantCode: "validation_error"},

		// Faz 19C: yazar METNİ kabul edilmez; kitap var olan yazar kayıtlarıyla eklenir.
		{name: "author metni → 400 (bilinmeyen alan)", body: `{"title":"T","slug":"t","author":"Donovan"}`, wantStatus: http.StatusBadRequest, wantCode: "invalid_json"},
		{name: "author_ids yanında author → 400", body: `{"title":"T","slug":"t","author_ids":[1],"author":"Donovan"}`, wantStatus: http.StatusBadRequest, wantCode: "invalid_json"},
		{name: "author_ids yok → 400", body: `{"title":"T","slug":"t"}`, wantStatus: http.StatusBadRequest, wantCode: "validation_error"},
		{name: "author_ids boş → 400", body: `{"title":"T","slug":"t","author_ids":[]}`, wantStatus: http.StatusBadRequest, wantCode: "validation_error"},
		{name: "author_ids sıfır ya da negatif → 400", body: `{"title":"T","slug":"t","author_ids":[1,0]}`, wantStatus: http.StatusBadRequest, wantCode: "validation_error"},
		{name: "21 yazar → 400", body: `{"title":"T","slug":"t","author_ids":[` + strings.TrimSuffix(strings.Repeat("1,", maxAuthorsPerBook+1), ",") + `]}`, wantStatus: http.StatusBadRequest, wantCode: "validation_error"},
		{name: "olmayan yazar → 400 unknown_author", body: valid, fake: fakeModeration{err: authors.ErrUnknown}, wantStatus: http.StatusBadRequest, wantCode: "unknown_author"},
		{name: "veritabanı kuralı (yazarsız yayın) → 409 authors_required", body: valid, fake: fakeModeration{err: authors.ErrRequired}, wantStatus: http.StatusConflict, wantCode: "authors_required"},

		{name: "aynı slug → 409 (500 değil)", body: valid, fake: fakeModeration{err: books.ErrDuplicateSlug}, wantStatus: http.StatusConflict, wantCode: "slug_conflict"},
		{name: "repo hatası → 500", body: valid, fake: fakeModeration{err: errors.New("x")}, wantStatus: http.StatusInternalServerError, wantCode: "internal"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := do(t, adminRouter(deps{books: fakeBooks{}, moderation: &tt.fake}), http.MethodPost, "/api/admin/books", tt.body)
			if rec.Code != tt.wantStatus {
				t.Fatalf("durum kodu: istenen %d, gelen %d (gövde: %s)", tt.wantStatus, rec.Code, rec.Body)
			}
			if tt.wantCode != "" {
				if got := errorCode(t, rec); got != tt.wantCode {
					t.Errorf("error.code: istenen %q, gelen %q", tt.wantCode, got)
				}
			}
		})
	}
}

// TestHandleCreateBookWritesExactParams, handler'ın servise NE GEÇTİĞİNİ alan alan
// doğrular (cevaba değil). Bir alanı karıştırmak (slug↔author), düşürmek (yıl=nil)
// ya da istemcinin değerini ezmek (language hep "tr") bu testi kırar. Statü artık
// handler'ın değil servisin kararı (bkz. moderation.Service.CreateApproved) — handler
// onu BOŞ geçmeli; aktör ise token'daki admin olmalı.
func TestHandleCreateBookWritesExactParams(t *testing.T) {
	year, pages := int32(2015), int32(380)

	t.Run("tüm alanlar aynen, trim uygulanmış, statü handler'da belirlenmiyor", func(t *testing.T) {
		fake := &fakeModeration{book: db.BookView{ID: 1}}
		body := `{"title":"  The Go Programming Language  ","slug":"gopl","author_ids":[7,3],
			"description":" Go'nun kutsal kitabı ","cover_url":"https://example.test/gopl.jpg",
			"publication_year":2015,"page_count":380,"language":"en"}`
		rec := do(t, adminRouter(deps{moderation: fake}), http.MethodPost, "/api/admin/books", body)
		if rec.Code != http.StatusCreated {
			t.Fatalf("durum kodu: istenen 201, gelen %d (gövde: %s)", rec.Code, rec.Body)
		}
		want := books.CreateParams{
			CreateBookParams: db.CreateBookParams{
				Title: "The Go Programming Language", Slug: "gopl",
				Description: "Go'nun kutsal kitabı", PublicationYear: &year, Language: "en",
			},
			CoverURL: "https://example.test/gopl.jpg", PageCount: &pages,
		}
		assertParams(t, fake.gotCreate, want)
		// Yazar METNİ servise gitmez (kayıtlardan üretilir); kimlikler kapak sırasıyla gider.
		if !slices.Equal(fake.gotAuthorIDs, []int64{7, 3}) {
			t.Errorf("author_ids sırasıyla servise gitmeli: %v", fake.gotAuthorIDs)
		}
		if fake.gotActor != 1 || fake.calls[0] != "CreateApproved" {
			t.Errorf("CreateApproved token'daki admin (1) ile çağrılmalı: aktör %d, çağrılar %v", fake.gotActor, fake.calls)
		}
	})

	t.Run("slug gönderilmezse başlıktan türetilir (Türkçe karakterler dahil)", testCreateBookDerivesSlug)

	// REGRESYON (review bulgusu F4): 300 karakterlik GEÇERLİ bir başlıktan türetilen slug
	// 120 sınırını aşıp isteği reddettiriyordu — istemci slug göndermemişken.
	t.Run("uzun başlıktan türetilen slug sınıra kesilir", testCreateBookTruncatesSlug)

	t.Run("language gönderilmezse varsayılan tr (DB DEFAULT devreye girmez)", testCreateBookDefaultLanguage)
}

// testCreateBookDerivesSlug: TestHandleCreateBookWritesExactParams içindeki "slug gönderilmezse başlıktan türetilir (Türkçe karakterler dahil)" alt testi.
func testCreateBookDerivesSlug(t *testing.T) {
	fake := &fakeModeration{book: db.BookView{ID: 1}}
	rec := do(t, adminRouter(deps{moderation: fake}), http.MethodPost, "/api/admin/books", `{"title":"Şeker Portakalı","author_ids":[1]}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("durum kodu: istenen 201, gelen %d (%s)", rec.Code, rec.Body)
	}
	if fake.gotCreate.Slug != "seker-portakali" {
		t.Errorf("türetilen slug: istenen %q, gelen %q", "seker-portakali", fake.gotCreate.Slug)
	}
}

// testCreateBookTruncatesSlug: TestHandleCreateBookWritesExactParams içindeki "uzun başlıktan türetilen slug sınıra kesilir" alt testi.
func testCreateBookTruncatesSlug(t *testing.T) {
	fake := &fakeModeration{book: db.BookView{ID: 1}}
	title := strings.TrimSpace(strings.Repeat("Çok Uzun Bir Başlık ", 15)) // ~300 karakter
	rec := do(t, adminRouter(deps{moderation: fake}), http.MethodPost, "/api/admin/books", `{"title":"`+title+`","author_ids":[1]}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("durum kodu: istenen 201, gelen %d (%s)", rec.Code, rec.Body)
	}
	if n := len(fake.gotCreate.Slug); n == 0 || n > maxSlugLen || strings.HasSuffix(fake.gotCreate.Slug, "-") {
		t.Errorf("slug 1-%d karakter ve tiresiz bitmeli: %d %q", maxSlugLen, n, fake.gotCreate.Slug)
	}
}

// testCreateBookDefaultLanguage: TestHandleCreateBookWritesExactParams içindeki "language gönderilmezse varsayılan tr (DB DEFAULT devreye girmez)" alt testi.
func testCreateBookDefaultLanguage(t *testing.T) {
	fake := &fakeModeration{book: db.BookView{ID: 1}}
	rec := do(t, adminRouter(deps{moderation: fake}), http.MethodPost, "/api/admin/books", `{"title":"T","slug":"t","author_ids":[1]}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("durum kodu: istenen 201, gelen %d", rec.Code)
	}
	if fake.gotCreate.Language != defaultLanguage || fake.gotCreate.PublicationYear != nil || fake.gotCreate.PageCount != nil {
		t.Errorf("varsayılanlar yanlış: %+v", fake.gotCreate)
	}
}

// assertParams, pointer alanlar yüzünden struct'lar == ile karşılaştırılamadığı için
// alan alan kıyaslar.
func assertParams(t *testing.T, got, want books.CreateParams) {
	t.Helper()
	deref := func(p *int32) string {
		if p == nil {
			return "nil"
		}
		return fmt.Sprint(*p)
	}
	type row struct{ field, got, want string }
	for _, r := range []row{
		{"Title", got.Title, want.Title},
		{"Slug", got.Slug, want.Slug},
		{"Author", got.Author, want.Author},
		{"Description", got.Description, want.Description},
		{"CoverURL", got.CoverURL, want.CoverURL},
		{"PublicationYear", deref(got.PublicationYear), deref(want.PublicationYear)},
		{"PageCount", deref(got.PageCount), deref(want.PageCount)},
		{"Language", got.Language, want.Language},
		{"Status", got.Status, want.Status},
	} {
		if r.got != r.want {
			t.Errorf("%s: istenen %q, gelen %q", r.field, r.want, r.got)
		}
	}
}

// TestHandleListBooksGenresError: kitap listesi geldi ama toplu tür yüklemesi
// (GenresForBooks) başarısız → türleri eksik bir sayfa değil, 500 internal.
func TestHandleListBooksGenresError(t *testing.T) {
	fake := fakeBooks{total: 1, list: []db.BookView{{ID: 7, Title: "Go"}}, genreErr: errors.New("tür sorgusu koptu")}
	rec := do(t, newRouter(deps{books: fake}), http.MethodGet, "/api/books", "")
	if rec.Code != http.StatusInternalServerError || errorCode(t, rec) != "internal" {
		t.Errorf("500 internal bekleniyordu: %d %s", rec.Code, rec.Body)
	}
}

// TestListBooksRatingMinVotesFromDeps, router'a verilen ratingMinVotes'un (RATING_MIN_VOTES)
// yalnız ?sort=rating filtresine m olarak taşındığını doğrular; newest sırası m'yi taşımaz.
func TestListBooksRatingMinVotesFromDeps(t *testing.T) {
	tests := []struct {
		url  string
		want float64
	}{
		{"/api/books?sort=rating", 25},
		{"/api/books?sort=newest", 0},
	}
	for _, tc := range tests {
		t.Run(tc.url, func(t *testing.T) {
			var got books.ListFilter
			rec := do(t, newRouter(deps{books: fakeBooks{filter: &got}, ratingMinVotes: 25}), http.MethodGet, tc.url, "")
			if rec.Code != http.StatusOK {
				t.Fatalf("durum kodu: istenen 200, gelen %d (%s)", rec.Code, rec.Body)
			}
			if got.MinVotes != tc.want {
				t.Errorf("MinVotes: istenen %v, gelen %v", tc.want, got.MinVotes)
			}
		})
	}
}
