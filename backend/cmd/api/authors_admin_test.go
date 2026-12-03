package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/mtgezgin/bookhub/backend/internal/authors"
	"github.com/mtgezgin/bookhub/backend/internal/books"
	"github.com/mtgezgin/bookhub/backend/internal/db"
)

// fakeAuthorAdmin, authorAdmin'in sahte uygulaması; handler'ın servise ne gönderdiğini yakalar.
type fakeAuthorAdmin struct {
	author db.Author
	list   []authors.Ref
	err    error

	calls     int
	gotActor  int64
	gotID     int64
	gotCreate authors.CreateParams
	gotUpdate authors.UpdateParams
	gotQuery  string
	gotLimit  int32
}

func (f *fakeAuthorAdmin) Create(_ context.Context, actor int64, p authors.CreateParams) (db.Author, error) {
	f.calls++
	f.gotActor, f.gotCreate = actor, p
	return f.author, f.err
}

func (f *fakeAuthorAdmin) Update(_ context.Context, actor, id int64, p authors.UpdateParams) (db.Author, error) {
	f.calls++
	f.gotActor, f.gotID, f.gotUpdate = actor, id, p
	return f.author, f.err
}

func (f *fakeAuthorAdmin) Search(_ context.Context, q string, limit int32) ([]authors.Ref, error) {
	f.calls++
	f.gotQuery, f.gotLimit = q, limit
	return f.list, f.err
}

// doAs, isteği verilen rolün token'ıyla gönderir ("ADMIN" ya da "USER").
func doAs(t *testing.T, d deps, role, method, url, body string) *httptest.ResponseRecorder {
	t.Helper()
	if role == "ADMIN" {
		return do(t, adminRouter(d), method, url, body)
	}
	return do(t, userRouter(d), method, url, body)
}

// adminAuthorFields: yöneticinin gördüğü yazarın sözleşmesi (literature_id Faz 19B).
var adminAuthorFields = []string{"id", "name", "slug", "bio", "literature_id"}

var storedAuthor = db.Author{ID: 9, Name: "Sabahattin Ali", Slug: "sabahattin-ali", Bio: "Öykücü."}

func TestHandleCreateAuthor(t *testing.T) {
	t.Run("ad kırpılır; slug ve biyografi isteğe bağlı → 201", createAuthorOK)

	t.Run("geçersiz gövde → 400, servis çağrılmaz", createAuthorBadBody)

	t.Run("servis hataları", createAuthorServiceErrors)

	t.Run("yönetici olmayan → 403; girişsiz → 401", createAuthorUnauthorized)
}

