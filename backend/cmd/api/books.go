package main

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/mtgezgin/bookhub/backend/internal/books"
	"github.com/mtgezgin/bookhub/backend/internal/db"
	"github.com/mtgezgin/bookhub/backend/internal/ratings"
	"github.com/mtgezgin/bookhub/backend/internal/slug"
)

// bookStore, kitap handler'larının repository'den ihtiyaç duyduğu davranışlar.
// Interface TÜKETEN tarafta tanımlı (GO_CONVENTIONS §3): *books.Repository bunu
// "implements" demeden sağlar (yapısal tipleme); testlerde sahte takılabilir.
// Adı "Getter" değil "Store": tür bağlama (SetGenres) gibi yazma da içeriyor — Go'da
// "-er" soneki tek metotlu interface konvansiyonudur. Kitap OLUŞTURMA/moderasyon ise
// Faz 4'ten beri moderationService'te (her yazım bir denetim kaydıyla birlikte).
type bookStore interface {
	Get(ctx context.Context, id int64) (db.BookView, error)
	List(ctx context.Context, f books.ListFilter) ([]db.BookView, int64, error)
	Search(ctx context.Context, f books.ListFilter) ([]books.SearchHit, int64, error)
	GenresForBook(ctx context.Context, bookID int64) ([]db.Genre, error)
	GenresForBooks(ctx context.Context, bookIDs []int64) (map[int64][]db.Genre, error)
	SetGenres(ctx context.Context, bookID int64, genreIDs []int64) error
	Editions(ctx context.Context, bookID int64) ([]db.Edition, error)
	Authors(ctx context.Context, bookID int64) ([]books.AuthorRef, error)
}

// bookResponse, kitabın HERKESE AÇIK temsili (response DTO).
//
// db.BookView'u doğrudan serileştirmiyoruz: o struct sqlc'nin görünümden (Faz 16'ya kadar tablodan) ürettiği şeydir ve
// şemaya eklenen her kolon (ör. Faz 4'ün moderasyon notu) kimse karar vermeden public
// API'ye sızardı. createBookRequest'in giriş tarafında yaptığını bu, çıkış tarafında yapar:
// istemciye ne gideceğine BİZ karar veririz. `status` bilerek yok — public uçlar zaten
// yalnızca APPROVED döndürür, alan bilgi taşımaz.
type bookResponse struct {
	ID              int64           `json:"id"`
	Title           string          `json:"title"`
	Slug            string          `json:"slug"`
	Author          string          `json:"author"`
	Description     string          `json:"description"`
	CoverURL        string          `json:"cover_url"`
	PublicationYear *int32          `json:"publication_year"`
	PageCount       *int32          `json:"page_count"`
	Language        string          `json:"language"`
	Genres          []genreResponse `json:"genres"`
	AverageRating   *float64        `json:"average_rating"` // null = henüz puan yok
	RatingCount     int32           `json:"rating_count"`
	CreatedAt       time.Time       `json:"created_at"`
	UpdatedAt       time.Time       `json:"updated_at"`
}

// toBookResponse, kitabı türleriyle birlikte DTO'ya çevirir. Türsüz kitapta bile
// genres "[]" olur (null değil) — istemci her zaman diziyle çalışsın.
func toBookResponse(b db.BookView, genreList []db.Genre) bookResponse {
	return bookResponse{
		ID:              b.ID,
		Title:           b.Title,
		Slug:            b.Slug,
		Author:          b.Author,
		Description:     b.Description,
		CoverURL:        b.CoverUrl,
		PublicationYear: b.PublicationYear,
		PageCount:       b.PageCount,
		Language:        b.Language,
		Genres:          toGenreResponses(genreList),
		AverageRating:   b.AverageRating,
		RatingCount:     b.RatingCount,
		CreatedAt:       b.CreatedAt,
		UpdatedAt:       b.UpdatedAt,
	}
}

func toGenreResponses(list []db.Genre) []genreResponse {
	out := make([]genreResponse, 0, len(list))
	for _, g := range list {
		out = append(out, toGenreResponse(g))
	}
	return out
}

