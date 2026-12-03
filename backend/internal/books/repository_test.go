package books

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/mtgezgin/bookhub/backend/internal/database"
	"github.com/mtgezgin/bookhub/backend/internal/db"
)

// fakeRow, pgx.Row'un SAHTE (fake) uygulaması: Scan çağrılınca ya söylenen hatayı
// döner ya da söylenen kitabı doldurur. Amaç DB'yi taklit etmek değil —
// Get'in HATA ÇEVİRİSİNİ (sürücü dili → domain dili) DB'siz kanıtlamak.
type fakeRow struct {
	err  error
	book db.BookView
}

func (r fakeRow) Scan(dest ...any) error {
	if r.err != nil {
		return r.err
	}
	// Alan sırası sqlc'nin ürettiği Scan sırasıdır (id, title, ...);
	// bu test yalnızca ilk ikisinin geçtiğini doğrulamak için yeterince doldurur.
	if len(dest) > 0 {
		if p, ok := dest[0].(*int64); ok {
			*p = r.book.ID
		}
	}
	if len(dest) > 1 {
		if p, ok := dest[1].(*string); ok {
			*p = r.book.Title
		}
	}
	return nil
}

// fakeDBTX, sqlc'nin ürettiği db.DBTX interface'inin sahtesi. Repository bunu
// kabul ettiği için (bkz. NewRepository) araya gerçek havuz olmadan girebiliyoruz.
// row  → QueryRow ile giden sorgular (:one → Get, Create)
// rows → Query ile giden sorgular (:many → List); yalnızca hata yolu için.
type fakeDBTX struct {
	row      fakeRow
	queryErr error
}

func (f fakeDBTX) Exec(context.Context, string, ...interface{}) (pgconn.CommandTag, error) {
	return pgconn.CommandTag{}, errors.New("Exec bu testte kullanılmıyor")
}

func (f fakeDBTX) Query(context.Context, string, ...interface{}) (pgx.Rows, error) {
	if f.queryErr != nil {
		return nil, f.queryErr
	}
	return nil, errors.New("Query bu testte kullanılmıyor")
}

func (f fakeDBTX) QueryRow(context.Context, string, ...interface{}) pgx.Row {
	return f.row
}

// fakeBeginner, transaction açabilen sahte bağlantı: Create kitabı ve varsayılan baskısını bir
// transaction'da açar (Faz 16). fakeDBTX'in kendisinde Begin YOK, çünkü SetGenres'in
// "transaction açamayan bağlantı" yolu (TestRepositorySetGenresNoTx) ona dayanıyor.
// Sahte transaction sorguları aynı sahte bağlantıya yollar; Commit/Rollback hiçbir şey yapmaz.
type fakeBeginner struct{ fakeDBTX }

func (f fakeBeginner) Begin(context.Context) (pgx.Tx, error) { return fakeTx{f: f.fakeDBTX}, nil }

// fakeTx, pgx.Tx'i gömer (nil): testin çağırmadığı bir metot çağrılırsa panik eder ve fark edilir.
type fakeTx struct {
	pgx.Tx
	f fakeDBTX
}

func (t fakeTx) Exec(ctx context.Context, sql string, args ...interface{}) (pgconn.CommandTag, error) {
	return t.f.Exec(ctx, sql, args...)
}
func (t fakeTx) Query(ctx context.Context, sql string, args ...interface{}) (pgx.Rows, error) {
	return t.f.Query(ctx, sql, args...)
}
func (t fakeTx) QueryRow(ctx context.Context, sql string, args ...interface{}) pgx.Row {
	return t.f.QueryRow(ctx, sql, args...)
}
func (fakeTx) Commit(context.Context) error   { return nil }
func (fakeTx) Rollback(context.Context) error { return nil }

type getErrorCase struct {
	name            string
	row             fakeRow
	wantErrIs       error  // errors.Is ile YAKALANMALI (nil = hata beklenmiyor)
	notErrIs        error  // errors.Is ile YAKALANMAMALI
	wantErrContains string // hata metninde geçmesi beklenen bağlam
	wantID          int64  // başarı durumunda beklenen kitap id'si
}

