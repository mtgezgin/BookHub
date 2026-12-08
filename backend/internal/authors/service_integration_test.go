package authors

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mtgezgin/bookhub/backend/internal/books"
	"github.com/mtgezgin/bookhub/backend/internal/database"
	"github.com/mtgezgin/bookhub/backend/internal/db"
	"github.com/mtgezgin/bookhub/backend/internal/testdb"
)

// tagged, bu testin yazarlarını ötekilerden ayıran ek ve temizliği (moderation testlerindeki desen).
func tagged(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	tag := testdb.Unique("yz")
	t.Cleanup(func() { testdb.Exec(t, pool, "DELETE FROM authors WHERE name LIKE '%' || $1", tag) })
	return tag
}

func bookAuthorText(t *testing.T, pool *pgxpool.Pool, bookID int64) string {
	t.Helper()
	var s string
	if err := pool.QueryRow(context.Background(), "SELECT author FROM books WHERE id = $1", bookID).Scan(&s); err != nil {
		t.Fatal(err)
	}
	return s
}

// setAuthors, SetBookAuthors'ı kendi transaction'ında çağırır (üretimde çağıran moderasyon servisi).
func setAuthors(t *testing.T, pool *pgxpool.Pool, bookID int64, ids ...int64) {
	t.Helper()
	err := database.WithTx(context.Background(), pool, func(tx pgx.Tx) error {
		return SetBookAuthors(context.Background(), db.New(tx), bookID, ids)
	})
	if err != nil {
		t.Fatalf("SetBookAuthors: %v", err)
	}
}

// TestServiceCreateRealDB: ad katlanmış hâliyle benzersizdir; adres addan türetilir ve doluysa
// numaralanır; yönetici adresi kendisi verirse çakışma hata olur.
func TestServiceCreateRealDB(t *testing.T) {
	pool := testdb.Pool(t)
	s := NewService(pool, nil)
	ctx := context.Background()
	admin := testdb.CreateUser(t, pool, "Yönetici")
	tag := tagged(t, pool)

	a, err := s.Create(ctx, admin, CreateParams{Name: "  Straße Şair " + tag + "  ", Bio: "Kısa."})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if a.Name != "Straße Şair "+tag || a.Bio != "Kısa." || a.Slug == "" {
		t.Errorf("ad kırpılmalı, adres türetilmeli: %+v", a)
	}

	t.Run("aynı ad, farklı yazım → ErrNameTaken", func(t *testing.T) { createSameNameOtherSpelling(t, s, ctx, admin, tag) })

	t.Run("farklı ad, aynı adres → numaralanır", func(t *testing.T) { createSlugNumbered(t, s, ctx, admin, tag, a) })

	t.Run("verilen adres doluysa → ErrDuplicateSlug, yazar açılmaz", func(t *testing.T) { createGivenSlugTaken(t, pool, s, ctx, admin, tag, a) })

	t.Run("geçersiz ad → ErrInvalidName", func(t *testing.T) { createInvalidName(t, s, ctx, admin, tag) })

	t.Run("denetim kaydı yazılır", func(t *testing.T) { createWritesAudit(t, pool, ctx, admin, a) })
}

func createSameNameOtherSpelling(t *testing.T, s *Service, ctx context.Context, admin int64, tag string) {
	if _, err := s.Create(ctx, admin, CreateParams{Name: "STRAßE şair " + tag}); !errors.Is(err, ErrNameTaken) {
		t.Errorf("istenen ErrNameTaken, gelen %v", err)
	}
}

func createSlugNumbered(t *testing.T, s *Service, ctx context.Context, admin int64, tag string, a db.Author) {
	// "Straße" katlanınca "strase", "Strasse" ise "strasse": iki ayrı yazar; adresleri aynı tabandan.
	b, err := s.Create(ctx, admin, CreateParams{Name: "Strasse Şair " + tag})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if b.Slug != a.Slug+"-2" {
		t.Errorf("ikinci yazarın adresi = %q, beklenen %q", b.Slug, a.Slug+"-2")
	}
}