// handleGetBook, GET /api/books/{id} handler'ını ÜRETİR (closure ile DI):
// repository dışarıdan gelir, handler onu kapanışında (closure) taşır.
func handleGetBook(store bookStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// 1) URL'deki {id}'yi al ve doğrula. Kullanıcı girdisi = güvenilmez veri;
		//    sayı değilse/pozitif değilse sorguya hiç gitmeden 400 dön.
		id, ok := parseID(w, r)
		if !ok {
			return
		}

		// 2) Repository'den çek — r.Context() İLETİLİR: istemci bağlantıyı
		//    keserse sorgu da iptal olur.
		book, err := store.Get(r.Context(), id)

		// 3) Hata HARİTALAMA: domain hatası → HTTP dili. Sıra önemli:
		//    önce bilinen (beklenen) durumlar, en sonda bilinmeyenler.
		switch {
		case errors.Is(err, books.ErrNotFound):
			writeError(w, http.StatusNotFound, "not_found", "kitap bulunamadı")
			return
		case err != nil:
			writeInternalError(w, "GetBook", err)
			return
		}

		// 4) Türleri ikinci bir sorguyla ekle (çoka-çok: ara tablo üzerinden JOIN).
		genreList, err := store.GenresForBook(r.Context(), book.ID)
		if err != nil {
			writeInternalError(w, "GenresForBook", err)
			return
		}
		// 5) Baskılar (Faz 16) yalnız detayda: liste uçları şişmesin.
		eds, err := store.Editions(r.Context(), book.ID)
		if err != nil {
			writeInternalError(w, "Editions", err)
			return
		}
		// 6) Yazar kayıtları (Faz 19A) yalnız detayda: kartlarda yazar adı bağlantı değildir.
		authorList, err := store.Authors(r.Context(), book.ID)
		if err != nil {
			writeInternalError(w, "Authors", err)
			return
		}
		writeJSON(w, http.StatusOK, bookDetailResponse{
			bookResponse: toBookResponse(book, genreList), Editions: toEditionResponses(eds), Authors: toAuthorRefs(authorList),
		})
	}
}

// Sayfalama sınırları: limit tavanı tek istekte çekilebilecek veriyi sınırlar; offset
// tavanı ise pahalı derin taramayı (OFFSET 1.000.000 = milyon satır okuyup atmak) keser.
const (
	defaultPageLimit = 20
	maxPageLimit     = 100
	maxPageOffset    = 10_000
	maxQueryLen      = 100
)

// bookPage, sayfalanmış liste cevabı. Düz dizi yerine zarf: istemci toplam sonuç sayısını
// ve hangi dilimi gördüğünü bilir ("57 sonuçtan 1-20").
type bookPage struct {
	Items  []bookResponse `json:"items"`
	Total  int64          `json:"total"`
	Limit  int32          `json:"limit"`
	Offset int32          `json:"offset"`
}

// parseListFilter, ?genre=&q=&sort=&limit=&offset= parametrelerini doğrulayıp filtreye çevirir.
// minVotes: ağırlıklı puandaki m (config'ten); yalnız ?sort=rating'te kullanılır.
//
// sort: verilmezse varsayılan (aramasız en yeni, aramada ilgi sırası). newest ve rating her iki
// durumda da geçerlidir; relevance yalnız aramada anlam taşır, aramasız istekte varsayılana düşer
// (adres çubuğunda kalmış bir ?sort=relevance 400 üretmesin).
func parseListFilter(r *http.Request, minVotes int64) (books.ListFilter, error) {
	q := r.URL.Query()
	f := books.ListFilter{
		Genre: strings.TrimSpace(q.Get("genre")),
		Query: strings.TrimSpace(q.Get("q")),
	}

	var v validator
	v.match("genre", f.Genre, slugPattern, "tür slug'ı; ör. bilim-kurgu")
	v.maxLen("q", f.Query, maxQueryLen)
	v.text("q", f.Query)
	switch sort := q.Get("sort"); sort {
	case "":
	case "newest":
		if f.Query != "" {
			f.Sort = books.SortNewest
		}
	case "relevance":
	case "rating":
		f.Sort, f.MinVotes, f.ColdStart = books.SortRating, float64(minVotes), ratings.ColdStartMean
	default:
		v.check(false, "sort yalnız relevance, newest ya da rating olabilir")
	}
	f.Limit, f.Offset = parsePage(q, &v)
	return f, v.err()
}