// TestRepositoryGetErrorTranslation, Get'in SÜRÜCÜ hatasını domain sınırından
// geçirmediğini doğrular: pgx.ErrNoRows → ErrNotFound (sarılmadan, tanınabilir),
// diğer hatalar ise %w ile bağlam eklenerek sarılır (zincir korunur, ErrNotFound'a
// dönüşmez). Görünürlük sınırının (status='APPROVED') kendisi SQL'de yaşıyor;
// onu repository_integration_test.go gerçek DB'ye karşı kanıtlar.
func TestRepositoryGetErrorTranslation(t *testing.T) {
	errConn := errors.New("bağlantı koptu: çok gizli sürücü detayı")

	tests := []getErrorCase{
		{
			name:      "satır yok → ErrNotFound (pgx hatası domain'e geçmez)",
			row:       fakeRow{err: pgx.ErrNoRows},
			wantErrIs: ErrNotFound,
			notErrIs:  pgx.ErrNoRows,
		},
		{
			name:            "beklenmeyen hata → %w ile sarılır, ErrNotFound'a dönüşmez",
			row:             fakeRow{err: errConn},
			wantErrIs:       errConn,
			notErrIs:        ErrNotFound,
			wantErrContains: "id=42",
		},
		{
			name:   "satır var → kitap döner",
			row:    fakeRow{book: db.BookView{ID: 42, Title: "Clean Code"}},
			wantID: 42,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runGetErrorCase(t, tt)
		})
	}
}

// runGetErrorCase: TestRepositoryGetErrorTranslation içindeki tablo satırlarının (döngünün) alt testi.
func runGetErrorCase(t *testing.T, tt getErrorCase) {
	repo := NewRepository(fakeDBTX{row: tt.row})

	got, err := repo.Get(context.Background(), 42)

	if tt.wantErrIs == nil {
		if err != nil {
			t.Fatalf("beklenmeyen hata: %v", err)
		}
		if got.ID != tt.wantID {
			t.Errorf("kitap id: istenen %d, gelen %d", tt.wantID, got.ID)
		}
		return
	}

	if !errors.Is(err, tt.wantErrIs) {
		t.Fatalf("hata zinciri: %v hatasını taşıması isteniyordu, gelen %v", tt.wantErrIs, err)
	}
	if tt.notErrIs != nil && errors.Is(err, tt.notErrIs) {
		t.Errorf("hata %v'a çözülmemeliydi (sınır sızdırıyor), gelen %v", tt.notErrIs, err)
	}
	if tt.wantErrContains != "" && !strings.Contains(err.Error(), tt.wantErrContains) {
		t.Errorf("hata metni %q içermeliydi, gelen %q", tt.wantErrContains, err.Error())
	}
}

// TestRepositoryListErrorWrapping, List'in hata yolunu doğrular. Get'ten
// KASITLI farkı: burada ErrNotFound çevirisi YOKTUR — ":many" sorgusu satır
// bulamazsa bu bir hata değil, boş listedir. Dolayısıyla List'ten dönen her hata
// GERÇEK bir hatadır ve sarılarak (%w) yukarı verilir; ErrNotFound'a dönüşmez.
// Ayrıca hata yolunda slice'ın nil dönmesi beklenir (zero value; çağıran zaten
// önce err'e bakar — boş slice döndürmek "sonuç var ama boş" yanılgısı yaratırdı).
func TestRepositoryListErrorWrapping(t *testing.T) {
	errConn := errors.New("bağlantı koptu: çok gizli sürücü detayı")

	repo := NewRepository(fakeDBTX{queryErr: errConn})

	got, _, err := repo.List(context.Background(), ListFilter{Limit: 20})

	if err == nil {
		t.Fatalf("hata bekleniyordu ama gelmedi (gelen liste: %+v)", got)
	}
	if !errors.Is(err, errConn) {
		t.Errorf("hata zinciri kopmuş: alttaki sürücü hatası taşınmalıydı, gelen %v", err)
	}
	if errors.Is(err, ErrNotFound) {
		t.Errorf("List hatası ErrNotFound'a çözülmemeli (boş sonuç ≠ hata), gelen %v", err)
	}
	if !strings.Contains(err.Error(), "kitap listeleme sorgusu") {
		t.Errorf("hata metni bağlam içermeliydi (\"kitap listeleme sorgusu\"), gelen %q", err.Error())
	}
	if got != nil {
		t.Errorf("hata yolunda nil slice dönmeliydi, gelen %+v", got)
	}
}

