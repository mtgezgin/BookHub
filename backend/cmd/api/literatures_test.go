package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/mtgezgin/bookhub/backend/internal/db"
	"github.com/mtgezgin/bookhub/backend/internal/literatures"
)

// fakeLiteratures, literatureStore'un sahte uygulaması. gotSlug ve gotPage, handler'ın repository'ye
// ne gönderdiğini yakalar (nil = yakalama).
type fakeLiteratures struct {
	list       []literatures.Literature
	lit        literatures.Literature
	err        error
	authors    []literatures.Author
	authorsErr error
	books      []db.BookView
	booksErr   error
	gotSlug    *string
	gotPage    *[3]int64 // edebiyat kimliği, limit, offset
}

func (f fakeLiteratures) List(context.Context) ([]literatures.Literature, error) {
	return f.list, f.err
}

func (f fakeLiteratures) Get(_ context.Context, slug string) (literatures.Literature, error) {
	if f.gotSlug != nil {
		*f.gotSlug = slug
	}
	return f.lit, f.err
}

func (f fakeLiteratures) capture(id int64, limit, offset int32) {
	if f.gotPage != nil {
		*f.gotPage = [3]int64{id, int64(limit), int64(offset)}
	}
}

func (f fakeLiteratures) Authors(_ context.Context, id int64, limit, offset int32) ([]literatures.Author, error) {
	f.capture(id, limit, offset)
	return f.authors, f.authorsErr
}

func (f fakeLiteratures) Books(_ context.Context, id int64, limit, offset int32) ([]db.BookView, error) {
	f.capture(id, limit, offset)
	return f.books, f.booksErr
}

var testLiterature = literatures.Literature{ID: 3, Name: "Rus edebiyatı", Slug: "rus-edebiyati", Description: "Kısa açıklama.", AuthorCount: 2, BookCount: 5}

var literatureFields = []string{"id", "name", "slug", "description", "author_count", "book_count"}

func TestHandleListLiteratures(t *testing.T) {
	t.Run("liste: düz dizi, yalnız sözleşmedeki alanlar, repository sırasıyla", listLiteraturesOK)
	t.Run("hiç edebiyat yok → boş dizi (null değil)", listLiteraturesEmpty)
	t.Run("repository hatası → 500", listLiteraturesError)
}

func listLiteraturesOK(t *testing.T) {
	other := literatures.Literature{ID: 4, Name: "Türk edebiyatı", Slug: "turk-edebiyati", AuthorCount: 9, BookCount: 12}
	rec := do(t, newRouter(deps{literatures: fakeLiteratures{list: []literatures.Literature{testLiterature, other}}}), http.MethodGet, "/api/literatures", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("durum kodu: istenen 200, gelen %d (gövde: %s)", rec.Code, rec.Body)
	}
	var raw []map[string]json.RawMessage
	if err := json.Unmarshal(rec.Body.Bytes(), &raw); err != nil {
		t.Fatal(err)
	}
	if len(raw) != 2 {
		t.Fatalf("iki edebiyat bekleniyordu: %s", rec.Body)
	}
	checkContract(t, raw[0], literatureFields)
	var got []literatureResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	want := literatureResponse{ID: 3, Name: "Rus edebiyatı", Slug: "rus-edebiyati", Description: "Kısa açıklama.", AuthorCount: 2, BookCount: 5}
	if got[0] != want || got[1].Slug != "turk-edebiyati" {
		t.Errorf("beklenmeyen liste: %+v", got)
	}
}

func listLiteraturesEmpty(t *testing.T) {
	rec := do(t, newRouter(deps{literatures: fakeLiteratures{}}), http.MethodGet, "/api/literatures", "")
	if rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != "[]" {
		t.Errorf("istenen 200 ve [], gelen %d %s", rec.Code, rec.Body)
	}
}

func listLiteraturesError(t *testing.T) {
	rec := do(t, newRouter(deps{literatures: fakeLiteratures{err: errors.New("pgx: gizli ayrıntı")}}), http.MethodGet, "/api/literatures", "")
	if rec.Code != http.StatusInternalServerError || strings.Contains(rec.Body.String(), "gizli") {
		t.Errorf("istenen 500 ve sızıntısız gövde, gelen %d %s", rec.Code, rec.Body)
	}
}

func TestHandleGetLiterature(t *testing.T) {
	t.Run("var → 200 ve yalnız sözleşmedeki alanlar", getLiteratureOK)
	t.Run("yok (ya da boş) → 404 not_found", getLiteratureNotFound)
	t.Run("kalıba uymayan adres → 404, repository'ye gidilmez", getLiteratureBadSlug)
	t.Run("repository hatası → 500, ham hata sızmaz", getLiteratureRepoError)
}

