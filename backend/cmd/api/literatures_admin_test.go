package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/mtgezgin/bookhub/backend/internal/authors"
	"github.com/mtgezgin/bookhub/backend/internal/db"
	"github.com/mtgezgin/bookhub/backend/internal/literatures"
)

// fakeLiteratureAdmin, literatureAdmin'in sahte uygulaması; handler'ın servise ne gönderdiğini yakalar.
type fakeLiteratureAdmin struct {
	lit  db.Literature
	list []db.Literature
	err  error

	calls     int
	gotActor  int64
	gotID     int64
	gotCreate literatures.CreateParams
	gotUpdate literatures.UpdateParams
}

func (f *fakeLiteratureAdmin) Create(_ context.Context, actor int64, p literatures.CreateParams) (db.Literature, error) {
	f.calls++
	f.gotActor, f.gotCreate = actor, p
	return f.lit, f.err
}

func (f *fakeLiteratureAdmin) Update(_ context.Context, actor, id int64, p literatures.UpdateParams) (db.Literature, error) {
	f.calls++
	f.gotActor, f.gotID, f.gotUpdate = actor, id, p
	return f.lit, f.err
}

func (f *fakeLiteratureAdmin) All(context.Context) ([]db.Literature, error) {
	f.calls++
	return f.list, f.err
}

var storedLiterature = db.Literature{ID: 3, Name: "Rus edebiyatı", Slug: "rus-edebiyati", Description: "Kısa."}

var adminLiteratureFields = []string{"id", "name", "slug", "description"}

func TestHandleCreateLiterature(t *testing.T) {
	t.Run("ad kırpılır; slug ve açıklama isteğe bağlı → 201", createLiteratureOK)
	t.Run("geçersiz gövde → 400, servis çağrılmaz", createLiteratureBadBody)
	t.Run("servis hataları", literatureServiceErrors)
	t.Run("yönetici olmayan → 403; girişsiz → 401", literatureAdminUnauthorized)
}

func createLiteratureOK(t *testing.T) {
	fake := &fakeLiteratureAdmin{lit: storedLiterature}
	rec := doAs(t, deps{literatureAdmin: fake}, "ADMIN", http.MethodPost, "/api/admin/literatures", `{"name":"  Rus edebiyatı  ","description":" Kısa. "}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("durum kodu: istenen 201, gelen %d (gövde: %s)", rec.Code, rec.Body)
	}
	if fake.gotCreate != (literatures.CreateParams{Name: "Rus edebiyatı", Description: "Kısa."}) || fake.gotActor == 0 {
		t.Errorf("servise giden: %+v (aktör %d)", fake.gotCreate, fake.gotActor)
	}
	var body map[string]json.RawMessage
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	checkContract(t, body, adminLiteratureFields)
}

func createLiteratureBadBody(t *testing.T) {
	for name, body := range map[string]string{
		"ad yok":            `{"description":"x"}`,
		"boş ad":            `{"name":"   "}`,
		"uzun ad":           `{"name":"` + strings.Repeat("a", maxNameLen+1) + `"}`,
		"kötü slug":         `{"name":"Ad","slug":"Kötü Slug"}`,
		"uzun açıklama":     `{"name":"Ad","description":"` + strings.Repeat("a", maxLiteratureDescriptionLen+1) + `"}`,
		"bilinmeyen alan":   `{"name":"Ad","id":5}`,
		"denetim karakteri": `{"name":"Ad\u0000"}`,
	} {
		fake := &fakeLiteratureAdmin{lit: storedLiterature}
		rec := doAs(t, deps{literatureAdmin: fake}, "ADMIN", http.MethodPost, "/api/admin/literatures", body)
		if rec.Code != http.StatusBadRequest || fake.calls != 0 {
			t.Errorf("%s: istenen 400 ve servissiz, gelen %d (çağrı %d)", name, rec.Code, fake.calls)
		}
	}
}

func literatureServiceErrors(t *testing.T) {
	for err, want := range map[error]struct {
		status int
		code   string
	}{
		literatures.ErrNameTaken:     {http.StatusConflict, "literature_exists"},
		literatures.ErrDuplicateSlug: {http.StatusConflict, "slug_conflict"},
		literatures.ErrInvalidName:   {http.StatusBadRequest, "validation_error"},
		literatures.ErrNotFound:      {http.StatusNotFound, "not_found"},
		errors.New("pgx: gizli"):     {http.StatusInternalServerError, "internal"},
	} {
		for _, call := range [][2]string{{http.MethodPost, "/api/admin/literatures"}, {http.MethodPatch, "/api/admin/literatures/3"}} {
			rec := doAs(t, deps{literatureAdmin: &fakeLiteratureAdmin{err: err}}, "ADMIN", call[0], call[1], `{"name":"Ad"}`)
			if rec.Code != want.status || errorCode(t, rec) != want.code {
				t.Errorf("%s %v: istenen %d %s, gelen %d %s", call[0], err, want.status, want.code, rec.Code, rec.Body)
			}
			if strings.Contains(rec.Body.String(), "gizli") {
				t.Errorf("ham hata sızdı: %s", rec.Body)
			}
		}
	}
}

func literatureAdminUnauthorized(t *testing.T) {
	for _, call := range [][3]string{
		{http.MethodGet, "/api/admin/literatures", ""},
		{http.MethodPost, "/api/admin/literatures", `{"name":"Ad"}`},
		{http.MethodPatch, "/api/admin/literatures/3", `{"name":"Ad"}`},
	} {
		fake := &fakeLiteratureAdmin{lit: storedLiterature}
		h := deps{literatureAdmin: fake}
		if rec := doAs(t, h, "USER", call[0], call[1], call[2]); rec.Code != http.StatusForbidden {
			t.Errorf("%s okur: istenen 403, gelen %d", call[0], rec.Code)
		}
		h.tokens = fakeVerifier{}
		if rec := do(t, newRouter(h), call[0], call[1], call[2]); rec.Code != http.StatusUnauthorized {
			t.Errorf("%s girişsiz: istenen 401, gelen %d", call[0], rec.Code)
		}
		if fake.calls != 0 {
			t.Errorf("%s: yetkisiz istek servise ulaşmamalı", call[0])
		}
	}
}

func TestHandleUpdateLiterature(t *testing.T) {
	t.Run("yalnız gönderilen alanlar servise gider → 200", updateLiteratureOK)
	t.Run("geçersiz gövde ya da id → 400, servis çağrılmaz", updateLiteratureBadRequest)
}

func updateLiteratureOK(t *testing.T) {
	fake := &fakeLiteratureAdmin{lit: storedLiterature}
	rec := doAs(t, deps{literatureAdmin: fake}, "ADMIN", http.MethodPatch, "/api/admin/literatures/3", `{"description":""}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("durum kodu: istenen 200, gelen %d (gövde: %s)", rec.Code, rec.Body)
	}
	p := fake.gotUpdate
	if fake.gotID != 3 || p.Name != nil || p.Slug != nil || p.Description == nil || *p.Description != "" {
		t.Errorf("servise giden: id %d, %+v (yalnız boş açıklama bekleniyordu)", fake.gotID, p)
	}
}