type createErrorCase struct {
	name          string
	rowErr        error
	wantErrIs     error
	wantDuplicate bool
	wantWrapped   bool // "kitap ekleme sorgusu" bağlamıyla sarılmış olmalı
}

// TestRepositoryCreateErrors, Create'in hata çevirisini doğrular. Kritik iki iddia:
//
//  1. Postgres 23505 (unique_violation) → ErrDuplicateSlug, SARILMADAN. Handler bunu
//     409'a çevirir; bu çeviri kırılırsa istemci hatası 500 olarak görünür.
//     DİKKAT: düz bir errors.New("duplicate key ...") bu dalı TETİKLEMEZ — repository
//     errors.As ile *pgconn.PgError arar. Gerçek sürücü hatası tipini kurmak şart;
//     aksi halde test kapsıyormuş gibi görünür ama eski dalı çalıştırır.
//  2. pgx.ErrNoRows Create'te ErrNotFound'a ÇEVRİLMEZ: o çeviri Get'e özgü bir domain
//     kararıdır ("aradığın yok"); bir INSERT'ten satır dönmemesi beklenmeyen bir durumdur.
func TestRepositoryCreateErrors(t *testing.T) {
	errConn := errors.New("bağlantı koptu")

	tests := []createErrorCase{
		{
			name:          "gerçek 23505 PgError → ErrDuplicateSlug (sarılmadan)",
			rowErr:        &pgconn.PgError{Code: "23505", ConstraintName: "books_slug_key"},
			wantErrIs:     ErrDuplicateSlug,
			wantDuplicate: true,
		},
		{
			name:        "başka bir PgError (23503 FK ihlali) → çakışma DEĞİL, sarılır",
			rowErr:      &pgconn.PgError{Code: "23503"},
			wantWrapped: true,
		},
		{
			name:        "sürücü hatası → %w ile sarılır, zincir korunur",
			rowErr:      errConn,
			wantErrIs:   errConn,
			wantWrapped: true,
		},
		{
			name:        "pgx.ErrNoRows → ErrNotFound'a DÖNÜŞMEZ",
			rowErr:      pgx.ErrNoRows,
			wantErrIs:   pgx.ErrNoRows,
			wantWrapped: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runCreateErrorCase(t, tt)
		})
	}
}

// runCreateErrorCase: TestRepositoryCreateErrors içindeki tablo satırlarının (döngünün) alt testi.
func runCreateErrorCase(t *testing.T, tt createErrorCase) {
	repo := NewRepository(fakeBeginner{fakeDBTX{row: fakeRow{err: tt.rowErr}}})

	got, err := repo.Create(context.Background(), CreateParams{CreateBookParams: db.CreateBookParams{
		Title: "Yeni Kitap", Slug: "yeni-kitap", Author: "Yazar", Status: StatusApproved,
	}})

	if err == nil {
		t.Fatalf("hata bekleniyordu ama gelmedi (gelen kitap: %+v)", got)
	}
	if tt.wantErrIs != nil && !errors.Is(err, tt.wantErrIs) {
		t.Errorf("hata zinciri: %v taşınmalıydı, gelen %v", tt.wantErrIs, err)
	}
	if errors.Is(err, ErrDuplicateSlug) != tt.wantDuplicate {
		t.Errorf("ErrDuplicateSlug: istenen %v, gelen hata %v", tt.wantDuplicate, err)
	}
	if errors.Is(err, ErrNotFound) {
		t.Errorf("Create hatası ErrNotFound'a çözülmemeli, gelen %v", err)
	}
	if strings.Contains(err.Error(), "kitap ekleme sorgusu") != tt.wantWrapped {
		t.Errorf("bağlam sarması: istenen %v, gelen %q", tt.wantWrapped, err.Error())
	}
	if got != (db.BookView{}) {
		t.Errorf("hata yolunda zero-value Book dönmeliydi, gelen %+v", got)
	}
}

