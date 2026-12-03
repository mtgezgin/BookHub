package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/mtgezgin/bookhub/backend/internal/db"
	"github.com/mtgezgin/bookhub/backend/internal/literatures"
)

// literatureAdmin, edebiyat kayıtlarının yönetici uçlarının ihtiyacı kadar; *literatures.Service sağlar.
type literatureAdmin interface {
	Create(ctx context.Context, actorID int64, p literatures.CreateParams) (db.Literature, error)
	Update(ctx context.Context, actorID, id int64, p literatures.UpdateParams) (db.Literature, error)
	All(ctx context.Context) ([]db.Literature, error)
}

// maxLiteratureDescriptionLen: edebiyat açıklaması kısa bir tanıtımdır.
const maxLiteratureDescriptionLen = 2000

// adminLiteratureResponse, yöneticinin gördüğü edebiyat: sayılar yok (boş edebiyat da döner).
type adminLiteratureResponse struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Slug        string `json:"slug"`
	Description string `json:"description"`
}

func toAdminLiteratureResponse(l db.Literature) adminLiteratureResponse {
	return adminLiteratureResponse{ID: l.ID, Name: l.Name, Slug: l.Slug, Description: l.Description}
}

// literatureRequest, edebiyat açma (POST) ve kısmi güncelleme (PATCH) gövdesi; nil = gönderilmedi.
type literatureRequest struct {
	Name        *string `json:"name"`
	Slug        *string `json:"slug"`
	Description *string `json:"description"`
}

func (req *literatureRequest) normalize() {
	trimPtr(req.Name)
	trimPtr(req.Slug)
	trimPtr(req.Description)
}

func (req literatureRequest) validateFields(v *validator) {
	if req.Name != nil {
		v.required("name", *req.Name)
		v.maxLen("name", *req.Name, maxNameLen)
		v.text("name", *req.Name)
	}
	if req.Slug != nil {
		checkSlug(v, *req.Slug)
	}
	if req.Description != nil {
		v.maxLen("description", *req.Description, maxLiteratureDescriptionLen)
		v.text("description", *req.Description)
	}
}

// optionalID, JSON'da üç durumu ayırır: alan yok (Set=false), null (Set=true, Value=nil), sayı
// (Set=true, Value=&n). PATCH'te "dokunma", "kaldır" ve "ata" ayrı şeylerdir; düz *int64 ilk ikisini
// ayıramaz.
type optionalID struct {
	Set   bool
	Value *int64
}

func (o *optionalID) UnmarshalJSON(data []byte) error {
	o.Set = true
	return json.Unmarshal(data, &o.Value)
}

func writeLiteratureWriteError(w http.ResponseWriter, op string, err error) {
	switch {
	case errors.Is(err, literatures.ErrNotFound):
		writeError(w, http.StatusNotFound, "not_found", "edebiyat bulunamadı")
	case errors.Is(err, literatures.ErrNameTaken):
		writeError(w, http.StatusConflict, "literature_exists", "bu adla bir edebiyat zaten var")
	case errors.Is(err, literatures.ErrDuplicateSlug):
		writeError(w, http.StatusConflict, "slug_conflict", "bu edebiyat adresi zaten kullanılıyor")
	case errors.Is(err, literatures.ErrInvalidName):
		writeError(w, http.StatusBadRequest, "validation_error", "edebiyat adı boş olamaz")
	default:
		writeInternalError(w, op, err)
	}
}

// handleAdminListLiteratures, GET /api/admin/literatures — bütün edebiyatlar (boş olanlar da), ada göre.
// Yazarı edebiyata bağlarken seçim listesi.
func handleAdminListLiteratures(svc literatureAdmin) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		list, err := svc.All(r.Context())
		if err != nil {
			writeInternalError(w, "ListAllLiteratures", err)
			return
		}
		items := make([]adminLiteratureResponse, 0, len(list))
		for _, l := range list {
			items = append(items, toAdminLiteratureResponse(l))
		}
		writeJSON(w, http.StatusOK, map[string][]adminLiteratureResponse{"items": items})
	}
}

// handleCreateLiterature, POST /api/admin/literatures {"name", "slug"?, "description"?} → 201. Slug
// verilmezse addan türetilir; ad ya da adres doluysa 409.
func handleCreateLiterature(svc literatureAdmin) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		actor, ok := actorFrom(w, r)
		if !ok {
			return
		}
		var req literatureRequest
		if err := readJSON(w, r, &req); err != nil {
			writeRequestError(w, err)
			return
		}
		req.normalize()
		var v validator
		if req.Name == nil {
			v.add("name zorunlu")
		}
		req.validateFields(&v)
		if err := v.err(); err != nil {
			writeRequestError(w, err)
			return
		}
		p := literatures.CreateParams{Name: *req.Name}
		if req.Slug != nil {
			p.Slug = *req.Slug
		}
		if req.Description != nil {
			p.Description = *req.Description
		}
		l, err := svc.Create(r.Context(), actor, p)
		if err != nil {
			writeLiteratureWriteError(w, "CreateLiterature", err)
			return
		}
		writeJSON(w, http.StatusCreated, toAdminLiteratureResponse(l))
	}
}

// handleUpdateLiterature, PATCH /api/admin/literatures/{id}.
func handleUpdateLiterature(svc literatureAdmin) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		actor, id, ok := actorAndID(w, r)
		if !ok {
			return
		}
		var req literatureRequest
		if err := readJSON(w, r, &req); err != nil {
			writeRequestError(w, err)
			return
		}
		req.normalize()
		var v validator
		if req.Name == nil && req.Slug == nil && req.Description == nil {
			v.add("en az bir alan gönderilmeli")
		}
		req.validateFields(&v)
		if err := v.err(); err != nil {
			writeRequestError(w, err)
			return
		}
		l, err := svc.Update(r.Context(), actor, id, literatures.UpdateParams{Name: req.Name, Slug: req.Slug, Description: req.Description})
		if err != nil {
			writeLiteratureWriteError(w, "UpdateLiterature", err)
			return
		}
		writeJSON(w, http.StatusOK, toAdminLiteratureResponse(l))
	}
}
