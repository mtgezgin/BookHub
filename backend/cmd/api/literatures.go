package main

import (
	"context"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/mtgezgin/bookhub/backend/internal/db"
	"github.com/mtgezgin/bookhub/backend/internal/literatures"
)

// literatureStore, edebiyat uçlarının ihtiyacı kadar (tüketici tarafı interface);
// *literatures.Repository sağlar.
type literatureStore interface {
	List(ctx context.Context) ([]literatures.Literature, error)
	Get(ctx context.Context, slug string) (literatures.Literature, error)
	Authors(ctx context.Context, literatureID int64, limit, offset int32) ([]literatures.Author, error)
	Books(ctx context.Context, literatureID int64, limit, offset int32) ([]db.BookView, error)
}

// literatureRef, bir yazarın yanında gelen edebiyat: sayfasına bağlanmaya yetecek kadar.
type literatureRef struct {
	Name string `json:"name"`
	Slug string `json:"slug"`
}

// literatureResponse, herkese açık edebiyat. İki sayı da yalnız yayındaki kitaplara bakar; alt
// listelerin toplamları da bunlardır.
type literatureResponse struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Slug        string `json:"slug"`
	Description string `json:"description"`
	AuthorCount int64  `json:"author_count"`
	BookCount   int64  `json:"book_count"`
}

func toLiteratureResponse(l literatures.Literature) literatureResponse {
	return literatureResponse{
		ID: l.ID, Name: l.Name, Slug: l.Slug, Description: l.Description,
		AuthorCount: l.AuthorCount, BookCount: l.BookCount,
	}
}

// literatureAuthor, edebiyatın yazar listesindeki bir satır.
type literatureAuthor struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	Slug      string `json:"slug"`
	BookCount int64  `json:"book_count"`
}

// literatureAuthorPage, katalog sayfasıyla aynı zarf (items, total, limit, offset).
type literatureAuthorPage struct {
	Items  []literatureAuthor `json:"items"`
	Total  int64              `json:"total"`
	Limit  int32              `json:"limit"`
	Offset int32              `json:"offset"`
}

// literatureBySlug, adresteki {slug}'ı doğrular ve edebiyatı okur (authorBySlug ile aynı kural:
// kalıba uymayan adres sorguya gitmeden 404).
func literatureBySlug(w http.ResponseWriter, r *http.Request, store literatureStore) (literatures.Literature, bool) {
	s := chi.URLParam(r, "slug")
	if len(s) > maxSlugLen || !slugPattern.MatchString(s) {
		writeError(w, http.StatusNotFound, "not_found", "edebiyat bulunamadı")
		return literatures.Literature{}, false
	}
	l, err := store.Get(r.Context(), s)
	switch {
	case errors.Is(err, literatures.ErrNotFound):
		writeError(w, http.StatusNotFound, "not_found", "edebiyat bulunamadı")
		return literatures.Literature{}, false
	case err != nil:
		writeInternalError(w, "GetLiterature", err)
		return literatures.Literature{}, false
	}
	return l, true
}

// handleListLiteratures, GET /api/literatures — yayında kitabı olan bütün edebiyatlar, ada göre.
// Sayfasız: edebiyat sayısı küçüktür (tür listesi gibi düz dizi döner).
func handleListLiteratures(store literatureStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		list, err := store.List(r.Context())
		if err != nil {
			writeInternalError(w, "ListLiteratures", err)
			return
		}
		out := make([]literatureResponse, 0, len(list))
		for _, l := range list {
			out = append(out, toLiteratureResponse(l))
		}
		writeJSON(w, http.StatusOK, out)
	}
}

// handleGetLiterature, GET /api/literatures/{slug} — herkese açık; boş edebiyat 404.
func handleGetLiterature(store literatureStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		l, ok := literatureBySlug(w, r, store)
		if !ok {
			return
		}
		writeJSON(w, http.StatusOK, toLiteratureResponse(l))
	}
}

// handleListLiteratureAuthors, GET /api/literatures/{slug}/authors?limit=&offset= — edebiyatın
// yayında kitabı olan yazarları, ada göre; toplam edebiyatın yazar sayısıdır.
func handleListLiteratureAuthors(store literatureStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var v validator
		limit, offset := parsePage(r.URL.Query(), &v)
		if err := v.err(); err != nil {
			writeRequestError(w, err)
			return
		}
		l, ok := literatureBySlug(w, r, store)
		if !ok {
			return
		}
		list, err := store.Authors(r.Context(), l.ID, limit, offset)
		if err != nil {
			writeInternalError(w, "ListLiteratureAuthors", err)
			return
		}
		items := make([]literatureAuthor, 0, len(list))
		for _, a := range list {
			items = append(items, literatureAuthor{ID: a.ID, Name: a.Name, Slug: a.Slug, BookCount: a.BookCount})
		}
		writeJSON(w, http.StatusOK, literatureAuthorPage{Items: items, Total: l.AuthorCount, Limit: limit, Offset: offset})
	}
}

// handleListLiteratureBooks, GET /api/literatures/{slug}/books?limit=&offset= — edebiyatın yayındaki
// kitapları, en yeni önce. Cevap katalog listesiyle aynı biçimde (bookPage).
func handleListLiteratureBooks(store literatureStore, bookStore bookStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var v validator
		limit, offset := parsePage(r.URL.Query(), &v)
		if err := v.err(); err != nil {
			writeRequestError(w, err)
			return
		}
		l, ok := literatureBySlug(w, r, store)
		if !ok {
			return
		}
		list, err := store.Books(r.Context(), l.ID, limit, offset)
		if err != nil {
			writeInternalError(w, "ListLiteratureBooks", err)
			return
		}
		writeBookPage(w, r, bookStore, list, bookPage{Total: l.BookCount, Limit: limit, Offset: offset})
	}
}

// writeBookPage, kitap satırlarını türleriyle birleştirip katalog zarfında yazar (yazarın ve
// edebiyatın kitap listeleri ortak kullanır). page'in Items alanı burada doldurulur.
func writeBookPage(w http.ResponseWriter, r *http.Request, bookStore bookStore, list []db.BookView, page bookPage) {
	ids := make([]int64, 0, len(list))
	for _, b := range list {
		ids = append(ids, b.ID)
	}
	genresByBook, err := bookStore.GenresForBooks(r.Context(), ids)
	if err != nil {
		writeInternalError(w, "GenresForBooks", err)
		return
	}
	page.Items = make([]bookResponse, 0, len(list))
	for _, b := range list {
		page.Items = append(page.Items, toBookResponse(b, genresByBook[b.ID]))
	}
	writeJSON(w, http.StatusOK, page)
}