// TestRepositorySetGenresNoTx: fakeDBTX Begin sağlamaz → SetGenres, WithTx'in ErrNoTx'ini
// döner; türler transaction'sız yazılmaya çalışılmaz.
func TestRepositorySetGenresNoTx(t *testing.T) {
	err := NewRepository(fakeDBTX{}).SetGenres(context.Background(), 1, []int64{2})
	if !errors.Is(err, database.ErrNoTx) {
		t.Errorf("database.ErrNoTx bekleniyordu, gelen %v", err)
	}
}

// TestRepositoryGenresForBooksEmpty: boş id listesi SORGU ATMADAN boş, nil olmayan bir
// map döner. fakeDBTX'in Query'si hata dönecek şekilde kurulu: sorgu atılsaydı hata görünürdü.
func TestRepositoryGenresForBooksEmpty(t *testing.T) {
	repo := NewRepository(fakeDBTX{queryErr: errors.New("sorgu atılmamalıydı")})

	for _, ids := range [][]int64{nil, {}} {
		got, err := repo.GenresForBooks(context.Background(), ids)
		if err != nil {
			t.Fatalf("boş liste için sorgu atılmamalıydı, gelen hata: %v", err)
		}
		if got == nil {
			t.Error("nil değil, boş map dönmeliydi")
		}
		if len(got) != 0 {
			t.Errorf("boş map bekleniyordu, gelen %v", got)
		}
	}
}

// emptyRows, sıfır satırlık bir pgx.Rows: ListBooks başarılı (boş) dönsün ki hata
// ikinci sorguda (CountBooks) tetiklenebilsin.
type emptyRows struct{}

func (emptyRows) Close()                                       {}
func (emptyRows) Err() error                                   { return nil }
func (emptyRows) CommandTag() pgconn.CommandTag                { return pgconn.CommandTag{} }
func (emptyRows) FieldDescriptions() []pgconn.FieldDescription { return nil }
func (emptyRows) Next() bool                                   { return false }
func (emptyRows) Scan(...any) error                            { return errors.New("satır yok") }
func (emptyRows) Values() ([]any, error)                       { return nil, nil }
func (emptyRows) RawValues() [][]byte                          { return nil }
func (emptyRows) Conn() *pgx.Conn                              { return nil }
func (emptyRows) TypeMap() *pgtype.Map                         { return nil }

// countFailDBTX: liste sorgusu boş döner, sayım sorgusu (QueryRow) row.err ile patlar.
type countFailDBTX struct{ fakeDBTX }

func (countFailDBTX) Query(context.Context, string, ...interface{}) (pgx.Rows, error) {
	return emptyRows{}, nil
}

// TestRepositoryListCountErrorWrapping: ikinci sorgu (CountBooks) hata verirse List
// sayım bağlamıyla sarılı hata döner ve liste de nil olur.
func TestRepositoryListCountErrorWrapping(t *testing.T) {
	errConn := errors.New("bağlantı koptu")
	repo := NewRepository(countFailDBTX{fakeDBTX{row: fakeRow{err: errConn}}})

	got, total, err := repo.List(context.Background(), ListFilter{Limit: 20})
	if !errors.Is(err, errConn) {
		t.Fatalf("sarılı sürücü hatası bekleniyordu, gelen %v", err)
	}
	if !strings.Contains(err.Error(), "kitap sayma sorgusu") {
		t.Errorf("hata metni \"kitap sayma sorgusu\" bağlamını içermeli, gelen %q", err.Error())
	}
	if got != nil || total != 0 {
		t.Errorf("hata yolunda nil liste ve 0 toplam bekleniyordu, gelen %+v, %d", got, total)
	}
}

