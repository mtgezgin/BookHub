package main

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/mtgezgin/bookhub/backend/internal/authors"
	"github.com/mtgezgin/bookhub/backend/internal/db"
)

// authorAdmin, yazar kayıtlarının yönetici uçlarının ihtiyacı kadar; *authors.Service sağlar.
type authorAdmin interface {
	Create(ctx context.Context, actorID int64, p authors.CreateParams) (db.Author, error)
	Update(ctx context.Context, actorID, authorID int64, p authors.UpdateParams) (db.Author, error)
	Search(ctx context.Context, query string, limit int32) ([]authors.Ref, error)
}

const (
	maxAuthorBioLen = 2000
	// authorSearchLimit: yönetici aramasının döndürdüğü en çok yazar (seçim listesi; sayfalama yok).
	authorSearchLimit = 20
)

// adminAuthorResponse, yöneticinin gördüğü yazar. Herkese açık authorResponse'tan farkı: kitap
// sayısı yok (yayında kitabı olmayan yazar da döner) ve zaman damgaları yok (ekran kullanmıyor).
// literature_id (Faz 19B): yazarın edebiyatı; yoksa null.
type adminAuthorResponse struct {
	ID           int64  `json:"id"`
	Name         string `json:"name"`
	Slug         string `json:"slug"`
	Bio          string `json:"bio"`
	LiteratureID *int64 `json:"literature_id"`
}

func toAdminAuthorResponse(a db.Author) adminAuthorResponse {
	return adminAuthorResponse{ID: a.ID, Name: a.Name, Slug: a.Slug, Bio: a.Bio, LiteratureID: a.LiteratureID}
}

// authorRequest, yazar açma (POST) ve kısmi güncelleme (PATCH) gövdesi. Pointer alanlar "gönderilmedi"
// ile "boş gönderildi"yi ayırır (genreRequest'teki desen).
//
// literature_id yalnız PATCH'te anlamlıdır ve üç durumludur (optionalID): yok = dokunma, null =
// edebiyatsız, sayı = o edebiyat.
type authorRequest struct {
	Name         *string    `json:"name"`
	Slug         *string    `json:"slug"`
	Bio          *string    `json:"bio"`
	LiteratureID optionalID `json:"literature_id"`
}

func (req *authorRequest) normalize() {
	trimPtr(req.Name)
	trimPtr(req.Slug)
	trimPtr(req.Bio)
}

// validateFields, gönderilen alanları denetler. Adın virgül içermemesi burada da söylenir (anlaşılır
// mesaj için); kuralın sahibi authors.ValidName'dir.
func (req authorRequest) validateFields(v *validator) {
	if req.Name != nil {
		v.required("name", *req.Name)
		v.maxLen("name", *req.Name, maxAuthorLen)
		v.text("name", *req.Name)
		v.check(*req.Name == "" || authors.ValidName(*req.Name), "name virgül içeremez ve en az bir harf ya da rakam içermeli (ortak yazarlar ayrı kayıtlardır)")
	}
	if req.Slug != nil {
		checkSlug(v, *req.Slug)
	}
	if req.Bio != nil {
		v.maxLen("bio", *req.Bio, maxAuthorBioLen)
		v.text("bio", *req.Bio)
	}
	if req.LiteratureID.Value != nil {
		v.check(*req.LiteratureID.Value >= 1, "literature_id pozitif bir id ya da null olmalı")
	}
}

// writeAuthorWriteError, yazar yazımlarının hata haritası.
func writeAuthorWriteError(w http.ResponseWriter, op string, err error) {
	switch {
	case errors.Is(err, authors.ErrNotFound):
		writeError(w, http.StatusNotFound, "not_found", "yazar bulunamadı")
	case errors.Is(err, authors.ErrNameTaken):
		writeError(w, http.StatusConflict, "author_exists", "bu adla bir yazar zaten var")
	case errors.Is(err, authors.ErrDuplicateSlug):
		writeError(w, http.StatusConflict, "slug_conflict", "bu yazar adresi zaten kullanılıyor")
	case errors.Is(err, authors.ErrInvalidName):
		writeError(w, http.StatusBadRequest, "validation_error", "yazar adı boş olamaz ve virgül içeremez")
	case errors.Is(err, authors.ErrUnknownLiterature):
		writeError(w, http.StatusBadRequest, "validation_error", "literature_id: böyle bir edebiyat yok")
	default:
		writeInternalError(w, op, err)
	}
}

