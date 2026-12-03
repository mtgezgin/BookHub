package literatures

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mtgezgin/bookhub/backend/internal/testdb"
)

// tagged, bu testin edebiyatlarını ötekilerden ayıran ek ve temizliği.
func tagged(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	tag := testdb.Unique("ed")
	t.Cleanup(func() { testdb.Exec(t, pool, "DELETE FROM literatures WHERE name LIKE '%' || $1", tag) })
	return tag
}

func auditCount(t *testing.T, pool *pgxpool.Pool, action string, id int64) int {
	t.Helper()
	var n int
	if err := pool.QueryRow(context.Background(),
		`SELECT count(*) FROM audit_logs WHERE entity_type = 'literature' AND action = $1 AND entity_id = $2`, action, id).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// TestServiceRealDB: edebiyat adı katlanmış hâliyle benzersizdir; adres addan türetilir, çakışırsa
// hata olur (numaralanmaz); her yazım denetim kaydıyla birlikte yazılır, başarısız yazım kayıt bırakmaz.
func TestServiceRealDB(t *testing.T) {
	pool := testdb.Pool(t)
	s := NewService(pool)
	ctx := context.Background()
	admin := testdb.CreateUser(t, pool, "Yönetici")
	tag := tagged(t, pool)

	l, err := s.Create(ctx, admin, CreateParams{Name: "  Çağdaş Şiir " + tag + "  ", Description: "Kısa."})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	t.Run("açma: ad kırpılır, adres türetilir, denetim kaydı yazılır", func(t *testing.T) {
		if l.Name != "Çağdaş Şiir "+tag || l.Description != "Kısa." || !strings.HasPrefix(l.Slug, "cagdas-siir-") {
			t.Errorf("beklenmeyen edebiyat: %+v", l)
		}
		if auditCount(t, pool, "literature.create", l.ID) != 1 {
			t.Error("açma denetim kaydı bekleniyordu")
		}
	})

	t.Run("aynı ad farklı harfle → ErrNameTaken; aynı adres → ErrDuplicateSlug; boş ad → ErrInvalidName", func(t *testing.T) { serviceCreateConflicts(t, s, admin, l.Slug, tag) })

	t.Run("güncelleme: yalnız verilen alan değişir; çakışma ve olmayan kayıt", func(t *testing.T) { serviceUpdate(t, pool, s, admin, l.ID, l.Slug, tag) })

	t.Run("yönetici listesi boş edebiyatı da içerir", func(t *testing.T) { serviceAllIncludesEmpty(t, pool, s, l.ID, l.Slug) })
}

func serviceCreateConflicts(t *testing.T, s *Service, admin int64, slug, tag string) {
	ctx := context.Background()
	if _, err := s.Create(ctx, admin, CreateParams{Name: "ÇAĞDAŞ ŞİİR " + tag, Slug: testdb.Unique("baska")}); !errors.Is(err, ErrNameTaken) {
		t.Errorf("istenen ErrNameTaken, gelen %v", err)
	}
	if _, err := s.Create(ctx, admin, CreateParams{Name: "Başka " + tag, Slug: slug}); !errors.Is(err, ErrDuplicateSlug) {
		t.Errorf("istenen ErrDuplicateSlug, gelen %v", err)
	}
	if _, err := s.Create(ctx, admin, CreateParams{Name: "   "}); !errors.Is(err, ErrInvalidName) {
		t.Errorf("istenen ErrInvalidName, gelen %v", err)
	}
}

func serviceAllIncludesEmpty(t *testing.T, pool *pgxpool.Pool, s *Service, id int64, slug string) {
	ctx := context.Background()
	list, err := s.All(ctx)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, x := range list {
		found = found || x.ID == id
	}
	if !found {
		t.Error("yazarı olmayan edebiyat yönetici listesinde olmalı")
	}
	if _, err := NewRepository(pool).Get(ctx, slug); !errors.Is(err, ErrNotFound) {
		t.Errorf("aynı edebiyat herkese açık okumada yok olmalı: %v", err)
	}
}

func serviceUpdate(t *testing.T, pool *pgxpool.Pool, s *Service, admin, id int64, slug, tag string) {
	ctx := context.Background()
	desc := "Yeni açıklama."
	got, err := s.Update(ctx, admin, id, UpdateParams{Description: &desc})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if got.Description != desc || got.Name != "Çağdaş Şiir "+tag || got.Slug != slug {
		t.Errorf("yalnız açıklama değişmeliydi: %+v", got)
	}
	if auditCount(t, pool, "literature.update", id) != 1 {
		t.Error("güncelleme denetim kaydı bekleniyordu")
	}

	other, err := s.Create(ctx, admin, CreateParams{Name: "Öteki " + tag})
	if err != nil {
		t.Fatal(err)
	}
	taken := "çağdaş şiir " + tag
	if _, err := s.Update(ctx, admin, other.ID, UpdateParams{Name: &taken}); !errors.Is(err, ErrNameTaken) {
		t.Errorf("istenen ErrNameTaken, gelen %v", err)
	}
	if _, err := s.Update(ctx, admin, other.ID, UpdateParams{Slug: &slug}); !errors.Is(err, ErrDuplicateSlug) {
		t.Errorf("istenen ErrDuplicateSlug, gelen %v", err)
	}
	if auditCount(t, pool, "literature.update", other.ID) != 0 {
		t.Error("başarısız güncelleme denetim kaydı bırakmamalı")
	}
	blank := "  "
	if _, err := s.Update(ctx, admin, id, UpdateParams{Name: &blank}); !errors.Is(err, ErrInvalidName) {
		t.Errorf("istenen ErrInvalidName, gelen %v", err)
	}
	if _, err := s.Update(ctx, admin, 1<<40, UpdateParams{Description: &desc}); !errors.Is(err, ErrNotFound) {
		t.Errorf("istenen ErrNotFound, gelen %v", err)
	}
}