func getLiteratureOK(t *testing.T) {
	var gotSlug string
	rec := do(t, newRouter(deps{literatures: fakeLiteratures{lit: testLiterature, gotSlug: &gotSlug}}), http.MethodGet, "/api/literatures/rus-edebiyati", "")
	if rec.Code != http.StatusOK || gotSlug != "rus-edebiyati" {
		t.Fatalf("istenen 200 ve adres rus-edebiyati, gelen %d %q (gövde: %s)", rec.Code, gotSlug, rec.Body)
	}
	var body map[string]json.RawMessage
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	checkContract(t, body, literatureFields)
	var got literatureResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got != toLiteratureResponse(testLiterature) || got.AuthorCount != 2 || got.BookCount != 5 {
		t.Errorf("beklenmeyen cevap: %+v", got)
	}
}

func getLiteratureNotFound(t *testing.T) {
	for _, path := range []string{"/api/literatures/yok", "/api/literatures/yok/authors", "/api/literatures/yok/books"} {
		rec := do(t, newRouter(deps{literatures: fakeLiteratures{err: literatures.ErrNotFound}, books: fakeBooks{}}), http.MethodGet, path, "")
		if rec.Code != http.StatusNotFound || errorCode(t, rec) != "not_found" {
			t.Errorf("%s: istenen 404 not_found, gelen %d %s", path, rec.Code, rec.Body)
		}
	}
}

func getLiteratureBadSlug(t *testing.T) {
	for _, path := range []string{"/api/literatures/Rus_Edebiyati", "/api/literatures/türk", "/api/literatures/-bas", "/api/literatures/a--b/books"} {
		gotSlug := "çağrılmadı"
		rec := do(t, newRouter(deps{literatures: fakeLiteratures{lit: testLiterature, gotSlug: &gotSlug}, books: fakeBooks{}}), http.MethodGet, path, "")
		if rec.Code != http.StatusNotFound || gotSlug != "çağrılmadı" {
			t.Errorf("%s: istenen 404 ve sorgusuz, gelen %d (repository'ye giden: %q)", path, rec.Code, gotSlug)
		}
	}
}

func getLiteratureRepoError(t *testing.T) {
	rec := do(t, newRouter(deps{literatures: fakeLiteratures{err: errors.New("pgx: gizli ayrıntı")}}), http.MethodGet, "/api/literatures/rus-edebiyati", "")
	if rec.Code != http.StatusInternalServerError || errorCode(t, rec) != "internal" {
		t.Errorf("istenen 500 internal, gelen %d %s", rec.Code, rec.Body)
	}
	if body := rec.Body.String(); strings.Contains(body, "pgx") || strings.Contains(body, "gizli") {
		t.Errorf("ham hata gövdeye sızdı: %s", body)
	}
}

func TestHandleListLiteratureAuthors(t *testing.T) {
	t.Run("sayfa: katalog zarfı; toplam edebiyatın yazar sayısı", literatureAuthorsPage)
	t.Run("sayfa boşsa items boş dizi (null değil)", literatureAuthorsEmptyPage)
	t.Run("geçersiz offset → 400, edebiyat okunmadan", literatureAuthorsBadOffset)
	t.Run("yazar sorgusu hatası → 500", literatureAuthorsQueryError)
}