func createAuthorOK(t *testing.T) {
	fake := &fakeAuthorAdmin{author: storedAuthor}
	rec := doAs(t, deps{authorAdmin: fake}, "ADMIN", http.MethodPost, "/api/admin/authors", `{"name":"  Sabahattin Ali  "}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("durum kodu: istenen 201, gelen %d (gövde: %s)", rec.Code, rec.Body)
	}
	if fake.gotCreate != (authors.CreateParams{Name: "Sabahattin Ali"}) || fake.gotActor == 0 {
		t.Errorf("servise giden: %+v (aktör %d)", fake.gotCreate, fake.gotActor)
	}
	var body map[string]json.RawMessage
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	checkContract(t, body, adminAuthorFields)
}

func createAuthorBadBody(t *testing.T) {
	for name, body := range map[string]string{
		"ad yok":            `{"bio":"x"}`,
		"boş ad":            `{"name":"   "}`,
		"virgüllü ad":       `{"name":"Ali, Sabahattin"}`,
		"yalnız noktalama":  `{"name":"..."}`,
		"uzun ad":           `{"name":"` + strings.Repeat("a", maxAuthorLen+1) + `"}`,
		"kötü slug":         `{"name":"Ad","slug":"Kötü Slug"}`,
		"uzun biyografi":    `{"name":"Ad","bio":"` + strings.Repeat("a", maxAuthorBioLen+1) + `"}`,
		"bilinmeyen alan":   `{"name":"Ad","id":5}`,
		"denetim karakteri": `{"name":"Ad\u0000"}`,
	} {
		fake := &fakeAuthorAdmin{author: storedAuthor}
		rec := doAs(t, deps{authorAdmin: fake}, "ADMIN", http.MethodPost, "/api/admin/authors", body)
		if rec.Code != http.StatusBadRequest || fake.calls != 0 {
			t.Errorf("%s: istenen 400 ve servissiz, gelen %d (çağrı %d)", name, rec.Code, fake.calls)
		}
	}
}

func createAuthorServiceErrors(t *testing.T) {
	for err, want := range map[error]struct {
		status int
		code   string
	}{
		authors.ErrNameTaken:     {http.StatusConflict, "author_exists"},
		authors.ErrDuplicateSlug: {http.StatusConflict, "slug_conflict"},
		authors.ErrInvalidName:   {http.StatusBadRequest, "validation_error"},
		errors.New("pgx: gizli"): {http.StatusInternalServerError, "internal"},
	} {
		rec := doAs(t, deps{authorAdmin: &fakeAuthorAdmin{err: err}}, "ADMIN", http.MethodPost, "/api/admin/authors", `{"name":"Ad"}`)
		if rec.Code != want.status || errorCode(t, rec) != want.code {
			t.Errorf("%v: istenen %d %s, gelen %d %s", err, want.status, want.code, rec.Code, rec.Body)
		}
		if strings.Contains(rec.Body.String(), "gizli") {
			t.Errorf("ham hata sızdı: %s", rec.Body)
		}
	}
}

func createAuthorUnauthorized(t *testing.T) {
	fake := &fakeAuthorAdmin{author: storedAuthor}
	h := deps{authorAdmin: fake}
	if rec := doAs(t, h, "USER", http.MethodPost, "/api/admin/authors", `{"name":"Ad"}`); rec.Code != http.StatusForbidden {
		t.Errorf("okur: istenen 403, gelen %d", rec.Code)
	}
	h.tokens = fakeVerifier{}
	if rec := do(t, newRouter(h), http.MethodPost, "/api/admin/authors", `{"name":"Ad"}`); rec.Code != http.StatusUnauthorized {
		t.Errorf("girişsiz: istenen 401, gelen %d", rec.Code)
	}
	if fake.calls != 0 {
		t.Errorf("yetkisiz istek servise ulaşmamalı")
	}
}

func TestHandleUpdateAuthor(t *testing.T) {
	t.Run("yalnız gönderilen alanlar servise gider", updateAuthorPartial)

	t.Run("boş gövde, geçersiz alan, geçersiz id → 400", updateAuthorBadRequest)

	t.Run("olmayan yazar → 404; adı başkasının → 409", updateAuthorServiceErrors)
}

func updateAuthorPartial(t *testing.T) {
	fake := &fakeAuthorAdmin{author: storedAuthor}
	rec := doAs(t, deps{authorAdmin: fake}, "ADMIN", http.MethodPatch, "/api/admin/authors/9", `{"bio":" Yeni. "}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("durum kodu: istenen 200, gelen %d (gövde: %s)", rec.Code, rec.Body)
	}
	if fake.gotID != 9 || fake.gotUpdate.Name != nil || fake.gotUpdate.Slug != nil || fake.gotUpdate.Bio == nil || *fake.gotUpdate.Bio != "Yeni." {
		t.Errorf("servise giden: id=%d %+v", fake.gotID, fake.gotUpdate)
	}
}