func createGivenSlugTaken(t *testing.T, pool *pgxpool.Pool, s *Service, ctx context.Context, admin int64, tag string, a db.Author) {
	name := "Başka Biri " + tag
	if _, err := s.Create(ctx, admin, CreateParams{Name: name, Slug: a.Slug}); !errors.Is(err, ErrDuplicateSlug) {
		t.Errorf("istenen ErrDuplicateSlug, gelen %v", err)
	}
	if _, err := db.New(pool).AuthorIDByName(ctx, name); !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("başarısız açmanın yazım satırı kalmamalı: %v", err)
	}
}

func createInvalidName(t *testing.T, s *Service, ctx context.Context, admin int64, tag string) {
	for _, name := range []string{"", "   ", "Soyad, Ad " + tag, "...", "—"} {
		if _, err := s.Create(ctx, admin, CreateParams{Name: name}); !errors.Is(err, ErrInvalidName) {
			t.Errorf("%q: istenen ErrInvalidName, gelen %v", name, err)
		}
	}
}

func createWritesAudit(t *testing.T, pool *pgxpool.Pool, ctx context.Context, admin int64, a db.Author) {
	var n int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM audit_logs WHERE entity_type = 'author' AND entity_id = $1 AND action = 'author.create' AND actor_id = $2", a.ID, admin).Scan(&n); err != nil || n != 1 {
		t.Errorf("author.create kaydı: %d (%v)", n, err)
	}
}

// TestServiceUpdateRealDB: ad değişince yazarın geçtiği bütün kitapların metni yenilenir (ortak
// yazarlı kitapta yalnız onun adı), eski yazım yazarda kalır, kanca çağrılır.
func TestServiceUpdateRealDB(t *testing.T) {
	pool := testdb.Pool(t)
	hooks := 0
	s := NewService(pool, func(context.Context) { hooks++ })
	ctx := context.Background()
	admin := testdb.CreateUser(t, pool, "Yönetici")
	tag := tagged(t, pool)

	old := "Fyodor Dostoyevsky " + tag
	a, err := s.Create(ctx, admin, CreateParams{Name: old})
	if err != nil {
		t.Fatal(err)
	}
	other, err := s.Create(ctx, admin, CreateParams{Name: "Ortak Yazar " + tag})
	if err != nil {
		t.Fatal(err)
	}
	solo := testdb.CreateBook(t, pool, "", books.StatusApproved)
	joint := testdb.CreateBook(t, pool, "", books.StatusPending)
	setAuthors(t, pool, solo, a.ID)
	setAuthors(t, pool, joint, other.ID, a.ID)
	if got := bookAuthorText(t, pool, joint); got != other.Name+", "+old {
		t.Fatalf("bağlama yazar metnini üretmeli: %q", got)
	}

	renamed := "Fyodor Dostoyevski " + tag
	bio := "Rus romancı."
	got, err := s.Update(ctx, admin, a.ID, UpdateParams{Name: &renamed, Bio: &bio})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if got.Name != renamed || got.Bio != bio || got.Slug != a.Slug {
		t.Errorf("ad ve biyografi değişmeli, adres aynı kalmalı: %+v", got)
	}
	if hooks != 1 {
		t.Errorf("ad değişince kanca bir kez çağrılmalı: %d", hooks)
	}
	if text := bookAuthorText(t, pool, solo); text != renamed {
		t.Errorf("tek yazarlı kitabın metni = %q", text)
	}
	if text := bookAuthorText(t, pool, joint); text != other.Name+", "+renamed {
		t.Errorf("ortak yazarlı kitabın metni = %q (yayında olmayan kitap da yenilenir)", text)
	}

	t.Run("eski yazım da yeni yazım da bu yazarla eşleşir", func(t *testing.T) { updateBothSpellingsMatch(t, pool, ctx, a, old, renamed) })

	t.Run("yalnız biyografi: kanca çağrılmaz, kitaplara dokunulmaz", func(t *testing.T) { updateBioOnly(t, s, ctx, admin, a, &hooks) })

	t.Run("yalnız büyük/küçük harf değişimi: kendi yazımıdır, hata değil", func(t *testing.T) { updateCaseOnly(t, pool, s, admin, tag, a, solo) })

	t.Run("başka yazarın adı → ErrNameTaken, hiçbir şey değişmez", func(t *testing.T) { updateNameTaken(t, pool, s, admin, a, other, joint) })

	t.Run("başka yazarın adresi → ErrDuplicateSlug", func(t *testing.T) { updateSlugTaken(t, s, ctx, admin, a, other) })

	t.Run("geçersiz ad ve olmayan yazar", func(t *testing.T) { updateInvalid(t, s, ctx, admin, a, bio) })
}

