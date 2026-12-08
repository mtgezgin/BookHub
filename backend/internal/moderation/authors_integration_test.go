package moderation

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mtgezgin/bookhub/backend/internal/authors"
	"github.com/mtgezgin/bookhub/backend/internal/books"
	"github.com/mtgezgin/bookhub/backend/internal/db"
	"github.com/mtgezgin/bookhub/backend/internal/testdb"
)

// authorTag, bu testin açtığı yazarları öteki testlerinkinden ayıran benzersiz ek. Test veritabanı
// paylaşılır: sabit bir ad ("Yazar") bir testte açılınca sonraki testte "kayıtlı" çıkardı.
// Temizlik testin BAŞINDA kaydedilir: t.Cleanup ters sırada çalışır, kitaplar (sonra kaydedilen)
// önce silinir, yazarlar bağsız kalınca silinebilir (ON DELETE RESTRICT).
func authorTag(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	tag := testdb.Unique("yz")
	t.Cleanup(func() { testdb.Exec(t, pool, "DELETE FROM authors WHERE name LIKE '%' || $1", tag) })
	return tag
}

// knownAuthor, kayıtlı bir yazar açar ve adını döner: yazarı kayıtlı bir öneri onayda takılmaz.
func knownAuthor(t *testing.T, pool *pgxpool.Pool, admin int64) string {
	t.Helper()
	name := "Kayıtlı Yazar " + authorTag(t, pool)
	if _, err := authors.NewService(pool, nil).Create(context.Background(), admin, authors.CreateParams{Name: name}); err != nil {
		t.Fatalf("yazar açılamadı: %v", err)
	}
	return name
}

// newAuthor, verilen adla bir yazar kaydı açar ve kimliğini döner (yönetici kitabı var olan
// kayıtlarla ekler, Faz 19C). Ad bir authorTag içermelidir: temizlik ona göre yapılır.
func newAuthor(t *testing.T, pool *pgxpool.Pool, admin int64, name string) int64 {
	t.Helper()
	a, err := authors.NewService(pool, nil).Create(context.Background(), admin, authors.CreateParams{Name: name})
	if err != nil {
		t.Fatalf("yazar açılamadı: %v", err)
	}
	return a.ID
}

// anAuthor, adı önemli olmayan testler için tek yazarlık liste.
func anAuthor(t *testing.T, pool *pgxpool.Pool, admin int64) []int64 {
	t.Helper()
	return []int64{newAuthor(t, pool, admin, "Kayıtlı Yazar "+authorTag(t, pool))}
}

func paramsBy(t *testing.T, author string) books.CreateParams {
	t.Helper()
	p := params(t)
	p.Author = author
	return p
}

// linked, kitabın yazar kayıtlarının adları, kapak sırasıyla.
func linked(t *testing.T, pool *pgxpool.Pool, bookID int64) []string {
	t.Helper()
	list, err := books.NewRepository(pool).Authors(context.Background(), bookID)
	if err != nil {
		t.Fatalf("yazarlar okunamadı: %v", err)
	}
	names := make([]string, 0, len(list))
	for _, a := range list {
		names = append(names, a.Name)
	}
	return names
}

func authorText(t *testing.T, s *Service, bookID int64) string {
	t.Helper()
	b, err := s.Get(context.Background(), bookID)
	if err != nil {
		t.Fatalf("kitap okunamadı: %v", err)
	}
	return b.Author
}