// parsePage, ?limit=&offset= okur (varsayılan: 20, 0). Public liste ve admin listesi
// aynı kuralları kullansın diye tek yerde.
func parsePage(q url.Values, v *validator) (limit, offset int32) {
	limit = defaultPageLimit
	if raw := q.Get("limit"); raw != "" {
		n, err := strconv.Atoi(raw)
		v.check(err == nil && n >= 1 && n <= maxPageLimit, "limit 1-%d arasında bir sayı olmalı", maxPageLimit)
		limit = int32(n)
	}
	if raw := q.Get("offset"); raw != "" {
		n, err := strconv.Atoi(raw)
		v.check(err == nil && n >= 0 && n <= maxPageOffset, "offset 0-%d arasında bir sayı olmalı", maxPageOffset)
		offset = int32(n)
	}
	return limit, offset
}

// handleListBooks, GET /api/books — onaylı kitapları sayfalı listeler ya da arar.
// Opsiyonel: ?genre=<slug> (türe göre), ?q=<metin> (arama), ?sort=relevance|newest|rating,
// ?limit=&offset=. Görünürlük sınırı (yalnızca APPROVED) SQL'de yaşıyor.
//
// ?q= varsa arama (Türkçe duyarlı, index'li; sayfa + toplam + türler tek sorgu), yoksa liste
// (liste + sayım + türler). İki yol aynı cevap biçimini üretir.
func handleListBooks(store bookStore, minVotes int64) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		filter, err := parseListFilter(r, minVotes)
		if err != nil {
			writeRequestError(w, err)
			return
		}
		// Sorgular isteğin İPTALİNDEN ayrılmış bir context'le çalışır (requestBudget ara katmanı).
		ctx := r.Context()

		var (
			items []bookResponse
			total int64
		)
		if filter.Query != "" {
			var hits []books.SearchHit
			hits, total, err = store.Search(ctx, filter)
			if err != nil {
				writeInternalError(w, "SearchBooks", err)
				return
			}
			// make(..., 0, n): sayfa BOŞ olsa bile JSON'da "null" değil "[]" çıkar.
			items = make([]bookResponse, 0, len(hits))
			for _, h := range hits {
				items = append(items, toBookResponse(h.Book, h.Genres))
			}
		} else {
			var list []db.BookView
			list, total, err = store.List(ctx, filter)
			if err != nil {
				writeInternalError(w, "ListBooks", err)
				return
			}
			// Türleri TOPLU yükle: tek sorgu, kitap sayısından bağımsız (N+1'den kaçınma).
			ids := make([]int64, 0, len(list))
			for _, b := range list {
				ids = append(ids, b.ID)
			}
			genresByBook, err := store.GenresForBooks(ctx, ids)
			if err != nil {
				writeInternalError(w, "GenresForBooks", err)
				return
			}
			items = make([]bookResponse, 0, len(list))
			for _, b := range list {
				items = append(items, toBookResponse(b, genresByBook[b.ID]))
			}
		}

		// İstemci bu arada gittiyse (yeni harf, sayfadan ayrılma) yazacak kimse yok: gövde
		// kurulmaz, erişim loguna 499 düşer.
		if clientGone(r) {
			w.WriteHeader(statusClientClosedRequest)
			return
		}
		writeJSON(w, http.StatusOK, bookPage{Items: items, Total: total, Limit: filter.Limit, Offset: filter.Offset})
	}
}

// createBookRequest, kitap gövdesinin İSTEMCİDEN KABUL EDİLEN alanları: okurun önerisi
// (POST /api/books/suggestions) bunu doğrudan kullanır; yöneticinin eklemesi
// (adminCreateBookRequest) yazar metni yerine yazar kimlikleri alır.
//
// db.CreateBookParams'a doğrudan decode ETMİYORUZ: o struct'ta `Status` alanı var ve
// istemci `{"status":"APPROVED"}` yollayarak kendi kitabını yayına alabilirdi
// (MASS-ASSIGNMENT — canlı olarak gösterip kapattık). İki savunma hattı üst üste:
//  1. Bu struct'ta `status` alanının OLMAMASI — kabul edilen yüzeyi biz tanımlıyoruz.
//  2. readJSON'daki DisallowUnknownFields — tanımadığımız alan gelirse istek 400 olur.
type createBookRequest struct {
	Title           string `json:"title"`
	Slug            string `json:"slug"`
	Author          string `json:"author"`
	Description     string `json:"description"`
	CoverURL        string `json:"cover_url"`
	PublicationYear *int32 `json:"publication_year"`
	PageCount       *int32 `json:"page_count"`
	Language        string `json:"language"`
	// status YOK — bilerek. Statüyü sunucu belirler.
}