func updateBothSpellingsMatch(t *testing.T, pool *pgxpool.Pool, ctx context.Context, a db.Author, old, renamed string) {
	m, err := Resolve(ctx, db.New(pool), old+", "+renamed)
	if err != nil {
		t.Fatal(err)
	}
	if !m.Complete() || !slices.Equal(m.IDs, []int64{a.ID, a.ID}) {
		t.Errorf("iki yazım da aynı yazar olmalı: %+v", m)
	}
}

func updateBioOnly(t *testing.T, s *Service, ctx context.Context, admin int64, a db.Author, hooks *int) {
	before := *hooks
	b2 := "Daha uzun biyografi."
	if _, err := s.Update(ctx, admin, a.ID, UpdateParams{Bio: &b2}); err != nil {
		t.Fatal(err)
	}
	if *hooks != before {
		t.Errorf("biyografi değişimi önbelleği düşürmemeli")
	}
}

func updateCaseOnly(t *testing.T, pool *pgxpool.Pool, s *Service, admin int64, tag string, a db.Author, solo int64) {
	ctx := context.Background()
	upper := "FYODOR DOSTOYEVSKI " + tag
	got, err := s.Update(ctx, admin, a.ID, UpdateParams{Name: &upper})
	if err != nil || got.Name != upper {
		t.Fatalf("Update: %+v %v", got, err)
	}
	if text := bookAuthorText(t, pool, solo); text != upper {
		t.Errorf("kitabın metni yeni yazımı izlemeli: %q", text)
	}
}

func updateNameTaken(t *testing.T, pool *pgxpool.Pool, s *Service, admin int64, a, other db.Author, joint int64) {
	ctx := context.Background()
	before := bookAuthorText(t, pool, joint)
	if _, err := s.Update(ctx, admin, a.ID, UpdateParams{Name: &other.Name}); !errors.Is(err, ErrNameTaken) {
		t.Errorf("istenen ErrNameTaken, gelen %v", err)
	}
	if bookAuthorText(t, pool, joint) != before {
		t.Error("başarısız güncelleme kitap metnini değiştirmemeli")
	}
}

func updateSlugTaken(t *testing.T, s *Service, ctx context.Context, admin int64, a, other db.Author) {
	if _, err := s.Update(ctx, admin, a.ID, UpdateParams{Slug: &other.Slug}); !errors.Is(err, ErrDuplicateSlug) {
		t.Errorf("istenen ErrDuplicateSlug, gelen %v", err)
	}
}

func updateInvalid(t *testing.T, s *Service, ctx context.Context, admin int64, a db.Author, bio string) {
	bad := "Soyad, Ad"
	if _, err := s.Update(ctx, admin, a.ID, UpdateParams{Name: &bad}); !errors.Is(err, ErrInvalidName) {
		t.Errorf("istenen ErrInvalidName, gelen %v", err)
	}
	if _, err := s.Update(ctx, admin, -1, UpdateParams{Bio: &bio}); !errors.Is(err, ErrNotFound) {
		t.Errorf("istenen ErrNotFound, gelen %v", err)
	}
}