// handleCreateAuthor, POST /api/admin/authors {"name", "slug"?, "bio"?} → 201. Slug verilmezse addan
// türetilir ve doluysa numaralanır; verilirse çakışma 409 slug_conflict.
func handleCreateAuthor(svc authorAdmin) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		actor, ok := actorFrom(w, r)
		if !ok {
			return
		}
		var req authorRequest
		if err := readJSON(w, r, &req); err != nil {
			writeRequestError(w, err)
			return
		}
		req.normalize()
		var v validator
		if req.Name == nil {
			v.add("name zorunlu")
		}
		v.check(!req.LiteratureID.Set, "literature_id yazar açılırken verilemez; yazarı açtıktan sonra PATCH ile ata")
		req.validateFields(&v)
		if err := v.err(); err != nil {
			writeRequestError(w, err)
			return
		}
		p := authors.CreateParams{Name: *req.Name}
		if req.Slug != nil {
			p.Slug = *req.Slug
		}
		if req.Bio != nil {
			p.Bio = *req.Bio
		}
		a, err := svc.Create(r.Context(), actor, p)
		if err != nil {
			writeAuthorWriteError(w, "CreateAuthor", err)
			return
		}
		writeJSON(w, http.StatusCreated, toAdminAuthorResponse(a))
	}
}

// handleUpdateAuthor, PATCH /api/admin/authors/{id}. Ad değişince eski yazım yazarda kalır ve
// kitaplarının yazar metni yenilenir (authors.Service.Update).
func handleUpdateAuthor(svc authorAdmin) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		actor, id, ok := actorAndID(w, r)
		if !ok {
			return
		}
		var req authorRequest
		if err := readJSON(w, r, &req); err != nil {
			writeRequestError(w, err)
			return
		}
		req.normalize()
		var v validator
		if req.Name == nil && req.Slug == nil && req.Bio == nil && !req.LiteratureID.Set {
			v.add("en az bir alan gönderilmeli")
		}
		req.validateFields(&v)
		if err := v.err(); err != nil {
			writeRequestError(w, err)
			return
		}
		a, err := svc.Update(r.Context(), actor, id, authors.UpdateParams{
			Name: req.Name, Slug: req.Slug, Bio: req.Bio,
			SetLiterature: req.LiteratureID.Set, LiteratureID: req.LiteratureID.Value,
		})
		if err != nil {
			writeAuthorWriteError(w, "UpdateAuthor", err)
			return
		}
		writeJSON(w, http.StatusOK, toAdminAuthorResponse(a))
	}
}

// handleAdminSearchAuthors, GET /api/admin/authors?q= — moderasyonda "var olan yazarı seç" listesi.
// En çok authorSearchLimit yazar; q boşsa ada göre ilk yazarlar.
func handleAdminSearchAuthors(svc authorAdmin) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		q := strings.TrimSpace(r.URL.Query().Get("q"))
		var v validator
		v.maxLen("q", q, maxQueryLen)
		v.text("q", q)
		if err := v.err(); err != nil {
			writeRequestError(w, err)
			return
		}
		list, err := svc.Search(r.Context(), q, authorSearchLimit)
		if err != nil {
			writeInternalError(w, "SearchAuthors", err)
			return
		}
		items := make([]authorRef, 0, len(list))
		for _, a := range list {
			items = append(items, authorRef{ID: a.ID, Name: a.Name, Slug: a.Slug})
		}
		writeJSON(w, http.StatusOK, map[string][]authorRef{"items": items})
	}
}

// maxAuthorsPerBook: bir kitaba bağlanabilecek en çok yazar (derleme kitaplar için bile bol).
const maxAuthorsPerBook = 20

// setAuthorsRequest, PUT /api/admin/books/{id}/authors gövdesi: kitabın YENİ yazar listesi, kapak
// sırasıyla. Boş liste kabul edilmez: yazarsız kitap yayına giremez.
type setAuthorsRequest struct {
	AuthorIDs []int64 `json:"author_ids"`
}

// handleSetBookAuthors, kitabın yazarlarını yöneticinin seçtiği kayıtlarla değiştirir ve kitabın
// yönetici görünümünü döner.
func handleSetBookAuthors(svc moderationService, store bookStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		actor, id, ok := actorAndID(w, r)
		if !ok {
			return
		}
		var req setAuthorsRequest
		if err := readJSON(w, r, &req); err != nil {
			writeRequestError(w, err)
			return
		}
		var v validator
		v.check(len(req.AuthorIDs) >= 1, "author_ids en az bir yazar içermeli")
		v.check(len(req.AuthorIDs) <= maxAuthorsPerBook, "en fazla %d yazar bağlanabilir", maxAuthorsPerBook)
		for _, aid := range req.AuthorIDs {
			if aid < 1 {
				v.add("author_ids yalnızca pozitif id içerebilir")
				break
			}
		}
		if err := v.err(); err != nil {
			writeRequestError(w, err)
			return
		}
		b, err := svc.SetAuthors(r.Context(), actor, id, req.AuthorIDs)
		if err != nil {
			writeBookWriteError(w, "SetBookAuthors", err)
			return
		}
		writeAdminBook(w, r, store, svc, b)
	}
}