func literatureAuthorsPage(t *testing.T) {
	var page [3]int64
	list := []literatures.Author{{ID: 1, Name: "Fyodor Dostoyevski", Slug: "fyodor-dostoyevski", BookCount: 3}, {ID: 2, Name: "Lev Tolstoy", Slug: "lev-tolstoy", BookCount: 2}}
	rec := do(t, newRouter(deps{literatures: fakeLiteratures{lit: testLiterature, authors: list, gotPage: &page}}),
		http.MethodGet, "/api/literatures/rus-edebiyati/authors?limit=5&offset=10", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("durum kodu: istenen 200, gelen %d (gövde: %s)", rec.Code, rec.Body)
	}
	if page != [3]int64{3, 5, 10} {
		t.Errorf("repository'ye giden (edebiyat, limit, offset) = %v", page)
	}
	var raw struct {
		Items []map[string]json.RawMessage `json:"items"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &raw); err != nil || len(raw.Items) != 2 {
		t.Fatalf("iki yazar bekleniyordu: %v %s", err, rec.Body)
	}
	checkContract(t, raw.Items[0], []string{"id", "name", "slug", "book_count"})
	var got literatureAuthorPage
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.Total != 2 || got.Limit != 5 || got.Offset != 10 || got.Items[0] != (literatureAuthor{ID: 1, Name: "Fyodor Dostoyevski", Slug: "fyodor-dostoyevski", BookCount: 3}) {
		t.Errorf("beklenmeyen sayfa: %+v", got)
	}
}

func literatureAuthorsEmptyPage(t *testing.T) {
	rec := do(t, newRouter(deps{literatures: fakeLiteratures{lit: testLiterature}}), http.MethodGet, "/api/literatures/rus-edebiyati/authors?offset=40", "")
	var body map[string]json.RawMessage
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if rec.Code != http.StatusOK || string(body["items"]) != "[]" || string(body["total"]) != "2" {
		t.Errorf("istenen 200, items [] ve total 2; gelen %d %s", rec.Code, rec.Body)
	}
}

func literatureAuthorsBadOffset(t *testing.T) {
	gotSlug := "çağrılmadı"
	rec := do(t, newRouter(deps{literatures: fakeLiteratures{lit: testLiterature, gotSlug: &gotSlug}}), http.MethodGet, "/api/literatures/rus-edebiyati/authors?offset=-1", "")
	if rec.Code != http.StatusBadRequest || gotSlug != "çağrılmadı" {
		t.Errorf("istenen 400 ve sorgusuz, gelen %d (repository'ye giden: %q)", rec.Code, gotSlug)
	}
}

func literatureAuthorsQueryError(t *testing.T) {
	rec := do(t, newRouter(deps{literatures: fakeLiteratures{lit: testLiterature, authorsErr: errors.New("x")}}), http.MethodGet, "/api/literatures/rus-edebiyati/authors", "")
	if rec.Code != http.StatusInternalServerError {
		t.Errorf("istenen 500, gelen %d", rec.Code)
	}
}

func TestHandleListLiteratureBooks(t *testing.T) {
	list := []db.BookView{{ID: 11, Title: "Suç ve Ceza", Slug: "suc-ve-ceza", Author: "Fyodor Dostoyevski"}, {ID: 12, Title: "Anna Karenina", Slug: "anna-karenina", Author: "Lev Tolstoy"}}
	bookFake := fakeBooks{genres: map[int64][]db.Genre{11: {{ID: 1, Name: "Roman", Slug: "roman"}}}}

	t.Run("sayfa: katalogla aynı biçim; toplam edebiyatın kitap sayısı", func(t *testing.T) { literatureBooksPage(t, list, bookFake) })
	t.Run("geçersiz limit → 400", func(t *testing.T) { literatureBooksBadLimit(t, bookFake) })
	t.Run("kitap ya da tür sorgusu hatası → 500", func(t *testing.T) { literatureBooksQueryErrors(t, list, bookFake) })
}

func literatureBooksPage(t *testing.T, list []db.BookView, bookFake fakeBooks) {
	var page [3]int64
	rec := do(t, newRouter(deps{literatures: fakeLiteratures{lit: testLiterature, books: list, gotPage: &page}, books: bookFake}),
		http.MethodGet, "/api/literatures/rus-edebiyati/books?limit=5&offset=10", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("durum kodu: istenen 200, gelen %d (gövde: %s)", rec.Code, rec.Body)
	}
	if page != [3]int64{3, 5, 10} {
		t.Errorf("repository'ye giden (edebiyat, limit, offset) = %v", page)
	}
	var got bookPage
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.Total != 5 || got.Limit != 5 || got.Offset != 10 || len(got.Items) != 2 {
		t.Fatalf("beklenmeyen sayfa: %+v", got)
	}
	if got.Items[0].ID != 11 || len(got.Items[0].Genres) != 1 || got.Items[1].Genres == nil {
		t.Errorf("öğeler türleriyle ve sırasıyla gelmeli (türsüz kitapta boş dizi): %+v", got.Items)
	}
}

func literatureBooksBadLimit(t *testing.T, bookFake fakeBooks) {
	rec := do(t, newRouter(deps{literatures: fakeLiteratures{lit: testLiterature}, books: bookFake}), http.MethodGet, "/api/literatures/rus-edebiyati/books?limit=0", "")
	if rec.Code != http.StatusBadRequest {
		t.Errorf("istenen 400, gelen %d", rec.Code)
	}
}

func literatureBooksQueryErrors(t *testing.T, list []db.BookView, bookFake fakeBooks) {
	for name, d := range map[string]deps{
		"kitaplar": {literatures: fakeLiteratures{lit: testLiterature, booksErr: errors.New("x")}, books: bookFake},
		"türler":   {literatures: fakeLiteratures{lit: testLiterature, books: list}, books: fakeBooks{genreErr: errors.New("x")}},
	} {
		rec := do(t, newRouter(d), http.MethodGet, "/api/literatures/rus-edebiyati/books", "")
		if rec.Code != http.StatusInternalServerError {
			t.Errorf("%s: istenen 500, gelen %d", name, rec.Code)
		}
	}
}
