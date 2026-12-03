// Package literatures, edebiyat sayfalarının veri erişim katmanı (Faz 19B).
//
// Yalnız OKUMA ve service katmanı yok: edebiyat sayfası düz bir okumadır (GO_CONVENTIONS §4).
// Bir yazarı edebiyata bağlamak yazarın düzenlemesidir ve internal/authors'ta yaşar.
package literatures

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/mtgezgin/bookhub/backend/internal/db"
)

// ErrNotFound: böyle bir edebiyat yok YA DA yayında kitabı olan yazarı yok. İkisi dışarıdan ayırt
// edilmez (yazar sayfasındaki kuralın aynısı).
var ErrNotFound = errors.New("edebiyat bulunamadı")

// Literature, herkese açık edebiyat sayfasının verisi. İki sayı da yalnız yayındaki kitaplara
// bakar: AuthorCount yayında kitabı olan yazarlar, BookCount o yazarların yayındaki kitapları
// (ortak yazarlı kitap bir kez).
type Literature struct {
	ID          int64
	Name        string
	Slug        string
	Description string
	AuthorCount int64
	BookCount   int64
}

// Author, edebiyatın yazar listesindeki bir satır.
type Author = db.ListAuthorsByLiteratureRow

type Repository struct {
	q *db.Queries
	// cache: edebiyat listesinin süreç içi önbelleği; nil ise kapalı (UseCache).
	cache *listCache
}

// listCache, edebiyat listesini (sayımlarıyla) ttl boyunca tutar. Sayım pahalıdır (500 bin kitapta
// 235–270 ms) ve yavaş değişir; liste sayfası, tek edebiyatın sayfası ve iki alt listenin toplamı
// aynı okumadan beslenir. Bedeli: yeni onaylanan kitap edebiyatın kitap listesinde HEMEN görünür,
// sayılar ve yeni açılan edebiyat en çok ttl kadar gecikir (katalog toplamındaki kararın aynısı;
// books/catalog.go). Redis değil: tek küçük değer; iki API örneği kısa süre farklı sayı gösterebilir.
type listCache struct {
	ttl time.Duration
	now func() time.Time

	mu   sync.Mutex
	list []Literature
	at   time.Time
	ok   bool
}

func NewRepository(dbtx db.DBTX) *Repository {
	return &Repository{q: db.New(dbtx)}
}

// UseCache, edebiyat listesini ttl boyunca süreç içinde tutar (main.go açar; testlerde kapalıdır).
func (r *Repository) UseCache(ttl time.Duration) {
	r.cache = &listCache{ttl: ttl, now: time.Now}
}

// List, yayında kitabı olan bütün edebiyatlar, ada göre. Dönen dilim çağıranındır (kopya).
func (r *Repository) List(ctx context.Context) ([]Literature, error) {
	list, err := r.all(ctx)
	if err != nil {
		return nil, err
	}
	return append([]Literature(nil), list...), nil
}

// Get, edebiyatı sayfa adresiyle (slug) döner; yoksa ya da boşsa ErrNotFound.
func (r *Repository) Get(ctx context.Context, slug string) (Literature, error) {
	list, err := r.all(ctx)
	if err != nil {
		return Literature{}, err
	}
	for _, l := range list {
		if l.Slug == slug {
			return l, nil
		}
	}
	return Literature{}, ErrNotFound
}

// all, listeyi önbellekten ya da veritabanından okur. Dönen dilim paylaşılır: değiştirilmez.
//
// Kilit sorgu sırasında TUTULMAZ (catalogCache.count ile aynı karar): süre dolduğu anda gelen birkaç
// istek sayımı birlikte çalıştırabilir; bu en çok ttl'de bir olur.
func (r *Repository) all(ctx context.Context) ([]Literature, error) {
	c := r.cache
	if c != nil {
		c.mu.Lock()
		list, fresh := c.list, c.ok && c.now().Sub(c.at) < c.ttl
		c.mu.Unlock()
		if fresh {
			return list, nil
		}
	}

	rows, err := r.q.ListLiteratures(ctx)
	if err != nil {
		return nil, fmt.Errorf("edebiyat listesi sorgusu: %w", err)
	}
	list := make([]Literature, 0, len(rows))
	for _, row := range rows {
		list = append(list, Literature{
			ID: row.ID, Name: row.Name, Slug: row.Slug, Description: row.Description,
			AuthorCount: row.AuthorCount, BookCount: row.BookCount,
		})
	}
	if c != nil {
		c.mu.Lock()
		c.list, c.at, c.ok = list, c.now(), true
		c.mu.Unlock()
	}
	return list, nil
}

// Authors, edebiyatın yayında kitabı olan yazarlarının bir sayfası (ada göre). Toplam ayrıca
// sayılmaz: Literature.AuthorCount aynı sayıdır.
func (r *Repository) Authors(ctx context.Context, literatureID int64, limit, offset int32) ([]Author, error) {
	rows, err := r.q.ListAuthorsByLiterature(ctx, db.ListAuthorsByLiteratureParams{LiteratureID: literatureID, Limit: limit, Offset: offset})
	if err != nil {
		return nil, fmt.Errorf("edebiyatın yazarları sorgusu (edebiyat=%d): %w", literatureID, err)
	}
	return rows, nil
}

// Books, edebiyatın yayındaki kitaplarının bir sayfası (en yeni önce). Toplam: Literature.BookCount.
func (r *Repository) Books(ctx context.Context, literatureID int64, limit, offset int32) ([]db.BookView, error) {
	rows, err := r.q.ListBooksByLiterature(ctx, db.ListBooksByLiteratureParams{LiteratureID: literatureID, Limit: limit, Offset: offset})
	if err != nil {
		return nil, fmt.Errorf("edebiyatın kitapları sorgusu (edebiyat=%d): %w", literatureID, err)
	}
	out := make([]db.BookView, 0, len(rows))
	for _, row := range rows {
		out = append(out, row.BookView)
	}
	return out, nil
}
