package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/mtgezgin/bookhub/backend/internal/authors"
	"github.com/mtgezgin/bookhub/backend/internal/books"
	"github.com/mtgezgin/bookhub/backend/internal/db"
)

// fakeAuthors, authorStore'un sahte uygulaması. gotSlug ve gotPage, handler'ın repository'ye ne
// gönderdiğini yakalar (nil = yakalama).
type fakeAuthors struct {
	author   authors.Author
	err      error
	books    []db.BookView
	booksErr error
	gotSlug  *string
	gotPage  *[3]int64 // yazar kimliği, limit, offset
}

func (f fakeAuthors) Get(_ context.Context, slug string) (authors.Author, error) {
	if f.gotSlug != nil {
		*f.gotSlug = slug
	}
	return f.author, f.err
}

func (f fakeAuthors) Books(_ context.Context, authorID int64, limit, offset int32) ([]db.BookView, error) {
	if f.gotPage != nil {
		*f.gotPage = [3]int64{authorID, int64(limit), int64(offset)}
	}
	return f.books, f.booksErr
}

var testAuthor = authors.Author{ID: 7, Name: "Oğuz Atay", Slug: "oguz-atay", Bio: "Türk romancı.", BookCount: 2}

func TestHandleGetAuthor(t *testing.T) {
	t.Run("var → 200 ve yalnız sözleşmedeki alanlar", getAuthorOK)

	t.Run("edebiyatı olan yazar → literature {name, slug}", getAuthorWithLiterature)

	t.Run("yok (ya da yayında kitabı yok) → 404 not_found", getAuthorNotFound)

	t.Run("kalıba uymayan adres → 404, repository'ye gidilmez", getAuthorBadSlug)

	t.Run("repository hatası → 500, ham hata sızmaz", getAuthorRepoError)
}

func getAuthorOK(t *testing.T) {
	var gotSlug string
	rec := do(t, newRouter(deps{authors: fakeAuthors{author: testAuthor, gotSlug: &gotSlug}}), http.MethodGet, "/api/authors/oguz-atay", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("durum kodu: istenen 200, gelen %d (gövde: %s)", rec.Code, rec.Body)
	}
	if gotSlug != "oguz-atay" {
		t.Errorf("repository'ye giden adres = %q", gotSlug)
	}
	var body map[string]json.RawMessage
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	checkContract(t, body, []string{"id", "name", "slug", "bio", "book_count", "literature"})
	if string(body["literature"]) != "null" {
		t.Errorf("edebiyatsız yazarda literature null olmalı: %s", body["literature"])
	}
	var got authorResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got != (authorResponse{ID: 7, Name: "Oğuz Atay", Slug: "oguz-atay", Bio: "Türk romancı.", BookCount: 2}) {
		t.Errorf("beklenmeyen cevap: %+v", got)
	}
}