// TestSearchRealDB: yönetici araması adın içinde geçen metni, yazım çeşitleriyle ve Türkçe harfe
// duyarsız bulur; yayında kitabı olmayan yazar da gelir.
func TestSearchRealDB(t *testing.T) {
	pool := testdb.Pool(t)
	s := NewService(pool, nil)
	ctx := context.Background()
	admin := testdb.CreateUser(t, pool, "Yönetici")
	tag := tagged(t, pool)

	a, err := s.Create(ctx, admin, CreateParams{Name: "Oğuz Işıkçı " + tag})
	if err != nil {
		t.Fatal(err)
	}
	renamed := "Oğuz Aydınlı " + tag
	if _, err := s.Update(ctx, admin, a.ID, UpdateParams{Name: &renamed}); err != nil {
		t.Fatal(err)
	}

	for _, q := range []string{"aydınlı " + tag, "AYDINLI " + tag, "isikci " + tag, "oğuz ışıkçı " + tag} {
		list, err := s.Search(ctx, q, 20)
		if err != nil {
			t.Fatalf("%q: %v", q, err)
		}
		if len(list) != 1 || list[0].ID != a.ID || list[0].Name != renamed {
			t.Errorf("%q: yazar güncel adıyla bir kez gelmeli: %+v", q, list)
		}
	}
	if list, err := s.Search(ctx, "hiç yok "+tag, 20); err != nil || len(list) != 0 {
		t.Errorf("eşleşmeyen sorgu boş dönmeli: %+v (%v)", list, err)
	}
	if list, err := s.Search(ctx, "", 3); err != nil || len(list) == 0 || len(list) > 3 {
		t.Errorf("boş sorgu sınır kadar yazar döndürmeli: %d (%v)", len(list), err)
	}
}

// TestLinkRulesRealDB: LinkKnown kayıt açmaz ve kısmi bağlamaz; adların hepsi kayıtlıysa bağlar.
func TestLinkRulesRealDB(t *testing.T) {
	pool := testdb.Pool(t)
	ctx := context.Background()
	tag := tagged(t, pool)
	book := testdb.CreateBook(t, pool, "", books.StatusPending)
	inTx := func(fn func(q *db.Queries) error) error {
		return database.WithTx(ctx, pool, func(tx pgx.Tx) error { return fn(db.New(tx)) })
	}
	known := "Kayıtlı " + tag
	if err := inTx(func(q *db.Queries) error { _, err := Create(ctx, q, CreateParams{Name: known}); return err }); err != nil {
		t.Fatalf("yazar açılamadı: %v", err)
	}

	unknown := "Hiç Kayıtlı Değil " + tag
	var ok bool
	if err := inTx(func(q *db.Queries) (err error) { ok, err = LinkKnown(ctx, q, book, known+", "+unknown); return }); err != nil || ok {
		t.Fatalf("LinkKnown bir adı bile kayıtlı olmayan metni bağlamamalı (kısmi bağlama yok): %v %v", ok, err)
	}
	if _, err := db.New(pool).AuthorIDByName(ctx, unknown); !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("LinkKnown yazar açmamalı: %v", err)
	}
	if got := bookAuthorText(t, pool, book); got != "Yazar" {
		t.Errorf("bağlanmayan kitabın metni değişmemeli: %q", got)
	}

	if err := inTx(func(q *db.Queries) (err error) { ok, err = LinkKnown(ctx, q, book, "KAYITLI "+tag); return }); err != nil || !ok {
		t.Fatalf("adların hepsi kayıtlıysa bağlanmalı: %v %v", ok, err)
	}
	if got := bookAuthorText(t, pool, book); got != known {
		t.Errorf("yazar metni kayıttaki yazımla üretilmeli: %q", got)
	}
}