func updateLiteratureBadRequest(t *testing.T) {
	for name, call := range map[string][2]string{
		"boş gövde":   {"/api/admin/literatures/3", `{}`},
		"boş ad":      {"/api/admin/literatures/3", `{"name":" "}`},
		"kötü slug":   {"/api/admin/literatures/3", `{"slug":"A B"}`},
		"sayısız id":  {"/api/admin/literatures/abc", `{"name":"Ad"}`},
		"negatif id":  {"/api/admin/literatures/-1", `{"name":"Ad"}`},
		"fazla alan":  {"/api/admin/literatures/3", `{"name":"Ad","author_count":5}`},
		"bozuk gövde": {"/api/admin/literatures/3", `{"name":`},
	} {
		fake := &fakeLiteratureAdmin{lit: storedLiterature}
		rec := doAs(t, deps{literatureAdmin: fake}, "ADMIN", http.MethodPatch, call[0], call[1])
		if rec.Code != http.StatusBadRequest || fake.calls != 0 {
			t.Errorf("%s: istenen 400 ve servissiz, gelen %d (çağrı %d)", name, rec.Code, fake.calls)
		}
	}
}

// TestHandleAdminListLiteratures: yönetici listesi boş edebiyatları da taşır; sayım alanı yoktur.
func TestHandleAdminListLiteratures(t *testing.T) {
	fake := &fakeLiteratureAdmin{list: []db.Literature{storedLiterature, {ID: 4, Name: "Boş", Slug: "bos"}}}
	rec := doAs(t, deps{literatureAdmin: fake}, "ADMIN", http.MethodGet, "/api/admin/literatures", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("durum kodu: istenen 200, gelen %d (gövde: %s)", rec.Code, rec.Body)
	}
	var body struct {
		Items []map[string]json.RawMessage `json:"items"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || len(body.Items) != 2 {
		t.Fatalf("iki edebiyat bekleniyordu: %v %s", err, rec.Body)
	}
	checkContract(t, body.Items[0], adminLiteratureFields)

	empty := doAs(t, deps{literatureAdmin: &fakeLiteratureAdmin{}}, "ADMIN", http.MethodGet, "/api/admin/literatures", "")
	if strings.TrimSpace(empty.Body.String()) != `{"items":[]}` {
		t.Errorf("boş liste items [] olmalı: %s", empty.Body)
	}
	failed := doAs(t, deps{literatureAdmin: &fakeLiteratureAdmin{err: errors.New("x")}}, "ADMIN", http.MethodGet, "/api/admin/literatures", "")
	if failed.Code != http.StatusInternalServerError {
		t.Errorf("servis hatası: istenen 500, gelen %d", failed.Code)
	}
}

// TestUpdateAuthorLiterature: PATCH /api/admin/authors/{id} gövdesinde literature_id üç durumludur:
// yok = dokunma, null = edebiyatsız, sayı = o edebiyat.
func TestUpdateAuthorLiterature(t *testing.T) {
	lit := int64(3)
	stored := db.Author{ID: 9, Name: "Lev Tolstoy", Slug: "lev-tolstoy", LiteratureID: &lit}

	t.Run("alan yok → edebiyata dokunulmaz", func(t *testing.T) { authorLiteratureUntouched(t, stored) })
	t.Run("null → edebiyat kaldırılır (tek alan olarak da geçerli)", func(t *testing.T) { authorLiteratureCleared(t, stored) })
	t.Run("sayı → o edebiyat atanır; cevapta literature_id", func(t *testing.T) { authorLiteratureAssigned(t, stored) })
	t.Run("geçersiz değer → 400, servis çağrılmaz", func(t *testing.T) { authorLiteratureBadValue(t, stored) })
	t.Run("olmayan edebiyat → 400 validation_error", func(t *testing.T) { authorLiteratureUnknown(t) })
	t.Run("yazar açarken literature_id verilemez → 400", func(t *testing.T) { authorLiteratureOnCreate(t, stored) })
}

func authorLiteratureUntouched(t *testing.T, stored db.Author) {
	fake := &fakeAuthorAdmin{author: stored}
	rec := doAs(t, deps{authorAdmin: fake}, "ADMIN", http.MethodPatch, "/api/admin/authors/9", `{"bio":"Rus yazar."}`)
	if rec.Code != http.StatusOK || fake.gotUpdate.SetLiterature || fake.gotUpdate.LiteratureID != nil {
		t.Errorf("istenen 200 ve SetLiterature=false, gelen %d %+v", rec.Code, fake.gotUpdate)
	}
}

func authorLiteratureCleared(t *testing.T, stored db.Author) {
	fake := &fakeAuthorAdmin{author: stored}
	rec := doAs(t, deps{authorAdmin: fake}, "ADMIN", http.MethodPatch, "/api/admin/authors/9", `{"literature_id":null}`)
	if rec.Code != http.StatusOK || !fake.gotUpdate.SetLiterature || fake.gotUpdate.LiteratureID != nil {
		t.Errorf("istenen 200, SetLiterature=true ve nil; gelen %d %+v", rec.Code, fake.gotUpdate)
	}
}

func authorLiteratureAssigned(t *testing.T, stored db.Author) {
	fake := &fakeAuthorAdmin{author: stored}
	rec := doAs(t, deps{authorAdmin: fake}, "ADMIN", http.MethodPatch, "/api/admin/authors/9", `{"literature_id":3}`)
	p := fake.gotUpdate
	if rec.Code != http.StatusOK || !p.SetLiterature || p.LiteratureID == nil || *p.LiteratureID != 3 || p.Name != nil || p.Bio != nil {
		t.Fatalf("istenen 200 ve yalnız edebiyat 3; gelen %d %+v", rec.Code, p)
	}
	var body map[string]json.RawMessage
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	checkContract(t, body, adminAuthorFields)
	if string(body["literature_id"]) != "3" {
		t.Errorf("cevapta literature_id 3 olmalı: %s", rec.Body)
	}
}

func authorLiteratureBadValue(t *testing.T, stored db.Author) {
	for _, body := range []string{`{"literature_id":0}`, `{"literature_id":-2}`, `{"literature_id":"3"}`, `{"literature_id":1.5}`, `{"literature_id":{}}`} {
		fake := &fakeAuthorAdmin{author: stored}
		rec := doAs(t, deps{authorAdmin: fake}, "ADMIN", http.MethodPatch, "/api/admin/authors/9", body)
		if rec.Code != http.StatusBadRequest || fake.calls != 0 {
			t.Errorf("%s: istenen 400 ve servissiz, gelen %d (çağrı %d)", body, rec.Code, fake.calls)
		}
	}
}

func authorLiteratureUnknown(t *testing.T) {
	rec := doAs(t, deps{authorAdmin: &fakeAuthorAdmin{err: authors.ErrUnknownLiterature}}, "ADMIN", http.MethodPatch, "/api/admin/authors/9", `{"literature_id":999}`)
	if rec.Code != http.StatusBadRequest || errorCode(t, rec) != "validation_error" {
		t.Errorf("istenen 400 validation_error, gelen %d %s", rec.Code, rec.Body)
	}
}

func authorLiteratureOnCreate(t *testing.T, stored db.Author) {
	for _, body := range []string{`{"name":"Ad","literature_id":3}`, `{"name":"Ad","literature_id":null}`} {
		fake := &fakeAuthorAdmin{author: stored}
		rec := doAs(t, deps{authorAdmin: fake}, "ADMIN", http.MethodPost, "/api/admin/authors", body)
		if rec.Code != http.StatusBadRequest || fake.calls != 0 {
			t.Errorf("%s: istenen 400 ve servissiz, gelen %d (çağrı %d)", body, rec.Code, fake.calls)
		}
	}
}
