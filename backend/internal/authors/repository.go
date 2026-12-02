// Package authors, yazar kayıtlarının veri erişim katmanı (Faz 19A).
//
// Burada yalnız OKUMA var ve service katmanı yok: yazar sayfası düz bir okumadır
// (GO_CONVENTIONS §4). Kitap ↔ yazar ilişkisinin YAZIMI kuralı olan bir iştir (books.author metni
// aynı işlemde yeniden üretilir, spec K2) ve kitap tarafında, tek bir yazma yolunda yaşar.
package authors

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/mtgezgin/bookhub/backend/internal/db"
)

// ErrNotFound: böyle bir yazar yok YA DA yayında kitabı yok. İkisi dışarıdan ayırt edilmez; yoksa
// bekleyen bir önerinin yazarı, adresi tahmin eden herkese "var" diye görünürdü.
var ErrNotFound = errors.New("yazar bulunamadı")

// Author, herkese açık yazar sayfasının verisi. BookCount yalnız yayındaki kitapları sayar.
type Author struct {
	ID        int64
	Name      string
	Slug      string
	Bio       string
	BookCount int64
	// Literature: yazarın edebiyatı (Faz 19B); nil = edebiyatsız.
	Literature *LiteratureRef
}

// LiteratureRef, yazarın edebiyatına bağlanmaya yetecek kadar.
type LiteratureRef struct {
	Name string
	Slug string
}

type Repository struct {
	q *db.Queries
}

func NewRepository(dbtx db.DBTX) *Repository {
	return &Repository{q: db.New(dbtx)}
}

// Get, yazarı sayfa adresiyle (slug) döner. Yayında kitabı olmayan yazar ErrNotFound'dur.
func (r *Repository) Get(ctx context.Context, slug string) (Author, error) {
	row, err := r.q.GetPublicAuthor(ctx, slug)
	if errors.Is(err, pgx.ErrNoRows) {
		return Author{}, ErrNotFound
	}
	if err != nil {
		return Author{}, fmt.Errorf("yazar sorgusu: %w", err)
	}
	a := Author{ID: row.ID, Name: row.Name, Slug: row.Slug, Bio: row.Bio, BookCount: row.BookCount}
	if row.LiteratureName != nil && row.LiteratureSlug != nil {
		a.Literature = &LiteratureRef{Name: *row.LiteratureName, Slug: *row.LiteratureSlug}
	}
	return a, nil
}

// Books, yazarın yayındaki kitaplarının bir sayfası (en yeni önce). Toplam ayrıca sayılmaz:
// Author.BookCount aynı sayıdır.
func (r *Repository) Books(ctx context.Context, authorID int64, limit, offset int32) ([]db.BookView, error) {
	rows, err := r.q.ListBooksByAuthor(ctx, db.ListBooksByAuthorParams{AuthorID: authorID, Limit: limit, Offset: offset})
	if err != nil {
		return nil, fmt.Errorf("yazarın kitapları sorgusu (yazar=%d): %w", authorID, err)
	}
	out := make([]db.BookView, 0, len(rows))
	for _, row := range rows {
		out = append(out, row.BookView)
	}
	return out, nil
}