// TestSuggestUnknownAuthorNeedsAdminRealDB: okurun yazdığı addan yazar DOĞMAZ (spec K3). Öneri bağsız
// kalır, onay 409'a karşılık gelen hatayı verir ve hiçbir şey değişmez; yönetici yazarı açınca aynı
// onay geçer ve kitap o yazara bağlanır.
func TestSuggestUnknownAuthorNeedsAdminRealDB(t *testing.T) {
	pool := testdb.Pool(t)
	s := NewService(pool)
	ctx := context.Background()
	user, admin := createUser(t, pool), createUser(t, pool)
	name := "Bilinmeyen Yazar " + authorTag(t, pool)

	b, err := s.Suggest(ctx, user, paramsBy(t, name))
	if err != nil {
		t.Fatalf("Suggest: %v", err)
	}
	cleanupBook(t, pool, b.ID)
	if got := linked(t, pool, b.ID); len(got) != 0 {
		t.Fatalf("kayıtlı olmayan yazarla öneri bağsız kalmalı: %v", got)
	}
	if un, err := s.UnmatchedAuthors(ctx, b); err != nil || !slices.Equal(un, []string{name}) {
		t.Errorf("kayıtlı olmayan adlar = %v (%v), beklenen [%s]", un, err, name)
	}

	if _, err := s.Approve(ctx, admin, b.ID); !errors.Is(err, authors.ErrRequired) {
		t.Fatalf("yazarı kayıtlı olmayan kitap onaylanamamalı: %v", err)
	}
	if cur, _ := s.Get(ctx, b.ID); cur.Status != books.StatusPending {
		t.Errorf("başarısız onay statüyü değiştirmemeli: %s", cur.Status)
	}
	if got := actions(t, s, b.ID); !slices.Equal(got, []string{"book.suggest"}) {
		t.Errorf("başarısız onay denetim kaydı bırakmamalı: %v", got)
	}

	if _, err := authors.NewService(pool, nil).Create(ctx, admin, authors.CreateParams{Name: name}); err != nil {
		t.Fatalf("yazar açılamadı: %v", err)
	}
	if un, err := s.UnmatchedAuthors(ctx, b); err != nil || len(un) != 0 {
		t.Errorf("yazar açıldıktan sonra kayıtlı olmayan ad kalmamalı: %v (%v)", un, err)
	}
	approved, err := s.Approve(ctx, admin, b.ID)
	if err != nil {
		t.Fatalf("yazar açıldıktan sonra onay geçmeli: %v", err)
	}
	if approved.Status != books.StatusApproved || !slices.Equal(linked(t, pool, b.ID), []string{name}) {
		t.Errorf("onaylanan kitap yazarına bağlı olmalı: statü=%s yazarlar=%v", approved.Status, linked(t, pool, b.ID))
	}
}

// TestSuggestKnownAuthorsLinkRealDB: adların HEPSİ kayıtlıysa öneri hemen bağlanır ve yazar metni
// kayıtlardaki yazıma döner; biri bile kayıtlı değilse HİÇBİRİ bağlanmaz ve metin okurun yazdığı
// hâliyle kalır (kısmi bağ, metin ile kayıtları ayrıştırırdı).
func TestSuggestKnownAuthorsLinkRealDB(t *testing.T) {
	pool := testdb.Pool(t)
	s := NewService(pool)
	ctx := context.Background()
	user, admin := createUser(t, pool), createUser(t, pool)
	tag := authorTag(t, pool)
	first, second := "Çağdaş Öykücü "+tag, "İkinci Yazar "+tag
	svc := authors.NewService(pool, nil)
	for _, n := range []string{first, second} {
		if _, err := svc.Create(ctx, admin, authors.CreateParams{Name: n}); err != nil {
			t.Fatalf("yazar açılamadı: %v", err)
		}
	}

	t.Run("hepsi kayıtlı: farklı yazımla da bağlanır, metin kayıttaki yazıma döner", func(t *testing.T) {
		b, err := s.Suggest(ctx, user, paramsBy(t, "  ikinci yazar "+tag+" ,ÇAĞDAŞ ÖYKÜCÜ "+tag))
		if err != nil {
			t.Fatalf("Suggest: %v", err)
		}
		cleanupBook(t, pool, b.ID)
		if got := linked(t, pool, b.ID); !slices.Equal(got, []string{second, first}) {
			t.Errorf("yazarlar = %v, beklenen kapak sırasıyla [%s %s]", got, second, first)
		}
		if b.Author != second+", "+first {
			t.Errorf("dönen kitabın yazar metni = %q", b.Author)
		}
		if _, err := s.Approve(ctx, admin, b.ID); err != nil {
			t.Errorf("bağlı öneri onaylanabilmeli: %v", err)
		}
	})

	t.Run("biri kayıtlı değil: hiçbiri bağlanmaz", func(t *testing.T) {
		text := first + ", Yabancı " + tag
		b, err := s.Suggest(ctx, user, paramsBy(t, text))
		if err != nil {
			t.Fatalf("Suggest: %v", err)
		}
		cleanupBook(t, pool, b.ID)
		if got := linked(t, pool, b.ID); len(got) != 0 {
			t.Errorf("kısmi bağ olmamalı: %v", got)
		}
		if b.Author != text {
			t.Errorf("yazar metni okurun yazdığı hâliyle kalmalı: %q", b.Author)
		}
		if un, _ := s.UnmatchedAuthors(ctx, b); !slices.Equal(un, []string{"Yabancı " + tag}) {
			t.Errorf("kayıtlı olmayan adlar = %v", un)
		}
	})
}

