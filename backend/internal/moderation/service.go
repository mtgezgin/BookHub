package moderation

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/mtgezgin/bookhub/backend/internal/audit"
	"github.com/mtgezgin/bookhub/backend/internal/authors"
	"github.com/mtgezgin/bookhub/backend/internal/books"
	"github.com/mtgezgin/bookhub/backend/internal/database"
	"github.com/mtgezgin/bookhub/backend/internal/db"
	"github.com/mtgezgin/bookhub/backend/internal/slug"
)

// Service, kitabın yaşam döngüsündeki YAZMA işlemlerini ve admin okumalarını yönetir.
//
// Neden servis (Faz 2'de kitap CRUD'unda yoktu): artık her yazımın iki kuralı var —
// (1) statü geçişi durum makinesine uymalı, (2) her değişiklik denetim kaydıyla AYNI
// transaction'da yazılmalı. Bu kurallar ne HTTP'nin ne tek bir SQL sorgusunun işi.
type Service struct {
	conn db.DBTX
	q    *db.Queries
	// onPublicChange: public görünümü etkileyen bir yazım COMMIT edildikten sonra çağrılır
	// (ör. top-rated cache'ini geçersiz kılmak). Moderasyon cache'i tanımaz — yalnızca
	// "bir şey değişti" der; ne yapılacağına main.go'daki bağlantı karar verir.
	onPublicChange func(ctx context.Context)
}

// Option, Service'i kurarken opsiyonel davranış ekler (functional options deseni).
type Option func(*Service)

// WithPublicChangeHook, onay/arşiv/geri alma/düzenleme commit edilince fn'i çağırır.
func WithPublicChangeHook(fn func(ctx context.Context)) Option {
	return func(s *Service) { s.onPublicChange = fn }
}

func NewService(conn db.DBTX, opts ...Option) *Service {
	s := &Service{conn: conn, q: db.New(conn)}
	for _, o := range opts {
		o(s)
	}
	return s
}

// publicChanged, kancayı (varsa) çağırır. Yalnız BAŞARILI commit'ten sonra: başarısız bir
// geçiş hiçbir şeyi değiştirmedi, cache'i boşaltmak için sebep yok.
// ctx iptalden bağımsızlaştırılır: yazım zaten commit edildi, istemcinin kopması kancayı
// (cache silmeyi) yarıda bırakmamalı.
func (s *Service) publicChanged(ctx context.Context, err error) {
	if err == nil && s.onPublicChange != nil {
		s.onPublicChange(context.WithoutCancel(ctx))
	}
}

// Suggest, kullanıcının önerisini PENDING olarak kaydeder. Statü ve öneren BURADA
// belirlenir; istemci ikisini de seçemez.
//
// Slug çakışırsa sayısal ekle yeniden denenir ("secme-siirler-2"). NEDEN: öneri formu slug
// göstermez; slug başlıktan türetilir ve bütün durumlarda benzersizdir. Aynı başlıklı ikinci kitap
// (başka bir şairin "Seçme Şiirler"i) ya da reddedilmiş bir başlığın yeniden önerilmesi, kullanıcının
// hiç yazmadığı bir alan yüzünden 409 alıyordu (REVIEW_FEEDBACK F29). Admin'in doğrudan eklemesi
// (CreateApproved) böyle değil: orada slug'ı admin seçer, çakışmayı görmek ister.
func (s *Service) Suggest(ctx context.Context, userID int64, p books.CreateParams) (db.BookView, error) {
	p.Status = books.StatusPending
	p.SubmittedBy = &userID
	base := p.Slug
	for n := 1; ; n++ {
		if n > 1 {
			p.Slug = slug.Numbered(base, n)
		}
		book, err := s.create(ctx, userID, "book.suggest", p, nil)
		if !errors.Is(err, books.ErrDuplicateSlug) || n == maxSlugAttempts {
			return book, err
		}
	}
}

// maxSlugAttempts, Suggest'in denediği en fazla slug (taban + 19 numaralı kopya). Her deneme ayrı bir
// transaction'dır; sınır, aynı başlığın yüzlerce kopyasında sonsuza kadar denemeyi önler.
const maxSlugAttempts = 20

// CreateApproved, admin'in doğrudan eklediği kitabı yayında (APPROVED) başlatır. Yazar metnindeki
// kayıtlı olmayan adlar için yazar açılır (Faz 19A): yayındaki her kitabın yazar kaydı olur.
func (s *Service) CreateApproved(ctx context.Context, actorID int64, p books.CreateParams, authorIDs []int64) (db.BookView, error) {
	p.Status = books.StatusApproved
	p.SubmittedBy = &actorID
	p.Author = "" // metin yazar kayıtlarından üretilir (SetBookAuthors); çağıranın yazdığı kullanılmaz
	return s.create(ctx, actorID, "book.create", p, authorIDs)
}

