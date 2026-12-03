package literatures

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/mtgezgin/bookhub/backend/internal/audit"
	"github.com/mtgezgin/bookhub/backend/internal/database"
	"github.com/mtgezgin/bookhub/backend/internal/db"
	"github.com/mtgezgin/bookhub/backend/internal/slug"
)

var (
	// ErrNameTaken: bu ad (ya da yalnız büyük/küçük harfi ve aksanı farklı bir hâli) başka bir edebiyatın.
	ErrNameTaken = errors.New("bu adla bir edebiyat zaten var")
	// ErrDuplicateSlug: sayfa adresi başka bir edebiyatın.
	ErrDuplicateSlug = errors.New("bu edebiyat adresi zaten kullanılıyor")
	// ErrInvalidName: ad boş.
	ErrInvalidName = errors.New("edebiyat adı boş olamaz")
)

// Kısıt adları 0022_literatures.sql'deki tanımlardan.
const (
	constraintSlug = "literatures_slug_key"
	constraintName = "literatures_name_fold_key"
)

// fallbackSlug: addan adres türetilemezse (Latin olmayan ad).
const fallbackSlug = "edebiyat"

// Service, edebiyat kayıtlarının YÖNETİCİ yazımları: ad benzersizdir (katlanmış hâliyle) ve her
// değişiklik denetim kaydıyla aynı işlemde yazılır. Bir yazarı edebiyata bağlamak yazarın
// düzenlemesidir (authors.Service.Update).
//
// Okuma önbelleği (Repository.UseCache) burada düşürülmez: yeni ya da adı değişen edebiyat herkese
// açık listede en çok ttl kadar gecikir (sayılardaki gecikmeyle aynı karar).
type Service struct {
	conn db.DBTX
	q    *db.Queries
}

func NewService(conn db.DBTX) *Service {
	return &Service{conn: conn, q: db.New(conn)}
}

// CreateParams: Slug boşsa addan türetilir.
type CreateParams struct {
	Name        string
	Slug        string
	Description string
}

// Create, yeni edebiyat. Türetilen adres doluysa numaralanmaz, ErrDuplicateSlug döner: edebiyat azdır
// ve adres çakışması neredeyse her zaman aynı edebiyatın ikinci kez açılmasıdır.
func (s *Service) Create(ctx context.Context, actorID int64, p CreateParams) (db.Literature, error) {
	p.Name = strings.TrimSpace(p.Name)
	if p.Name == "" {
		return db.Literature{}, ErrInvalidName
	}
	if p.Slug == "" {
		if p.Slug = slug.Truncate(slug.Make(p.Name), 120); p.Slug == "" {
			p.Slug = fallbackSlug
		}
	}
	var l db.Literature
	err := database.WithTx(ctx, s.conn, func(tx pgx.Tx) error {
		q := db.New(tx)
		var err error
		l, err = q.CreateLiterature(ctx, db.CreateLiteratureParams{Name: p.Name, Slug: p.Slug, Description: p.Description})
		if err != nil {
			return translateWriteErr(err, "edebiyat açılamadı")
		}
		return audit.Write(ctx, q, actorID, "literature.create", audit.EntityLiterature, l.ID, map[string]any{"slug": l.Slug})
	})
	return l, err
}

// UpdateParams: nil alan = dokunma.
type UpdateParams struct {
	Name        *string
	Slug        *string
	Description *string
}

// Update, edebiyatı kısmen günceller; yoksa ErrNotFound.
func (s *Service) Update(ctx context.Context, actorID, id int64, p UpdateParams) (db.Literature, error) {
	if p.Name != nil {
		name := strings.TrimSpace(*p.Name)
		if name == "" {
			return db.Literature{}, ErrInvalidName
		}
		p.Name = &name
	}
	var l db.Literature
	err := database.WithTx(ctx, s.conn, func(tx pgx.Tx) error {
		q := db.New(tx)
		var err error
		l, err = q.UpdateLiterature(ctx, db.UpdateLiteratureParams{ID: id, Name: p.Name, Slug: p.Slug, Description: p.Description})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return translateWriteErr(err, "edebiyat güncellenemedi")
		}
		return audit.Write(ctx, q, actorID, "literature.update", audit.EntityLiterature, id, map[string]any{"fields": changed(p)})
	})
	return l, err
}

// All, yöneticinin edebiyat listesi: yazarı ya da yayında kitabı olmayanlar da (yönetici yazarı
// onlara bağlar). Önbelleksiz; ada göre.
func (s *Service) All(ctx context.Context) ([]db.Literature, error) {
	list, err := s.q.ListAllLiteratures(ctx)
	if err != nil {
		return nil, fmt.Errorf("edebiyat listesi sorgusu: %w", err)
	}
	return list, nil
}

func translateWriteErr(err error, what string) error {
	switch c, _ := database.UniqueViolation(err); c {
	case constraintSlug:
		return ErrDuplicateSlug
	case constraintName:
		return ErrNameTaken
	}
	return fmt.Errorf("%s: %w", what, err)
}

// changed, PATCH'te gönderilen alanların adları (değerleri değil).
func changed(p UpdateParams) []string {
	var f []string
	if p.Name != nil {
		f = append(f, "name")
	}
	if p.Slug != nil {
		f = append(f, "slug")
	}
	if p.Description != nil {
		f = append(f, "description")
	}
	return f
}