func getAuthorWithLiterature(t *testing.T) {
	a := testAuthor
	a.Literature = &authors.LiteratureRef{Name: "Türk edebiyatı", Slug: "turk-edebiyati"}
	rec := do(t, newRouter(deps{authors: fakeAuthors{author: a}}), http.MethodGet, "/api/authors/oguz-atay", "")
	var body struct {
		Literature map[string]json.RawMessage `json:"literature"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	checkContract(t, body.Literature, []string{"name", "slug"})
	if string(body.Literature["name"]) != `"Türk edebiyatı"` || string(body.Literature["slug"]) != `"turk-edebiyati"` {
		t.Errorf("beklenmeyen edebiyat: %s", rec.Body)
	}
}

func getAuthorNotFound(t *testing.T) {
	rec := do(t, newRouter(deps{authors: fakeAuthors{err: authors.ErrNotFound}}), http.MethodGet, "/api/authors/yok", "")
	if rec.Code != http.StatusNotFound || errorCode(t, rec) != "not_found" {
		t.Errorf("istenen 404 not_found, gelen %d %s", rec.Code, rec.Body)
	}
}

func getAuthorBadSlug(t *testing.T) {
	for _, path := range []string{"/api/authors/Oguz_Atay", "/api/authors/oğuz", "/api/authors/-bas", "/api/authors/a--b"} {
		gotSlug := "çağrılmadı"
		rec := do(t, newRouter(deps{authors: fakeAuthors{author: testAuthor, gotSlug: &gotSlug}}), http.MethodGet, path, "")
		if rec.Code != http.StatusNotFound || gotSlug != "çağrılmadı" {
			t.Errorf("%s: istenen 404 ve sorgusuz, gelen %d (repository'ye giden: %q)", path, rec.Code, gotSlug)
		}
	}
}

func getAuthorRepoError(t *testing.T) {
	rec := do(t, newRouter(deps{authors: fakeAuthors{err: errors.New("pgx: gizli ayrıntı")}}), http.MethodGet, "/api/authors/oguz-atay", "")
	if rec.Code != http.StatusInternalServerError || errorCode(t, rec) != "internal" {
		t.Errorf("istenen 500 internal, gelen %d %s", rec.Code, rec.Body)
	}
	if body := rec.Body.String(); strings.Contains(body, "pgx") || strings.Contains(body, "gizli") {
		t.Errorf("ham hata gövdeye sızdı: %s", body)
	}
}

func TestHandleListAuthorBooks(t *testing.T) {
	list := []db.BookView{{ID: 11, Title: "Tutunamayanlar", Slug: "tutunamayanlar", Author: "Oğuz Atay"}, {ID: 12, Title: "Tehlikeli Oyunlar", Slug: "tehlikeli-oyunlar", Author: "Oğuz Atay"}}
	bookFake := fakeBooks{genres: map[int64][]db.Genre{11: {{ID: 1, Name: "Roman", Slug: "roman"}}}}

	t.Run("sayfa: katalogla aynı biçim; toplam yazarın kitap sayısı", func(t *testing.T) { authorBooksPage(t, list, bookFake) })

	t.Run("yazarın kitabı kalmadıysa sayfa boş dizi (null değil)", func(t *testing.T) { authorBooksEmptyPage(t, bookFake) })

	t.Run("geçersiz limit → 400, yazar okunmadan", func(t *testing.T) { authorBooksBadLimit(t, bookFake) })

	t.Run("yazar yok → 404", func(t *testing.T) { authorBooksNoAuthor(t, bookFake) })

	t.Run("kitap ya da tür sorgusu hatası → 500", func(t *testing.T) { authorBooksQueryErrors(t, list, bookFake) })
}

func authorBooksPage(t *testing.T, list []db.BookView, bookFake fakeBooks) {
	var page [3]int64
	rec := do(t, newRouter(deps{authors: fakeAuthors{author: testAuthor, books: list, gotPage: &page}, books: bookFake}),
		http.MethodGet, "/api/authors/oguz-atay/books?limit=5&offset=10", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("durum kodu: istenen 200, gelen %d (gövde: %s)", rec.Code, rec.Body)
	}
	if page != [3]int64{7, 5, 10} {
		t.Errorf("repository'ye giden (yazar, limit, offset) = %v", page)
	}
	var got bookPage
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.Total != 2 || got.Limit != 5 || got.Offset != 10 || len(got.Items) != 2 {
		t.Fatalf("beklenmeyen sayfa: %+v", got)
	}
	if got.Items[0].ID != 11 || len(got.Items[0].Genres) != 1 || got.Items[1].Genres == nil {
		t.Errorf("öğeler türleriyle ve sırasıyla gelmeli (türsüz kitapta boş dizi): %+v", got.Items)
	}
}

func authorBooksEmptyPage(t *testing.T, bookFake fakeBooks) {
	rec := do(t, newRouter(deps{authors: fakeAuthors{author: testAuthor}, books: bookFake}), http.MethodGet, "/api/authors/oguz-atay/books?offset=40", "")
	var body map[string]json.RawMessage
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if string(body["items"]) != "[]" {
		t.Errorf("items = %s, beklenen []", body["items"])
	}
}

func authorBooksBadLimit(t *testing.T, bookFake fakeBooks) {
	gotSlug := "çağrılmadı"
	rec := do(t, newRouter(deps{authors: fakeAuthors{author: testAuthor, gotSlug: &gotSlug}, books: bookFake}), http.MethodGet, "/api/authors/oguz-atay/books?limit=0", "")
	if rec.Code != http.StatusBadRequest || gotSlug != "çağrılmadı" {
		t.Errorf("istenen 400 ve sorgusuz, gelen %d (repository'ye giden: %q)", rec.Code, gotSlug)
	}
}

func authorBooksNoAuthor(t *testing.T, bookFake fakeBooks) {
	rec := do(t, newRouter(deps{authors: fakeAuthors{err: authors.ErrNotFound}, books: bookFake}), http.MethodGet, "/api/authors/yok/books", "")
	if rec.Code != http.StatusNotFound || errorCode(t, rec) != "not_found" {
		t.Errorf("istenen 404 not_found, gelen %d %s", rec.Code, rec.Body)
	}
}

func authorBooksQueryErrors(t *testing.T, list []db.BookView, bookFake fakeBooks) {
	for name, d := range map[string]deps{
		"kitaplar": {authors: fakeAuthors{author: testAuthor, booksErr: errors.New("x")}, books: bookFake},
		"türler":   {authors: fakeAuthors{author: testAuthor, books: list}, books: fakeBooks{genreErr: errors.New("x")}},
	} {
		rec := do(t, newRouter(d), http.MethodGet, "/api/authors/oguz-atay/books", "")
		if rec.Code != http.StatusInternalServerError {
			t.Errorf("%s: istenen 500, gelen %d", name, rec.Code)
		}
	}
}

// TestGetBookAuthors: kitap detayı yazar kayıtlarını kapak sırasıyla taşır; kayıt yoksa boş dizi
// (null değil); yazar sorgusu hata verirse 500.
func TestGetBookAuthors(t *testing.T) {
	book := db.BookView{ID: 1, Title: "Go", Slug: "go", Author: "Alan Donovan, Brian Kernighan", Status: books.StatusApproved}

	t.Run("yazarlar sırayla", func(t *testing.T) {
		fake := fakeBooks{book: book, authors: []books.AuthorRef{{ID: 3, Name: "Alan Donovan", Slug: "alan-donovan"}, {ID: 2, Name: "Brian Kernighan", Slug: "brian-kernighan"}}}
		rec := do(t, newRouter(deps{books: fake}), http.MethodGet, "/api/books/1", "")
		var got bookDetailResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		want := []authorRef{{ID: 3, Name: "Alan Donovan", Slug: "alan-donovan"}, {ID: 2, Name: "Brian Kernighan", Slug: "brian-kernighan"}}
		if len(got.Authors) != 2 || got.Authors[0] != want[0] || got.Authors[1] != want[1] {
			t.Errorf("authors = %+v, beklenen %+v", got.Authors, want)
		}
		if got.Author != book.Author {
			t.Errorf("author metni yerinde kalmalı: %q", got.Author)
		}
	})

	t.Run("yazar kaydı yoksa boş dizi", func(t *testing.T) {
		rec := do(t, newRouter(deps{books: fakeBooks{book: book}}), http.MethodGet, "/api/books/1", "")
		var body map[string]json.RawMessage
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
		if string(body["authors"]) != "[]" {
			t.Errorf("authors = %s, beklenen []", body["authors"])
		}
	})

	t.Run("yazar sorgusu hatası → 500", func(t *testing.T) {
		rec := do(t, newRouter(deps{books: fakeBooks{book: book, authorsErr: errors.New("x")}}), http.MethodGet, "/api/books/1", "")
		if rec.Code != http.StatusInternalServerError {
			t.Errorf("istenen 500, gelen %d", rec.Code)
		}
	})
}