func updateAuthorBadRequest(t *testing.T) {
	for name, tc := range map[string][2]string{
		"alan yok":      {"/api/admin/authors/9", `{}`},
		"virgüllü ad":   {"/api/admin/authors/9", `{"name":"A, B"}`},
		"boş ad":        {"/api/admin/authors/9", `{"name":""}`},
		"id sayı değil": {"/api/admin/authors/abc", `{"bio":"x"}`},
	} {
		fake := &fakeAuthorAdmin{author: storedAuthor}
		rec := doAs(t, deps{authorAdmin: fake}, "ADMIN", http.MethodPatch, tc[0], tc[1])
		if rec.Code != http.StatusBadRequest || fake.calls != 0 {
			t.Errorf("%s: istenen 400 ve servissiz, gelen %d (çağrı %d)", name, rec.Code, fake.calls)
		}
	}
}

func updateAuthorServiceErrors(t *testing.T) {
	for err, want := range map[error]int{authors.ErrNotFound: http.StatusNotFound, authors.ErrNameTaken: http.StatusConflict} {
		rec := doAs(t, deps{authorAdmin: &fakeAuthorAdmin{err: err}}, "ADMIN", http.MethodPatch, "/api/admin/authors/9", `{"name":"Ad"}`)
		if rec.Code != want {
			t.Errorf("%v: istenen %d, gelen %d", err, want, rec.Code)
		}
	}
}

func TestHandleAdminSearchAuthors(t *testing.T) {
	fake := &fakeAuthorAdmin{list: []authors.Ref{{ID: 9, Name: "Sabahattin Ali", Slug: "sabahattin-ali"}}}
	h := deps{authorAdmin: fake}

	rec := doAs(t, h, "ADMIN", http.MethodGet, "/api/admin/authors?q=%20sabah%20", "")
	if rec.Code != http.StatusOK || fake.gotQuery != "sabah" || fake.gotLimit != authorSearchLimit {
		t.Fatalf("istenen 200 ve kırpılmış sorgu, gelen %d (sorgu %q, sınır %d)", rec.Code, fake.gotQuery, fake.gotLimit)
	}
	var got struct {
		Items []authorRef `json:"items"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil || len(got.Items) != 1 || got.Items[0] != (authorRef{ID: 9, Name: "Sabahattin Ali", Slug: "sabahattin-ali"}) {
		t.Errorf("beklenmeyen cevap: %s (%v)", rec.Body, err)
	}

	empty := doAs(t, deps{authorAdmin: &fakeAuthorAdmin{}}, "ADMIN", http.MethodGet, "/api/admin/authors", "")
	if !strings.Contains(empty.Body.String(), `"items":[]`) {
		t.Errorf("sonuç yoksa boş dizi (null değil): %s", empty.Body)
	}
	if rec := doAs(t, h, "ADMIN", http.MethodGet, "/api/admin/authors?q="+strings.Repeat("a", maxQueryLen+1), ""); rec.Code != http.StatusBadRequest {
		t.Errorf("uzun sorgu: istenen 400, gelen %d", rec.Code)
	}
	if rec := doAs(t, h, "USER", http.MethodGet, "/api/admin/authors", ""); rec.Code != http.StatusForbidden {
		t.Errorf("okur: istenen 403, gelen %d", rec.Code)
	}
}

func TestHandleSetBookAuthors(t *testing.T) {
	book := db.BookView{ID: 4, Title: "Kitap", Slug: "kitap", Author: "B, A", Status: books.StatusPending}
	store := fakeBooks{authors: []books.AuthorRef{{ID: 2, Name: "B", Slug: "b"}, {ID: 1, Name: "A", Slug: "a"}}}

	t.Run("sıra korunur; cevap kitabın yönetici görünümü", func(t *testing.T) { setBookAuthorsOK(t, book, store) })

	t.Run("geçersiz gövde → 400, servis çağrılmaz", func(t *testing.T) { setBookAuthorsBadBody(t, book, store) })

	t.Run("servis hataları", func(t *testing.T) { setBookAuthorsServiceErrors(t, store) })
}

func setBookAuthorsOK(t *testing.T, book db.BookView, store fakeBooks) {
	fake := &fakeModeration{book: book}
	rec := doAs(t, deps{moderation: fake, books: store}, "ADMIN", http.MethodPut, "/api/admin/books/4/authors", `{"author_ids":[2,1]}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("durum kodu: istenen 200, gelen %d (gövde: %s)", rec.Code, rec.Body)
	}
	if fake.gotID != 4 || len(fake.gotAuthorIDs) != 2 || fake.gotAuthorIDs[0] != 2 || fake.gotAuthorIDs[1] != 1 {
		t.Errorf("servise giden: kitap %d, yazarlar %v", fake.gotID, fake.gotAuthorIDs)
	}
	var got adminBookDetailResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Authors) != 2 || got.Authors[0].Slug != "b" || got.UnmatchedAuthors == nil || len(got.UnmatchedAuthors) != 0 {
		t.Errorf("cevap yazarları sırayla ve boş unmatched_authors dizisiyle taşımalı: %+v / %v", got.Authors, got.UnmatchedAuthors)
	}
}