// TestRepositoryListRatingAverageError: puana göre sıralamada önce genel ortalama okunur;
// o sorgu (QueryRow) patlarsa List liste sorgusuna hiç geçmeden, "genel ortalama sorgusu"
// bağlamıyla sarılı hatayı döner. Query ayrı bir hata döndürecek şekilde kurulu: liste
// sorgusu atılsaydı gelen hata errConn değil o olurdu.
func TestRepositoryListRatingAverageError(t *testing.T) {
	errConn := errors.New("bağlantı koptu")
	errList := errors.New("liste sorgusu atılmamalıydı")
	repo := NewRepository(fakeDBTX{row: fakeRow{err: errConn}, queryErr: errList})

	got, total, err := repo.List(context.Background(), ListFilter{Sort: SortRating, MinVotes: 5, ColdStart: 3, Limit: 20})
	if !errors.Is(err, errConn) {
		t.Fatalf("genel ortalama sorgusunun sarılı hatası bekleniyordu, gelen %v", err)
	}
	if errors.Is(err, errList) {
		t.Errorf("ortalama hatasından sonra liste sorgusu atılmamalıydı, gelen %v", err)
	}
	if !strings.Contains(err.Error(), "genel ortalama sorgusu") {
		t.Errorf("hata metni \"genel ortalama sorgusu\" bağlamını içermeli, gelen %q", err.Error())
	}
	if got != nil || total != 0 {
		t.Errorf("hata yolunda nil liste ve 0 toplam bekleniyordu, gelen %+v, %d", got, total)
	}
}

// averageRow, GlobalAverageRating'e sabit bir C, CountBooks'a 0 döner.
type averageRow struct{ c float64 }

func (r averageRow) Scan(dest ...any) error {
	switch p := dest[0].(type) {
	case *float64:
		*p = r.c
	case *int64:
		*p = 0
	}
	return nil
}

// captureDBTX, liste sorgusunun argümanlarını kaydeder.
type captureDBTX struct {
	fakeDBTX
	row  pgx.Row
	args *[]any
}

func (f captureDBTX) QueryRow(context.Context, string, ...interface{}) pgx.Row { return f.row }

func (f captureDBTX) Query(_ context.Context, _ string, args ...interface{}) (pgx.Rows, error) {
	*f.args = args
	return emptyRows{}, nil
}

// TestRepositoryListRatingUsesDatabaseAverage: puan sırasının C'si veritabanındaki genel ortalamadır
// (GlobalAverageRating), soğuk başlangıç değeri değil. Biri ColdStart'ı doğrudan C diye verirse
// katalog sırası "en sevilenler" şeridinden sessizce ayrışırdı.
func TestRepositoryListRatingUsesDatabaseAverage(t *testing.T) {
	var args []any
	repo := NewRepository(captureDBTX{row: averageRow{c: 7.25}, args: &args})
	if _, _, err := repo.List(context.Background(), ListFilter{Sort: SortRating, MinVotes: 5, ColdStart: 3, Limit: 20}); err != nil {
		t.Fatalf("liste okunamadı: %v", err)
	}
	// Sıra sqlc'nin ürettiği çağrıdakidir: m, c, offset, limit (tür süzgeci ayrı sorgudadır).
	if len(args) < 2 || args[1] != 7.25 {
		t.Errorf("C olarak genel ortalama (7.25) bekleniyordu, gelen argümanlar %v", args)
	}
}

type searchArgsCase struct {
	name     string
	filter   ListFilter
	wantSort string
	wantM    float64
	wantC    float64
}

// TestRepositorySearchArguments: aramanın sorguya verdiği sıra ve puan parametreleri.
// Sıra sqlc'nin ürettiği çağrıdakidir: query, sort, m, c, genre, offset, limit.
//   - Sıra belirtilmemişse (ya da aramasız listeden kalan bir değerse) ilgi sırası gider.
//   - Puan sırasının C'si List'teki gibi veritabanındaki genel ortalamadır; diğer sıralarda genel
//     ortalama HİÇ okunmaz (yazarken arama için fazladan bir sorgu olurdu).
func TestRepositorySearchArguments(t *testing.T) {
	tests := []searchArgsCase{
		{"varsayılan → ilgi sırası", ListFilter{Query: "dune", Limit: 12}, "relevance", 0, 0},
		{"ilgi sırası açıkça", ListFilter{Query: "dune", Sort: SortRelevance, Limit: 12}, "relevance", 0, 0},
		{"en yeni", ListFilter{Query: "dune", Sort: SortNewest, Limit: 12}, "newest", 0, 0},
		{"puan: m filtreden, C veritabanından", ListFilter{Query: "dune", Sort: SortRating, MinVotes: 5, ColdStart: 3, Limit: 12}, "rating", 5, 7.25},
		{"tanınmayan sıra → ilgi sırası", ListFilter{Query: "dune", Sort: Sort("title"), Limit: 12}, "relevance", 0, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runSearchArgsCase(t, tt)
		})
	}
}

