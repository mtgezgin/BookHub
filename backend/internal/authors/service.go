package authors

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/mtgezgin/bookhub/backend/internal/audit"
	"github.com/mtgezgin/bookhub/backend/internal/database"
	"github.com/mtgezgin/bookhub/backend/internal/db"
)

// Service, yazar kayıtlarının YÖNETİCİ yazımları. Neden servis (okuma tarafında yoktu): her yazımın
// kuralı var. Ad benzersizdir (katlanmış hâliyle), ad değişince o yazarın kitaplarının metni aynı
// işlemde yenilenir ve her değişiklik denetim kaydıyla birlikte yazılır.
type Service struct {
	conn db.DBTX
	q    *db.Queries
	// onPublicChange: herkese açık görünümü etkileyen bir yazım commit edildikten sonra çağrılır
	// (yazar adı kitap kartlarında ve en iyi puanlılar önbelleğinde görünür). moderation.Service'teki
	// kancanın aynısı.
	onPublicChange func(ctx context.Context)
}

// NewService. onPublicChange nil olabilir.
func NewService(conn db.DBTX, onPublicChange func(ctx context.Context)) *Service {
	return &Service{conn: conn, q: db.New(conn), onPublicChange: onPublicChange}
}

// Create, yöneticinin açtığı yazar (kuralları: Create fonksiyonu).
func (s *Service) Create(ctx context.Context, actorID int64, p CreateParams) (db.Author, error) {
	var a db.Author
	err := database.WithTx(ctx, s.conn, func(tx pgx.Tx) error {
		q := db.New(tx)
		var err error
		if a, err = Create(ctx, q, p); err != nil {
			return err
		}
		return audit.Write(ctx, q, actorID, "author.create", audit.EntityAuthor, a.ID, map[string]any{"slug": a.Slug})
	})
	return a, err
}

// UpdateParams: nil alan = dokunma. Edebiyat NULL'a da çekilebildiği için ayrı bayrağı var:
// SetLiterature true ise LiteratureID yazılır (nil = edebiyatsız).
type UpdateParams struct {
	Name          *string
	Slug          *string
	Bio           *string
	SetLiterature bool
	LiteratureID  *int64
}

// Update, yazarı kısmen günceller.
//
// Ad değişirse: yeni yazım yazarın yazımlarına eklenir, ESKİSİ SİLİNMEZ (eski adla gelen öneri yine
// bu yazarla eşleşsin; "Dostoyevsky" → "Dostoyevski" düzeltmesinden sonra iki yazım da onundur).
// Yeni ad başka bir yazarınsa ErrNameTaken. Sonra yazarın geçtiği bütün kitapların author metni
// yeniden üretilir; arama belgesi tetikleyiciyle kendiliğinden güncellenir.
func (s *Service) Update(ctx context.Context, actorID, authorID int64, p UpdateParams) (db.Author, error) {
	var (
		a       db.Author
		renamed bool
	)
	err := database.WithTx(ctx, s.conn, func(tx pgx.Tx) error {
		q := db.New(tx)
		cur, err := q.LockAuthor(ctx, authorID)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("yazar kilitlenemedi (id=%d): %w", authorID, err)
		}
		if renamed, err = applyRename(ctx, q, cur, &p); err != nil {
			return err
		}
		a, err = q.UpdateAuthor(ctx, db.UpdateAuthorParams{
			ID: authorID, Name: p.Name, Slug: p.Slug, Bio: p.Bio,
			SetLiterature: p.SetLiterature, LiteratureID: p.LiteratureID,
		})
		if _, fk := database.ForeignKeyViolation(err); fk {
			return ErrUnknownLiterature // authors'ın tek yabancı anahtarı literature_id
		}
		if err != nil {
			return translateWriteErr(err, "yazar güncellenemedi")
		}
		if renamed {
			if err := q.SyncAuthorTextForAuthor(ctx, authorID); err != nil {
				return fmt.Errorf("kitapların yazar metni yenilenemedi (yazar=%d): %w", authorID, err)
			}
		}
		return audit.Write(ctx, q, actorID, "author.update", audit.EntityAuthor, authorID, map[string]any{"fields": changed(p)})
	})
	if err == nil && s.onPublicChange != nil && (renamed || p.Slug != nil) {
		s.onPublicChange(context.WithoutCancel(ctx))
	}
	return a, err
}

// applyRename, PATCH'teki adı kırpar ve doğrular (p.Name'i kırpılmış hâliyle değiştirir); ad gerçekten
// değişiyorsa yeni yazımı yazara ekler ve true döner. Ad gönderilmediyse bir şey yapmaz.
func applyRename(ctx context.Context, q *db.Queries, cur db.Author, p *UpdateParams) (bool, error) {
	if p.Name == nil {
		return false, nil
	}
	name := strings.TrimSpace(*p.Name)
	if !ValidName(name) {
		return false, ErrInvalidName
	}
	p.Name = &name
	if name == cur.Name {
		return false, nil
	}
	return true, addName(ctx, q, cur.ID, name)
}

// addName, yazara bir yazım ekler. Yazım zaten bu yazarınsa (yalnız büyük/küçük harf ya da aksan
// farkı) bir şey yapmaz; başkasınınsa ErrNameTaken.
func addName(ctx context.Context, q *db.Queries, authorID int64, name string) error {
	owner, err := q.AuthorIDByName(ctx, name)
	switch {
	case err == nil && owner == authorID:
		return nil
	case err == nil:
		return ErrNameTaken
	case !errors.Is(err, pgx.ErrNoRows):
		return fmt.Errorf("yazar adı sorgulanamadı: %w", err)
	}
	if err := q.AddAuthorName(ctx, db.AddAuthorNameParams{Name: name, AuthorID: authorID}); err != nil {
		return translateWriteErr(err, "yazarın adı yazılamadı")
	}
	return nil
}

// changed, PATCH'te gönderilen alanların adları (değerleri değil; moderation.changedFields gibi).
func changed(p UpdateParams) []string {
	var f []string
	if p.Name != nil {
		f = append(f, "name")
	}
	if p.Slug != nil {
		f = append(f, "slug")
	}
	if p.Bio != nil {
		f = append(f, "bio")
	}
	if p.SetLiterature {
		f = append(f, "literature_id")
	}
	return f
}

// Ref, bir yazarın kısa hâli (arama sonucu).
type Ref = db.SearchAuthorsRow

// Search, yöneticinin yazar araması: adın (ya da bir yazımının) içinde geçen metin; boş sorgu ilk
// `limit` yazarı ada göre döner. Yayında kitabı olmayan yazarlar da gelir (yönetici onları da bağlar).
func (s *Service) Search(ctx context.Context, query string, limit int32) ([]Ref, error) {
	list, err := s.q.SearchAuthors(ctx, db.SearchAuthorsParams{Query: query, Limit: limit})
	if err != nil {
		return nil, fmt.Errorf("yazar arama sorgusu: %w", err)
	}
	return list, nil
}
