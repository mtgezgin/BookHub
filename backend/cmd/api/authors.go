package main

import (
	"context"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/mtgezgin/bookhub/backend/internal/authors"
	"github.com/mtgezgin/bookhub/backend/internal/books"
	"github.com/mtgezgin/bookhub/backend/internal/db"
)

// authorStore, yazar uçlarının ihtiyacı kadar (tüketici tarafı interface); *authors.Repository sağlar.
type authorStore interface {
	Get(ctx context.Context, slug string) (authors.Author, error)
	Books(ctx context.Context, authorID int64, limit, offset int32) ([]db.BookView, error)
}

// authorRef, bir kitabın yanında gelen yazar: sayfasına bağlanmaya yetecek kadar.
type authorRef struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	Slug string `json:"slug"`
}

func toAuthorRefs(list []books.AuthorRef) []authorRef {
	out := make([]authorRef, 0, len(list))
	for _, a := range list {
		out = append(out, authorRef{ID: a.ID, Name: a.Name, Slug: a.Slug})
	}
	return out
}

// authorResponse, herkese açık yazar sayfası. book_count yalnız yayındaki kitapları sayar; kitap
// listesinin toplamı da odur.
type authorResponse struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	Slug      string `json:"slug"`
	Bio       string `json:"bio"`
	BookCount int64  `json:"book_count"`
}

// authorBySlug, adresteki {slug}'ı doğrular ve yazarı okur. Kalıba uymayan slug sorguya gitmeden
// 404'tür (400 değil): adres bir kaynağı gösterir, o kaynak yoktur.
func authorBySlug(w http.ResponseWriter, r *http.Request, store authorStore) (authors.Author, bool) {
	s := chi.URLParam(r, "slug")
	if len(s) > maxSlugLen || !slugPattern.MatchString(s) {
		writeError(w, http.StatusNotFound, "not_found", "yazar bulunamadı")
		return authors.Author{}, false
	}
	a, err := store.Get(r.Context(), s)
	switch {
	case errors.Is(err, authors.ErrNotFound):
		writeError(w, http.StatusNotFound, "not_found", "yazar bulunamadı")
		return authors.Author{}, false
	case err != nil:
		writeInternalError(w, "GetAuthor", err)
		return authors.Author{}, false
	}
	return a, true
}

// handleGetAuthor, GET /api/authors/{slug} — herkese açık. Yayında kitabı olmayan yazar 404.
func handleGetAuthor(store authorStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		a, ok := authorBySlug(w, r, store)
		if !ok {
			return
		}
		writeJSON(w, http.StatusOK, authorResponse{ID: a.ID, Name: a.Name, Slug: a.Slug, Bio: a.Bio, BookCount: a.BookCount})
	}
}

// handleListAuthorBooks, GET /api/authors/{slug}/books?limit=&offset= — yazarın yayındaki kitapları,
// en yeni önce. Cevap katalog listesiyle aynı biçimde (bookPage); toplam, yazarın kitap sayısıdır.
func handleListAuthorBooks(store authorStore, bookStore bookStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var v validator
		limit, offset := parsePage(r.URL.Query(), &v)
		if err := v.err(); err != nil {
			writeRequestError(w, err)
			return
		}
		a, ok := authorBySlug(w, r, store)
		if !ok {
			return
		}
		list, err := store.Books(r.Context(), a.ID, limit, offset)
		if err != nil {
			writeInternalError(w, "ListAuthorBooks", err)
			return
		}
		ids := make([]int64, 0, len(list))
		for _, b := range list {
			ids = append(ids, b.ID)
		}
		genresByBook, err := bookStore.GenresForBooks(r.Context(), ids)
		if err != nil {
			writeInternalError(w, "GenresForBooks", err)
			return
		}
		items := make([]bookResponse, 0, len(list))
		for _, b := range list {
			items = append(items, toBookResponse(b, genresByBook[b.ID]))
		}
		writeJSON(w, http.StatusOK, bookPage{Items: items, Total: a.BookCount, Limit: limit, Offset: offset})
	}
}