// runSearchArgsCase: TestRepositorySearchArguments içindeki tablo satırlarının (döngünün) alt testi.
func runSearchArgsCase(t *testing.T, tt searchArgsCase) {
	var args []any
	// averageRow: genel ortalama okunursa 7.25 döner; okunmazsa C sıfır kalır.
	repo := NewRepository(captureDBTX{row: averageRow{c: 7.25}, args: &args})
	hits, total, err := repo.Search(context.Background(), tt.filter)
	if err != nil {
		t.Fatalf("arama: %v", err)
	}
	if hits == nil || len(hits) != 0 || total != 0 {
		t.Errorf("boş sonuç nil olmayan boş dilim ve 0 toplam olmalı: %#v, %d", hits, total)
	}
	if len(args) != 7 {
		t.Fatalf("7 argüman bekleniyordu, gelen %v", args)
	}
	if args[0] != "dune" || args[1] != tt.wantSort || args[2] != tt.wantM || args[3] != tt.wantC {
		t.Errorf("argümanlar (query, sort, m, c): gelen %v; istenen dune %s %v %v", args[:4], tt.wantSort, tt.wantM, tt.wantC)
	}
	if g, ok := args[4].(*string); !ok || g != nil {
		t.Errorf("tür verilmediyse NULL gitmeli, gelen %#v", args[4])
	}
}

// TestRepositorySearchErrorWrapping: arama sorgusu hata verirse bağlamıyla sarılır; puan sırasında
// genel ortalama okunamazsa arama sorgusuna hiç geçilmez.
func TestRepositorySearchErrorWrapping(t *testing.T) {
	errConn := errors.New("bağlantı koptu")

	_, _, err := NewRepository(fakeDBTX{queryErr: errConn}).Search(context.Background(), ListFilter{Query: "dune", Limit: 12})
	if !errors.Is(err, errConn) || !strings.Contains(err.Error(), "kitap arama sorgusu") {
		t.Errorf("\"kitap arama sorgusu\" bağlamıyla sarılı hata bekleniyordu, gelen %v", err)
	}

	errSearch := errors.New("arama sorgusu atılmamalıydı")
	_, _, err = NewRepository(fakeDBTX{row: fakeRow{err: errConn}, queryErr: errSearch}).
		Search(context.Background(), ListFilter{Query: "dune", Sort: SortRating, Limit: 12})
	if !errors.Is(err, errConn) || errors.Is(err, errSearch) || !strings.Contains(err.Error(), "genel ortalama sorgusu") {
		t.Errorf("genel ortalama hatası bekleniyordu (arama sorgusu atılmadan), gelen %v", err)
	}
}

// TestDecodeGenres: SearchBooks'un jsonb tür dizisi db.Genre'ye çevrilir; boş dizi nil olmayan boş
// dilimdir (cevapta "genres": [] çıkar), bozuk veri hata verir.
func TestDecodeGenres(t *testing.T) {
	got, err := decodeGenres([]byte(`[{"id": 3, "name": "Roman", "slug": "roman"}, {"id": 7, "name": "Bilim Kurgu", "slug": "bilim-kurgu"}]`))
	if err != nil {
		t.Fatalf("çözülemedi: %v", err)
	}
	want := []db.Genre{{ID: 3, Name: "Roman", Slug: "roman"}, {ID: 7, Name: "Bilim Kurgu", Slug: "bilim-kurgu"}}
	if len(got) != 2 || got[0] != want[0] || got[1] != want[1] {
		t.Errorf("gelen %+v, istenen %+v", got, want)
	}

	empty, err := decodeGenres([]byte(`[]`))
	if err != nil || empty == nil || len(empty) != 0 {
		t.Errorf("boş dizi nil olmayan boş dilim olmalı: %#v, %v", empty, err)
	}
	if _, err := decodeGenres([]byte(`{"id": 3}`)); err == nil {
		t.Error("dizi olmayan veri hata vermeliydi")
	}
}