func setBookAuthorsBadBody(t *testing.T, book db.BookView, store fakeBooks) {
	ids := strings.TrimSuffix(strings.Repeat("1,", maxAuthorsPerBook+1), ",")
	for name, body := range map[string]string{
		"boş liste": `{"author_ids":[]}`, "alan yok": `{}`, "negatif": `{"author_ids":[1,-2]}`,
		"çok fazla": `{"author_ids":[` + ids + `]}`, "bilinmeyen alan": `{"author_ids":[1],"author":"x"}`,
	} {
		fake := &fakeModeration{book: book}
		rec := doAs(t, deps{moderation: fake, books: store}, "ADMIN", http.MethodPut, "/api/admin/books/4/authors", body)
		if rec.Code != http.StatusBadRequest || len(fake.calls) != 0 {
			t.Errorf("%s: istenen 400 ve servissiz, gelen %d (çağrılar %v)", name, rec.Code, fake.calls)
		}
	}
}

func setBookAuthorsServiceErrors(t *testing.T, store fakeBooks) {
	for err, want := range map[error]string{
		authors.ErrUnknown: "unknown_author", books.ErrNotFound: "not_found", authors.ErrRequired: "authors_required",
	} {
		rec := doAs(t, deps{moderation: &fakeModeration{err: err}, books: store}, "ADMIN", http.MethodPut, "/api/admin/books/4/authors", `{"author_ids":[1]}`)
		if errorCode(t, rec) != want {
			t.Errorf("%v: istenen %s, gelen %d %s", err, want, rec.Code, rec.Body)
		}
	}
}

// TestApproveWithoutAuthors: yazarı kayıtlı olmayan kitabın onayı 409 authors_required; kitabın
// yönetici görünümü kayıtlı olmayan adları taşır (moderasyon ekranı onları gösterir).
func TestApproveWithoutAuthors(t *testing.T) {
	book := db.BookView{ID: 4, Title: "Kitap", Slug: "kitap", Author: "Yeni Yazar", Status: books.StatusPending}

	rec := doAs(t, deps{moderation: &fakeModeration{err: authors.ErrRequired}, books: fakeBooks{}}, "ADMIN", http.MethodPost, "/api/admin/books/4/approve", "")
	if rec.Code != http.StatusConflict || errorCode(t, rec) != "authors_required" {
		t.Errorf("istenen 409 authors_required, gelen %d %s", rec.Code, rec.Body)
	}

	rec = doAs(t, deps{moderation: &fakeModeration{book: book, unmatched: []string{"Yeni Yazar"}}, books: fakeBooks{}}, "ADMIN", http.MethodGet, "/api/admin/books/4", "")
	var got adminBookDetailResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if len(got.UnmatchedAuthors) != 1 || got.UnmatchedAuthors[0] != "Yeni Yazar" || got.Authors == nil || len(got.Authors) != 0 {
		t.Errorf("unmatched_authors ve boş authors bekleniyordu: %+v / %+v", got.UnmatchedAuthors, got.Authors)
	}
}