// defaultLanguage, language gönderilmediğinde kullanılır.
//
// NEDEN UYGULAMADA: migration'da `language ... DEFAULT 'tr'` var ama o DEFAULT devreye
// GİRMEZ — sqlc parametreyi her zaman açıkça yazdığı için boş string gider ve Postgres
// "değer verildi" sayar. Parametreli INSERT'te varsayılanı uygulama düşünmek zorunda.
const defaultLanguage = "tr"

// minPublicationYear, matbaanın icadı civarı — bundan eskisi veri hatasıdır.
const minPublicationYear = 1450

// normalize, gövdeyi temizler: boşluk kırpar, varsayılan dili uygular.
// Pointer receiver: alanları DEĞİŞTİRİYOR (config.validate() ile aynı desen).
func (req *createBookRequest) normalize() {
	req.Title = strings.TrimSpace(req.Title)
	req.Slug = strings.TrimSpace(req.Slug)
	req.Author = strings.TrimSpace(req.Author)
	req.Description = strings.TrimSpace(req.Description)
	req.CoverURL = strings.TrimSpace(req.CoverURL)
	req.Language = strings.TrimSpace(req.Language)
	if req.Language == "" {
		req.Language = defaultLanguage
	}
	// Slug gönderilmediyse başlıktan türet: kullanıcıdan (öneri formunda) URL kimliği
	// uydurmasını beklemek kötü deneyim. Türetilen slug da aynı doğrulamadan geçer.
	if req.Slug == "" {
		// Türetilen slug kesilir: 300 karakterlik geçerli bir başlık, istemcinin hiç
		// göndermediği bir alan yüzünden "slug çok uzun" hatası almamalı.
		req.Slug = slug.Truncate(slug.Make(req.Title), maxSlugLen)
	}
}

// validate, normalize edilmiş gövdeyi denetler; TÜM problemleri tek hatada toplar.
func (req createBookRequest) validate() error {
	var v validator
	req.checkFields(&v)
	checkAuthor(&v, req.Author)
	return v.err()
}

// checkFields: yazar dışındaki alanların kuralları (öneri ve yönetici eklemesi ortak).
func (req createBookRequest) checkFields(v *validator) {
	checkTitle(v, req.Title)
	checkSlug(v, req.Slug) // title'dan türetilemediyse (ör. yalnız emoji) boş kalır
	checkDescription(v, req.Description)
	checkCoverURL(v, req.CoverURL)
	checkLanguage(v, req.Language)
	checkPublicationYear(v, req.PublicationYear)
	checkPageCount(v, req.PageCount)
}

// toParams, doğrulanmış gövdeyi sorgu parametrelerine ELLE eşler. Angarya gibi görünür
// ama asıl korumadır: yeni bir DB kolonu otomatik olarak istemciye AÇILMAZ, buraya
// bilinçli bir satır eklemek gerekir. Status/SubmittedBy BİLEREK boş: onları servis
// belirler (admin → APPROVED, öneri → PENDING). Kapak ve sayfa sayısı varsayılan baskıya
// gider (Faz 16); dil hem esere hem baskıya yazılır.
func (req createBookRequest) toParams() books.CreateParams {
	return books.CreateParams{
		CreateBookParams: db.CreateBookParams{
			Title:           req.Title,
			Slug:            req.Slug,
			Author:          req.Author,
			Description:     req.Description,
			PublicationYear: req.PublicationYear,
			Language:        req.Language,
		},
		CoverURL:  req.CoverURL,
		PageCount: req.PageCount,
	}
}