// create, kitabı açar ve yazar kayıtlarına bağlar:
//   - yöneticinin eklemesi (yayında açılır): authorIDs'teki kayıtlara, kapak sırasıyla. Yazar metni
//     kayıtlardan üretilir (Faz 19C). Liste boşsa authors.ErrRequired, olmayan kimlik ErrUnknown.
//   - okurun önerisi (authorIDs yok): metindeki adların HEPSİ kayıtlıysa bağlanır; değilse kitap
//     bağsız kalır ve onay sırasında yöneticinin önünde çözülür (transition). Okurun yazdığı addan
//     yazar doğmaz (Faz 19A, spec K3).
func (s *Service) create(ctx context.Context, actorID int64, action string, p books.CreateParams, authorIDs []int64) (db.BookView, error) {
	var book db.BookView
	err := database.WithTx(ctx, s.conn, func(tx pgx.Tx) error {
		// books.Repository'yi tx ÜZERİNDE kuruyoruz: slug çakışması → ErrDuplicateSlug
		// çevirisi tek yerde (repository'de) kalıyor, burada tekrar yazılmıyor. Kitap ve
		// varsayılan baskısı (Faz 16) denetim kaydıyla aynı transaction'da açılır.
		b, err := books.NewRepository(tx).Create(ctx, p)
		if err != nil {
			return err
		}
		q := db.New(tx)
		details := map[string]any{"status": b.Status}
		if p.Status == books.StatusApproved {
			if err := authors.SetBookAuthors(ctx, q, b.ID, authorIDs); err != nil {
				return err
			}
			details["author_ids"] = authorIDs
		} else if _, err := authors.LinkKnown(ctx, q, b.ID, b.Author); err != nil {
			return err
		}
		// Bağlama yazar metnini kayıtlardan üretir (öneride "ORHAN KEMAL" → "Orhan Kemal").
		if book, err = q.GetBook(ctx, b.ID); err != nil {
			return fmt.Errorf("eklenen kitap okunamadı (id=%d): %w", b.ID, err)
		}
		return audit.Write(ctx, q, actorID, action, audit.EntityBook, b.ID, details)
	})
	return book, authors.RuleErr(err)
}

// Approve / Reject / Archive / Restore: durum makinesindeki geçişler.
func (s *Service) Approve(ctx context.Context, actorID, bookID int64) (db.BookView, error) {
	return s.transition(ctx, actorID, bookID, ActionApprove, nil)
}

// Reject, opsiyonel bir gerekçeyle reddeder (boş gerekçe = NULL).
func (s *Service) Reject(ctx context.Context, actorID, bookID int64, reason string) (db.BookView, error) {
	var r *string
	if reason != "" {
		r = &reason
	}
	return s.transition(ctx, actorID, bookID, ActionReject, r)
}

func (s *Service) Archive(ctx context.Context, actorID, bookID int64) (db.BookView, error) {
	return s.transition(ctx, actorID, bookID, ActionArchive, nil)
}

func (s *Service) Restore(ctx context.Context, actorID, bookID int64) (db.BookView, error) {
	return s.transition(ctx, actorID, bookID, ActionRestore, nil)
}

// transition, bir geçişi uygular: KİLİTLE → kuralı denetle → güncelle → denetim kaydı.
//
// FOR UPDATE neden şart: iki admin aynı PENDING kitabı aynı anda açtı; biri onaylıyor,
// diğeri reddediyor. Kilitsiz, ikisi de "PENDING" okur, ikisi de geçişi geçerli bulur,
// son yazan kazanır ve audit'te BİRBİRİYLE ÇELİŞEN iki karar kalır. Kilitle, ikinci
// admin birincinin commit'ini bekler, sonra "APPROVED" görür ve reddi 409 alır.
func (s *Service) transition(ctx context.Context, actorID, bookID int64, a Action, reason *string) (db.BookView, error) {
	var book db.BookView
	err := database.WithTx(ctx, s.conn, func(tx pgx.Tx) error {
		q := db.New(tx)
		cur, err := q.LockBookForModeration(ctx, bookID) // yalnız statü
		if errors.Is(err, pgx.ErrNoRows) {
			return books.ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("kitap kilitlenemedi (id=%d): %w", bookID, err)
		}

		next, err := Next(cur, a)
		if err != nil {
			return err
		}
		if next == books.StatusApproved {
			if err := requireAuthors(ctx, q, bookID); err != nil {
				return err
			}
		}

		if err := q.SetBookStatus(ctx, db.SetBookStatusParams{
			ID:              bookID,
			Status:          next,
			RejectionReason: reason,
			ModeratedBy:     &actorID,
		}); err != nil {
			return fmt.Errorf("statü güncellenemedi (id=%d): %w", bookID, err)
		}
		// Yazım yalnız books'a; kitabın tam hâli (baskıdan gelen kapakla) görünümden okunur.
		if book, err = q.GetBook(ctx, bookID); err != nil {
			return fmt.Errorf("kitap okunamadı (id=%d): %w", bookID, err)
		}

		details := map[string]any{"from": cur, "to": next}
		if reason != nil {
			details["reason"] = *reason
		}
		return audit.Write(ctx, q, actorID, "book."+string(a), audit.EntityBook, bookID, details)
	})
	err = authors.RuleErr(err)
	s.publicChanged(ctx, err)
	return book, err
}