// TestCreateApprovedLinksAuthorsRealDB: yönetici kitabı var olan yazar KAYITLARIYLA ekler (Faz 19C).
// Kitap verilen sırayla bağlanır, yazar metni kayıtlardan üretilir, kimlikler denetim kaydına yazılır.
// Yazar açılmaz; boş liste ve olmayan kimlik reddedilir ve geride kitap kalmaz. Düzeltme (Update)
// yazarlara dokunmaz.
func TestCreateApprovedLinksAuthorsRealDB(t *testing.T) {
	pool := testdb.Pool(t)
	s := NewService(pool)
	ctx := context.Background()
	admin := createUser(t, pool)
	tag := authorTag(t, pool)
	a, b := "Ada Yazar "+tag, "Bora Yazar "+tag
	aID, bID := newAuthor(t, pool, admin, a), newAuthor(t, pool, admin, b)

	// Çağıranın yazdığı metin kullanılmaz: metin kayıtlardan üretilir.
	book, err := s.CreateApproved(ctx, admin, paramsBy(t, "Başka Biri"), []int64{bID, aID})
	if err != nil {
		t.Fatalf("CreateApproved: %v", err)
	}
	cleanupBook(t, pool, book.ID)
	if got := linked(t, pool, book.ID); !slices.Equal(got, []string{b, a}) {
		t.Fatalf("yazarlar verilen sırayla bağlanmalı: %v", got)
	}
	if book.Author != b+", "+a || book.Status != books.StatusApproved {
		t.Errorf("dönen kitap: yazar metni %q, statü %s", book.Author, book.Status)
	}
	if got := auditAuthorIDs(t, s, book.ID, "book.create"); !slices.Equal(got, []int64{bID, aID}) {
		t.Errorf("denetim kaydında author_ids = %v", got)
	}

	countBooks := func() (n int) {
		t.Helper()
		if err := pool.QueryRow(ctx, "SELECT count(*) FROM books WHERE submitted_by = $1", admin).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	if _, err := s.CreateApproved(ctx, admin, params(t), []int64{}); !errors.Is(err, authors.ErrRequired) {
		t.Errorf("boş yazar listesi: istenen ErrRequired, gelen %v", err)
	}
	if _, err := s.CreateApproved(ctx, admin, params(t), nil); !errors.Is(err, authors.ErrRequired) {
		t.Errorf("yazar listesi yok: istenen ErrRequired, gelen %v", err)
	}
	if _, err := s.CreateApproved(ctx, admin, params(t), []int64{aID, 1 << 40}); !errors.Is(err, authors.ErrUnknown) {
		t.Errorf("olmayan yazar: istenen ErrUnknown, gelen %v", err)
	}
	if n := countBooks(); n != 1 {
		t.Errorf("reddedilen eklemeler kitap bırakmamalı: %d kitap", n)
	}
	var count int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM authors WHERE name LIKE '%' || $1", tag).Scan(&count); err != nil || count != 2 {
		t.Errorf("kitap eklemek yazar açmamalı: %d yazar (%v)", count, err)
	}

	// Düzeltme yazarlara dokunmaz; yazar metni gelse de yok sayılır (HTTP ucu alanı zaten kabul etmez).
	title, text := "Yeni Başlık "+tag, "Cem Yazar "+tag
	updated, err := s.Update(ctx, admin, book.ID, books.UpdateParams{UpdateBookDetailsParams: db.UpdateBookDetailsParams{Title: &title, Author: &text}})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if updated.Title != title || updated.Author != b+", "+a {
		t.Errorf("yalnız başlık değişmeli: %q, yazar metni %q", updated.Title, updated.Author)
	}
	if got := linked(t, pool, book.ID); !slices.Equal(got, []string{b, a}) {
		t.Errorf("düzeltme yazarları değiştirmemeli: %v", got)
	}
}

// auditAuthorIDs, kitabın son `action` kaydındaki author_ids.
func auditAuthorIDs(t *testing.T, s *Service, bookID int64, action string) []int64 {
	t.Helper()
	logs, err := s.History(context.Background(), bookID)
	if err != nil {
		t.Fatalf("History: %v", err)
	}
	for _, l := range logs { // en yeni önce
		if l.Action != action {
			continue
		}
		var d struct {
			AuthorIDs []int64 `json:"author_ids"`
		}
		if err := json.Unmarshal(l.Details, &d); err != nil {
			t.Fatalf("details JSON değil: %v", err)
		}
		return d.AuthorIDs
	}
	t.Fatalf("%s kaydı yok", action)
	return nil
}