// Kitap alanlarının kuralları — create (tüm alanlar) ve PATCH (yalnız gönderilenler)
// AYNI fonksiyonları çağırır: iki uçta kuralların ayrışması (biri 300, öteki 500
// karakter) böyle imkânsız olur.
func checkTitle(v *validator, s string) {
	v.required("title", s)
	v.maxLen("title", s, maxTitleLen)
}

func checkSlug(v *validator, s string) {
	v.required("slug", s)
	v.maxLen("slug", s, maxSlugLen)
	v.match("slug", s, slugPattern, "küçük harf, rakam ve tek tire; ör. clean-code")
}

func checkAuthor(v *validator, s string) {
	v.required("author", s)
	v.maxLen("author", s, maxAuthorLen)
}

func checkDescription(v *validator, s string) { v.maxLen("description", s, maxDescriptionLen) }

func checkCoverURL(v *validator, s string) {
	v.maxLen("cover_url", s, maxURLLen)
	v.httpURL("cover_url", s)
}

func checkLanguage(v *validator, s string) {
	v.required("language", s)
	v.match("language", s, languagePattern, "ör. tr, en, en-US")
}

// Opsiyonel sayılar: nil = "bilinmiyor" (geçerli), ama VERİLDİYSE anlamlı olmalı.
// Pointer kullanmamızın sebebi tam bu ayrım — 0 ile "gönderilmedi" ayrı şeyler.
func checkPublicationYear(v *validator, y *int32) {
	if y == nil {
		return
	}
	maxYear := int32(time.Now().Year() + 1) // gelecek yıl = ön sipariş, makul
	v.check(*y >= minPublicationYear && *y <= maxYear,
		"publication_year %d-%d aralığında olmalı", minPublicationYear, maxYear)
}

func checkPageCount(v *validator, n *int32) {
	if n != nil {
		v.check(*n >= 1, "page_count pozitif olmalı")
	}
}

// readBookRequest, öneri ucunun gövde okuma + doğrulama adımı.
func readBookRequest(w http.ResponseWriter, r *http.Request) (createBookRequest, bool) {
	return readBody[createBookRequest](w, r)
}

// adminCreateBookRequest, POST /api/admin/books gövdesi (Faz 19C): öneri gövdesinin alanları, ama
// yazar METNİ yerine yazar KİMLİKLERİ (kapak sırasıyla). `author` alanı yok: gönderen istek 400 alır
// (readJSON bilinmeyen alanı reddeder). Yönetici var olan yazar kayıtlarını seçer; olmayan yazarı
// önce POST /api/admin/authors ile açar. Kitabın yazar metni kayıtlardan üretilir.
type adminCreateBookRequest struct {
	Title           string  `json:"title"`
	Slug            string  `json:"slug"`
	AuthorIDs       []int64 `json:"author_ids"`
	Description     string  `json:"description"`
	CoverURL        string  `json:"cover_url"`
	PublicationYear *int32  `json:"publication_year"`
	PageCount       *int32  `json:"page_count"`
	Language        string  `json:"language"`
}

// book, yazar dışındaki alanları öneri gövdesine taşır: kırpma, varsayılan dil, slug türetme ve
// alan kuralları tek yerde (createBookRequest) kalır.
func (req adminCreateBookRequest) book() createBookRequest {
	return createBookRequest{
		Title: req.Title, Slug: req.Slug, Description: req.Description, CoverURL: req.CoverURL,
		PublicationYear: req.PublicationYear, PageCount: req.PageCount, Language: req.Language,
	}
}

func (req *adminCreateBookRequest) normalize() {
	b := req.book()
	b.normalize()
	req.Title, req.Slug, req.Description, req.CoverURL, req.Language = b.Title, b.Slug, b.Description, b.CoverURL, b.Language
}

func (req adminCreateBookRequest) validate() error {
	var v validator
	b := req.book()
	b.checkFields(&v)
	checkAuthorIDs(&v, req.AuthorIDs)
	return v.err()
}

func (req adminCreateBookRequest) toParams() books.CreateParams { return req.book().toParams() }

// checkAuthorIDs: kitabın yazar listesi (ekleme ve PUT …/authors). Boş liste kabul edilmez:
// yazarsız kitap yayına giremez.
func checkAuthorIDs(v *validator, ids []int64) {
	v.check(len(ids) >= 1, "author_ids en az bir yazar içermeli")
	v.check(len(ids) <= maxAuthorsPerBook, "en fazla %d yazar bağlanabilir", maxAuthorsPerBook)
	for _, id := range ids {
		if id < 1 {
			v.add("author_ids yalnızca pozitif id içerebilir")
			break
		}
	}
}