// requireAuthors, yayına girecek kitabın yazar kaydına bağlı olduğunu garanti eder (Faz 19A,
// kabul kriteri 1). Kitap bağsızsa yazar metni bir kez daha eşlenir: öneriden sonra yönetici eksik
// yazarı açmış olabilir. Hâlâ kayıtlı olmayan ad varsa authors.ErrRequired (handler 409 der);
// yönetici ya yazarı açar ya da kitabın yazarlarını elle seçer (SetAuthors).
func requireAuthors(ctx context.Context, q *db.Queries, bookID int64) error {
	n, err := q.CountBookAuthors(ctx, bookID)
	if err != nil {
		return fmt.Errorf("kitabın yazarları sayılamadı (id=%d): %w", bookID, err)
	}
	if n > 0 {
		return nil
	}
	b, err := q.GetBook(ctx, bookID)
	if err != nil {
		return fmt.Errorf("kitap okunamadı (id=%d): %w", bookID, err)
	}
	linked, err := authors.LinkKnown(ctx, q, bookID, b.Author)
	if err != nil {
		return err
	}
	if !linked {
		return authors.ErrRequired
	}
	return nil
}

// SetAuthors, kitabın yazarlarını yöneticinin seçtiği kayıtlarla değiştirir (sıra = kapak sırası)
// ve yazar metnini onlardan yeniden üretir. Okurun yazdığı ad bir kayıtla eşleşmediğinde (yazım
// hatası, başka dilde yazım) yöneticinin kullandığı yol. Kitabın statüsüne bakmaz.
func (s *Service) SetAuthors(ctx context.Context, actorID, bookID int64, authorIDs []int64) (db.BookView, error) {
	var book db.BookView
	err := database.WithTx(ctx, s.conn, func(tx pgx.Tx) error {
		q := db.New(tx)
		if _, err := q.LockBookForModeration(ctx, bookID); errors.Is(err, pgx.ErrNoRows) {
			return books.ErrNotFound
		} else if err != nil {
			return fmt.Errorf("kitap kilitlenemedi (id=%d): %w", bookID, err)
		}
		if err := authors.SetBookAuthors(ctx, q, bookID, authorIDs); err != nil {
			return err
		}
		var err error
		if book, err = q.GetBook(ctx, bookID); err != nil {
			return fmt.Errorf("kitap okunamadı (id=%d): %w", bookID, err)
		}
		return audit.Write(ctx, q, actorID, "book.authors", audit.EntityBook, bookID, map[string]any{"author_ids": authorIDs})
	})
	err = authors.RuleErr(err)
	s.publicChanged(ctx, err)
	return book, err
}

// UnmatchedAuthors, bağsız bir kitabın yazar metninde kayıtlı OLMAYAN adlar (moderasyon ekranı
// için). Kitap bağlıysa ya da adların hepsi kayıtlıysa boş döner: onay yazar yüzünden takılmaz.
func (s *Service) UnmatchedAuthors(ctx context.Context, book db.BookView) ([]string, error) {
	n, err := s.q.CountBookAuthors(ctx, book.ID)
	if err != nil {
		return nil, fmt.Errorf("kitabın yazarları sayılamadı (id=%d): %w", book.ID, err)
	}
	if n > 0 {
		return nil, nil
	}
	m, err := authors.Resolve(ctx, s.q, book.Author)
	if err != nil {
		return nil, err
	}
	return m.Unmatched, nil
}