// TestSetAuthorsRealDB: yönetici kitabın yazarlarını kayıtlardan seçer. Sıra verilen sıradır, yazar
// metni kayıtlardan üretilir; hatalı istek hiçbir şeyi değiştirmez.
func TestSetAuthorsRealDB(t *testing.T) {
	pool := testdb.Pool(t)
	s := NewService(pool)
	ctx := context.Background()
	user, admin := createUser(t, pool), createUser(t, pool)
	tag := authorTag(t, pool)
	svc := authors.NewService(pool, nil)
	x, err := svc.Create(ctx, admin, authors.CreateParams{Name: "Xenia Yazar " + tag})
	if err != nil {
		t.Fatal(err)
	}
	y, err := svc.Create(ctx, admin, authors.CreateParams{Name: "Yiğit Yazar " + tag})
	if err != nil {
		t.Fatal(err)
	}

	// Okur adı yanlış yazmış: hiçbir kayıtla eşleşmiyor.
	typo := "Ksenya Yazr " + tag
	b, err := s.Suggest(ctx, user, paramsBy(t, typo))
	if err != nil {
		t.Fatalf("Suggest: %v", err)
	}
	cleanupBook(t, pool, b.ID)

	got, err := s.SetAuthors(ctx, admin, b.ID, []int64{y.ID, x.ID, y.ID})
	if err != nil {
		t.Fatalf("SetAuthors: %v", err)
	}
	if want := y.Name + ", " + x.Name; got.Author != want {
		t.Errorf("yazar metni = %q, beklenen %q", got.Author, want)
	}
	if names := linked(t, pool, b.ID); !slices.Equal(names, []string{y.Name, x.Name}) {
		t.Errorf("yazarlar = %v (yinelenen kimlik bir kez sayılmalı)", names)
	}
	if _, err := s.Approve(ctx, admin, b.ID); err != nil {
		t.Errorf("yazarları seçilen kitap onaylanabilmeli: %v", err)
	}
	if acts := actions(t, s, b.ID); !slices.Contains(acts, "book.authors") {
		t.Errorf("denetim kaydında book.authors olmalı: %v", acts)
	}

	before := authorText(t, s, b.ID)
	for name, tc := range map[string]struct {
		ids  []int64
		want error
	}{
		"olmayan yazar": {[]int64{x.ID, -1}, authors.ErrUnknown},
		"boş liste":     {nil, authors.ErrRequired},
	} {
		if _, err := s.SetAuthors(ctx, admin, b.ID, tc.ids); !errors.Is(err, tc.want) {
			t.Errorf("%s: istenen %v, gelen %v", name, tc.want, err)
		}
		if names := linked(t, pool, b.ID); !slices.Equal(names, []string{y.Name, x.Name}) || authorText(t, s, b.ID) != before {
			t.Errorf("%s: başarısız istek yazarları ve metni değiştirmemeli: %v", name, names)
		}
	}
	if _, err := s.SetAuthors(ctx, admin, -1, []int64{x.ID}); !errors.Is(err, books.ErrNotFound) {
		t.Errorf("olmayan kitap: istenen ErrNotFound, gelen %v", err)
	}
}

// TestRestoreRequiresAuthorsRealDB: arşivden dönen kitap da yayına girer; yazar kaydı yoksa dönemez.
func TestRestoreRequiresAuthorsRealDB(t *testing.T) {
	pool := testdb.Pool(t)
	s := NewService(pool)
	ctx := context.Background()
	admin := createUser(t, pool)
	tag := authorTag(t, pool)

	b, err := s.CreateApproved(ctx, admin, params(t), []int64{newAuthor(t, pool, admin, "Arşiv Yazarı "+tag)})
	if err != nil {
		t.Fatalf("CreateApproved: %v", err)
	}
	cleanupBook(t, pool, b.ID)
	if _, err := s.Archive(ctx, admin, b.ID); err != nil {
		t.Fatalf("Archive: %v", err)
	}
	// 0021'den önce eski kodla eklenmiş bir kitabı taklit et: bağ yok, metin kayıtlı olmayan bir ad.
	testdb.Exec(t, pool, "DELETE FROM book_authors WHERE book_id = $1", b.ID)
	testdb.Exec(t, pool, "UPDATE books SET author = $2 WHERE id = $1", b.ID, "Kayıtsız "+tag)

	if _, err := s.Restore(ctx, admin, b.ID); !errors.Is(err, authors.ErrRequired) {
		t.Errorf("yazar kaydı olmayan kitap arşivden dönememeli: %v", err)
	}
	testdb.Exec(t, pool, "UPDATE books SET author = $2 WHERE id = $1", b.ID, "arşiv yazarı "+tag)
	if _, err := s.Restore(ctx, admin, b.ID); err != nil {
		t.Fatalf("metni kayıtlı bir yazarla eşleşen kitap dönebilmeli: %v", err)
	}
	if got := linked(t, pool, b.ID); !slices.Equal(got, []string{"Arşiv Yazarı " + tag}) {
		t.Errorf("dönüşte kitap yazarına bağlanmalı: %v", got)
	}
}