// handleCreateBook, POST /api/admin/books — admin doğrudan (onaylı) kitap ekler.
// Rota /api/admin altında: yetkilendirme middleware olarak routing tablosunda durur,
// handler gövdesinde "if user.IsAdmin" olarak DEĞİL.
func handleCreateBook(svc moderationService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		actor, ok := actorFrom(w, r)
		if !ok {
			return
		}
		req, ok := readBody[adminCreateBookRequest](w, r)
		if !ok {
			return
		}

		// Statüyü (APPROVED) ve ekleyeni SERVİS belirler; kitap, yazar bağları ve denetim satırı aynı tx.
		book, err := svc.CreateApproved(r.Context(), actor, req.toParams(), req.AuthorIDs)
		if err != nil {
			writeBookWriteError(w, "CreateBook", err)
			return
		}
		// 201 Created: "istek işlendi VE yeni bir kaynak doğdu".
		writeJSON(w, http.StatusCreated, toBookResponse(book, nil))
	}
}

// setGenresRequest, PUT /api/admin/books/{id}/genres gövdesi. Replace semantiği:
// verilen liste kitabın YENİ tür listesidir; boş dizi = tüm türleri kaldır.
// genre_ids ZORUNLU (nil ≠ boş): gövdesiz bir PUT'un yanlışlıkla her şeyi silmesin.
type setGenresRequest struct {
	GenreIDs *[]int64 `json:"genre_ids"`
}

// handleSetBookGenres, bir kitabın türlerini atomik olarak değiştirir ve yeni listeyi döner.
func handleSetBookGenres(store bookStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := parseID(w, r)
		if !ok {
			return
		}
		var req setGenresRequest
		if err := readJSON(w, r, &req); err != nil {
			writeRequestError(w, err)
			return
		}

		if err := validateGenreIDs(req.GenreIDs); err != nil {
			writeRequestError(w, err)
			return
		}

		switch err := store.SetGenres(r.Context(), id, *req.GenreIDs); {
		case errors.Is(err, books.ErrNotFound):
			writeError(w, http.StatusNotFound, "not_found", "kitap bulunamadı")
			return
		case errors.Is(err, books.ErrUnknownGenre):
			writeError(w, http.StatusBadRequest, "unknown_genre", "genre_ids içinde var olmayan bir tür var")
			return
		case err != nil:
			writeInternalError(w, "SetGenres", err)
			return
		}

		genreList, err := store.GenresForBook(r.Context(), id)
		if err != nil {
			writeInternalError(w, "GenresForBook", err)
			return
		}
		writeJSON(w, http.StatusOK, toGenreResponses(genreList))
	}
}

// validateGenreIDs, tür listesi kurallarını denetler: alan zorunlu, sayı sınırlı, kimlikler pozitif.
func validateGenreIDs(ids *[]int64) error {
	var v validator
	if ids == nil {
		v.add("genre_ids zorunlu (tüm türleri kaldırmak için boş dizi gönder)")
		return v.err()
	}
	v.check(len(*ids) <= books.MaxGenresPerBook, "en fazla %d tür atanabilir", books.MaxGenresPerBook)
	v.check(!slices.ContainsFunc(*ids, func(id int64) bool { return id < 1 }), "genre_ids yalnızca pozitif id içerebilir")
	return v.err()
}

// parseID, URL'deki {id} parametresini pozitif int64 olarak okur; geçersizse 400 yazar
// ve ok=false döner. Her "{id}" rotası aynı kuralı kullansın diye tek yerde.
func parseID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	return parseIDParam(w, r, "id")
}

func parseIDParam(w http.ResponseWriter, r *http.Request, name string) (int64, bool) {
	id, err := strconv.ParseInt(chi.URLParam(r, name), 10, 64)
	if err != nil || id < 1 {
		writeError(w, http.StatusBadRequest, "invalid_id", name+" pozitif bir tam sayı olmalı")
		return 0, false
	}
	return id, true
}