// Update, kitabın bilgilerini kısmen günceller (nil alan = dokunma) ve hangi alanların
// gönderildiğini denetim kaydına yazar. Kapak ve sayfa sayısı varsayılan baskıya gider (Faz 16);
// kitabın varsayılan baskısı yoksa açılır. Yazarlara DOKUNMAZ: kitabın yazarları yalnız SetAuthors
// ile değişir (Faz 19C); p.Author ne gelirse gelsin yok sayılır.
func (s *Service) Update(ctx context.Context, actorID, bookID int64, p books.UpdateParams) (db.BookView, error) {
	p.ID = bookID
	p.Author = nil // UpdateBookDetails sorgusu metni hâlâ yazabiliyor; bu yoldan yazılmaz (yazar metni kayıtlardan üretilir)
	var book db.BookView
	err := database.WithTx(ctx, s.conn, func(tx pgx.Tx) error {
		q := db.New(tx)
		_, err := q.UpdateBookDetails(ctx, p.UpdateBookDetailsParams)
		if errors.Is(err, pgx.ErrNoRows) {
			return books.ErrNotFound
		}
		if _, ok := database.UniqueViolation(err); ok {
			return books.ErrDuplicateSlug // books tablosundaki tek UNIQUE (id dışında) slug
		}
		if err != nil {
			return fmt.Errorf("kitap güncellenemedi (id=%d): %w", bookID, err)
		}
		details := map[string]any{"fields": changedFields(p)}
		// Kitap satırından SONRA: varsayılan baskı yeni açılacaksa kitabın güncel adını ve dilini alır.
		if p.CoverURL != nil || p.PageCount != nil {
			if err := q.PatchPrimaryEdition(ctx, db.PatchPrimaryEditionParams{
				BookID:    bookID,
				CoverUrl:  p.CoverURL,
				PageCount: p.PageCount,
			}); err != nil {
				return fmt.Errorf("varsayılan baskı güncellenemedi (kitap=%d): %w", bookID, err)
			}
		}
		if book, err = q.GetBook(ctx, bookID); err != nil {
			return fmt.Errorf("kitap okunamadı (id=%d): %w", bookID, err)
		}
		return audit.Write(ctx, q, actorID, "book.update", audit.EntityBook, bookID, details)
	})
	s.publicChanged(ctx, err)
	return book, err
}

// changedFields, PATCH'te GÖNDERİLEN alanların adları (değerleri değil: audit kaydı
// "ne değişti"yi söylesin, uzun açıklama metinlerini kopyalamasın).
func changedFields(p books.UpdateParams) []string {
	var f []string
	add := func(name string, set bool) {
		if set {
			f = append(f, name)
		}
	}
	add("title", p.Title != nil)
	add("slug", p.Slug != nil)
	add("description", p.Description != nil)
	add("cover_url", p.CoverURL != nil)
	add("publication_year", p.PublicationYear != nil)
	add("page_count", p.PageCount != nil)
	add("language", p.Language != nil)
	return f
}

// Get, admin okuması: statüden bağımsız.
func (s *Service) Get(ctx context.Context, bookID int64) (db.BookView, error) {
	b, err := s.q.GetBook(ctx, bookID)
	if errors.Is(err, pgx.ErrNoRows) {
		return db.BookView{}, books.ErrNotFound
	}
	if err != nil {
		return db.BookView{}, fmt.Errorf("kitap okunamadı (id=%d): %w", bookID, err)
	}
	return b, nil
}

// List, tek statüdeki kitapları sayfalı döner (admin kuyruğu).
func (s *Service) List(ctx context.Context, status string, limit, offset int32) ([]db.BookView, int64, error) {
	list, err := s.q.ListBooksByStatus(ctx, db.ListBooksByStatusParams{Status: status, Limit: limit, Offset: offset})
	if err != nil {
		return nil, 0, fmt.Errorf("kitaplar listelenemedi: %w", err)
	}
	total, err := s.q.CountBooksByStatus(ctx, status)
	if err != nil {
		return nil, 0, fmt.Errorf("kitaplar sayılamadı: %w", err)
	}
	return list, total, nil
}

// History, kitabın denetim kaydı (en yeniden eskiye). Kitap yoksa ErrNotFound.
func (s *Service) History(ctx context.Context, bookID int64) ([]db.AuditLog, error) {
	if _, err := s.Get(ctx, bookID); err != nil {
		return nil, err
	}
	logs, err := s.q.ListAuditLogs(ctx, db.ListAuditLogsParams{EntityType: audit.EntityBook, EntityID: bookID})
	if err != nil {
		return nil, fmt.Errorf("denetim kaydı okunamadı (id=%d): %w", bookID, err)
	}
	return logs, nil
}