// TestRuleErrRealDB: "yayındaki kitabın yazar kaydı var" veritabanı kuralının (0024) ihlali COMMIT'te
// gelir ve RuleErr onu ErrRequired'a çevirir; başka hataya dokunmaz.
func TestRuleErrRealDB(t *testing.T) {
	pool := testdb.Pool(t)
	ctx := context.Background()
	book := testdb.CreateBook(t, pool, "", books.StatusApproved)

	err := database.WithTx(ctx, pool, func(tx pgx.Tx) error { return db.New(tx).ClearBookAuthors(ctx, book) })
	if err == nil {
		t.Fatal("yayındaki kitabın yazarlarını silmek COMMIT'te reddedilmeli")
	}
	if errors.Is(err, ErrRequired) {
		t.Fatal("çevrilmemiş hata ErrRequired olmamalı (test bir şey kanıtlamazdı)")
	}
	if got := RuleErr(err); !errors.Is(got, ErrRequired) {
		t.Errorf("RuleErr: istenen ErrRequired, gelen %v", got)
	}
	var n int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM book_authors WHERE book_id = $1", book).Scan(&n); err != nil || n != 1 {
		t.Errorf("reddedilen silme geri alınmalı: %d bağ (%v)", n, err)
	}

	other := errors.New("başka hata")
	if got := RuleErr(other); got != other {
		t.Errorf("başka hata olduğu gibi dönmeli: %v", got)
	}
	if RuleErr(nil) != nil {
		t.Error("nil nil kalmalı")
	}
}

// TestServiceUpdateLiteratureRealDB: yazarın edebiyatı atanır, başka alan güncellenirken yerinde kalır,
// null ile kaldırılır; olmayan edebiyat ErrUnknownLiterature'dır ve hiçbir şey yazılmaz (Faz 19B).
func TestServiceUpdateLiteratureRealDB(t *testing.T) {
	pool := testdb.Pool(t)
	s := NewService(pool, nil)
	ctx := context.Background()
	admin := testdb.CreateUser(t, pool, "Yönetici")
	tag := tagged(t, pool)

	a, err := s.Create(ctx, admin, CreateParams{Name: "Edebiyatı Atanan " + tag})
	if err != nil {
		t.Fatal(err)
	}
	var litID int64
	if err := pool.QueryRow(ctx, `INSERT INTO literatures (name, slug) VALUES ($1, $2) RETURNING id`, "Edebiyat "+tag, testdb.Unique("edebiyat")).Scan(&litID); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { testdb.Exec(t, pool, "DELETE FROM literatures WHERE id = $1", litID) })

	got, err := s.Update(ctx, admin, a.ID, UpdateParams{SetLiterature: true, LiteratureID: &litID})
	if err != nil || got.LiteratureID == nil || *got.LiteratureID != litID {
		t.Fatalf("atama: %+v, %v", got.LiteratureID, err)
	}
	bio := "Kısa."
	if got, err = s.Update(ctx, admin, a.ID, UpdateParams{Bio: &bio}); err != nil || got.LiteratureID == nil || *got.LiteratureID != litID || got.Bio != bio {
		t.Errorf("başka alan güncellenirken edebiyat kalmalı: %+v, %v", got, err)
	}
	missing := int64(1) << 40
	if _, err := s.Update(ctx, admin, a.ID, UpdateParams{Bio: new(string), SetLiterature: true, LiteratureID: &missing}); !errors.Is(err, ErrUnknownLiterature) {
		t.Errorf("olmayan edebiyat: istenen ErrUnknownLiterature, gelen %v", err)
	}
	var storedBio string
	var storedLit *int64
	if err := pool.QueryRow(ctx, `SELECT bio, literature_id FROM authors WHERE id = $1`, a.ID).Scan(&storedBio, &storedLit); err != nil {
		t.Fatal(err)
	}
	if storedBio != bio || storedLit == nil || *storedLit != litID {
		t.Errorf("başarısız güncelleme hiçbir şeyi değiştirmemeli: bio %q, edebiyat %v", storedBio, storedLit)
	}
	if got, err = s.Update(ctx, admin, a.ID, UpdateParams{SetLiterature: true}); err != nil || got.LiteratureID != nil {
		t.Errorf("null ile edebiyat kaldırılmalı: %+v, %v", got.LiteratureID, err)
	}
}
