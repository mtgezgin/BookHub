package authors

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"unicode"

	"github.com/jackc/pgx/v5"

	"github.com/mtgezgin/bookhub/backend/internal/database"
	"github.com/mtgezgin/bookhub/backend/internal/db"
	"github.com/mtgezgin/bookhub/backend/internal/slug"
)

// Kitap ↔ yazar ilişkisinin TEK YAZMA YOLU (spec K2). Buradaki fonksiyonlar bir *db.Queries alır:
// çağıran onu kendi transaction'ına bağlar, çünkü ilişki, books.author metni ve denetim kaydı
// birlikte yazılmalıdır. Başka hiçbir kod book_authors'a ya da (yazarı olan bir kitabın)
// books.author'ına doğrudan yazmaz; yoksa arama ile yazar sayfası farklı şeyler gösterir.

var (
	// ErrRequired: kitap yayına girecek ama bağlanabilecek yazarı yok (metindeki adlardan en az biri
	// kayıtlı değil ya da metinde hiç ad yok). Handler 409 authors_required der.
	ErrRequired = errors.New("kitabın yazar kaydı yok")
	// ErrUnknown: verilen yazar kimliklerinden biri yok.
	ErrUnknown = errors.New("bilinmeyen yazar")
	// ErrNameTaken: bu ad (ya da yalnız yazımı farklı bir hâli) başka bir yazarın.
	ErrNameTaken = errors.New("bu adla bir yazar zaten var")
	// ErrDuplicateSlug: sayfa adresi başka bir yazarın.
	ErrDuplicateSlug = errors.New("bu yazar adresi zaten kullanılıyor")
	// ErrUnknownLiterature: yazara atanmak istenen edebiyat yok.
	ErrUnknownLiterature = errors.New("bilinmeyen edebiyat")
	// ErrInvalidName: ad boş ya da virgül içeriyor. Virgül, yazar metninde adları ayırır; adında
	// virgül olan bir yazar books.author'a yazılıp geri okunduğunda iki kişiye bölünürdü.
	ErrInvalidName = errors.New("yazar adı boş olamaz ve virgül içeremez")
)

// Kısıt adları 0021_authors.sql'deki tanımlardan (Postgres "<tablo>_<kolon>_key" / "_pkey" der).
const (
	constraintSlug = "authors_slug_key"
	constraintName = "author_names_pkey"
)

// fallbackSlug: addan adres türetilemezse (Latin olmayan ad). 0021'deki taşımayla aynı.
const fallbackSlug = "yazar"

// maxSlugAttempts: türetilen adres doluysa denenen en fazla numaralı kopya.
const maxSlugAttempts = 50

// Match, yazar metnindeki adların eşleşmesi: Names metindeki adlar (sırayla), IDs aynı sırada
// yazar kimlikleri (eşleşmeyen için 0), Unmatched kayıtlı olmayan adlar.
type Match struct {
	Names     []string
	IDs       []int64
	Unmatched []string
}

// Complete: metinde en az bir ad var ve hepsi kayıtlı.
func (m Match) Complete() bool { return len(m.Names) > 0 && len(m.Unmatched) == 0 }

// Resolve, yazar metnini adlara böler ve kayıtlı yazımlarla eşler (spec K3; kural SQL'de,
// MatchAuthorNames). Hiçbir şey yazmaz.
func Resolve(ctx context.Context, q *db.Queries, text string) (Match, error) {
	rows, err := q.MatchAuthorNames(ctx, text)
	if err != nil {
		return Match{}, fmt.Errorf("yazar adları eşlenemedi: %w", err)
	}
	m := Match{Names: make([]string, 0, len(rows)), IDs: make([]int64, 0, len(rows))}
	for _, r := range rows {
		m.Names = append(m.Names, r.Name)
		if r.AuthorID == nil {
			m.IDs = append(m.IDs, 0)
			m.Unmatched = append(m.Unmatched, r.Name)
			continue
		}
		m.IDs = append(m.IDs, *r.AuthorID)
	}
	return m, nil
}

// SetBookAuthors, kitabın yazarlarını verilen listeyle DEĞİŞTİRİR (sıra = kapak sırası) ve
// books.author metnini yazar adlarından yeniden üretir. Liste boş olamaz (ErrRequired); aynı kimlik
// iki kez gelirse ilki sayılır; olmayan kimlik ErrUnknown. Çağıran kitabı kilitlemiş olmalıdır.
func SetBookAuthors(ctx context.Context, q *db.Queries, bookID int64, authorIDs []int64) error {
	ids := dedupe(authorIDs)
	if len(ids) == 0 {
		return ErrRequired
	}
	if err := q.ClearBookAuthors(ctx, bookID); err != nil {
		return fmt.Errorf("kitabın yazarları temizlenemedi (kitap=%d): %w", bookID, err)
	}
	if err := q.AddBookAuthors(ctx, db.AddBookAuthorsParams{BookID: bookID, AuthorIds: ids}); err != nil {
		if _, ok := database.ForeignKeyViolation(err); ok {
			return ErrUnknown // kitap kilitli ve var; kalan tek FK author_id
		}
		return fmt.Errorf("kitabın yazarları yazılamadı (kitap=%d): %w", bookID, err)
	}
	if err := q.SyncBookAuthorText(ctx, bookID); err != nil {
		return fmt.Errorf("kitabın yazar metni üretilemedi (kitap=%d): %w", bookID, err)
	}
	return nil
}

// LinkKnown, OKURUN yazdığı yazar metni için: metindeki adların HEPSİ kayıtlıysa kitabı onlara
// bağlar ve true döner; biri bile kayıtlı değilse hiçbir şey yazmaz (kitap bağsız, metin okurun
// yazdığı hâliyle kalır). Kısmi bağlama yok: metin "A, B" derken kayıtlar yalnız A'yı gösterseydi
// ikisi ayrışırdı. Kayıt açmaz: okurun yazdığı addan yazar doğmaz (spec K3).
func LinkKnown(ctx context.Context, q *db.Queries, bookID int64, text string) (bool, error) {
	m, err := Resolve(ctx, q, text)
	if err != nil || !m.Complete() {
		return false, err
	}
	return true, SetBookAuthors(ctx, q, bookID, m.IDs)
}

// LinkOrCreate, YÖNETİCİNİN yazdığı yazar metni için: kayıtlı olmayan her ad için yazar açar,
// sonra kitabı hepsine bağlar. Yönetici metni yazarak ada kefil olmuştur. Açılan yazarların
// kimliklerini döndürür (denetim kaydı için). Metinde hiç ad yoksa ErrRequired.
func LinkOrCreate(ctx context.Context, q *db.Queries, bookID int64, text string) (created []int64, err error) {
	m, err := Resolve(ctx, q, text)
	if err != nil {
		return nil, err
	}
	if len(m.Names) == 0 {
		return nil, ErrRequired
	}
	for i, id := range m.IDs {
		if id != 0 {
			continue
		}
		// Aynı ad metinde iki kez geçiyorsa ilk turda açılmıştır.
		if existing, err := q.AuthorIDByName(ctx, m.Names[i]); err == nil {
			m.IDs[i] = existing
			continue
		} else if !errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("yazar adı sorgulanamadı: %w", err)
		}
		a, err := Create(ctx, q, CreateParams{Name: m.Names[i]})
		if err != nil {
			return nil, err
		}
		m.IDs[i] = a.ID
		created = append(created, a.ID)
	}
	return created, SetBookAuthors(ctx, q, bookID, m.IDs)
}

// CreateParams, yeni yazar. Slug boşsa addan türetilir ve doluysa numaralanır ("orhan-kemal-2");
// verilmişse aynen kullanılır ve çakışma ErrDuplicateSlug'dır (yönetici seçtiği adresin dolu
// olduğunu görmek ister; moderation.Suggest ile CreateApproved arasındaki ayrımın aynısı).
type CreateParams struct {
	Name string
	Slug string
	Bio  string
}

// Create, yazarı ve adının yazım satırını birlikte açar. Ad boş ya da virgüllüyse ErrInvalidName;
// aynı ad (katlanmış hâliyle) varsa ErrNameTaken. q bir transaction'a bağlı olmalıdır: iki INSERT
// birlikte kalıcı olur.
func Create(ctx context.Context, q *db.Queries, p CreateParams) (db.Author, error) {
	name := strings.TrimSpace(p.Name)
	if !ValidName(name) {
		return db.Author{}, ErrInvalidName
	}
	if _, err := q.AuthorIDByName(ctx, name); err == nil {
		return db.Author{}, ErrNameTaken
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return db.Author{}, fmt.Errorf("yazar adı sorgulanamadı: %w", err)
	}

	s := p.Slug
	if s == "" {
		var err error
		if s, err = freeSlug(ctx, q, name); err != nil {
			return db.Author{}, err
		}
	}
	a, err := q.CreateAuthor(ctx, db.CreateAuthorParams{Name: name, Slug: s, Bio: p.Bio})
	if err != nil {
		return db.Author{}, translateWriteErr(err, "yazar eklenemedi")
	}
	if err := q.AddAuthorName(ctx, db.AddAuthorNameParams{Name: name, AuthorID: a.ID}); err != nil {
		return db.Author{}, translateWriteErr(err, "yazarın adı yazılamadı")
	}
	return a, nil
}

// ValidName: kırpılmış ad boş değil, virgülsüz ve katlanınca boş kalmıyor mu. Son koşul yalnız
// noktalamadan oluşan adı ("...") eler; kesin karar veritabanının (search_fold), burada harf ya da
// rakam aranır.
func ValidName(name string) bool {
	if name == "" || strings.ContainsRune(name, ',') {
		return false
	}
	return strings.ContainsFunc(name, func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) })
}

// freeSlug, addan türetilen adresin boş olan ilk hâlini döner (taban, taban-2, taban-3…).
func freeSlug(ctx context.Context, q *db.Queries, name string) (string, error) {
	base := slug.Truncate(slug.Make(name), slug.MaxLen)
	if base == "" {
		base = fallbackSlug
	}
	for n := 1; n <= maxSlugAttempts; n++ {
		cand := base
		if n > 1 {
			cand = slug.Numbered(base, n)
		}
		taken, err := q.AuthorSlugExists(ctx, cand)
		if err != nil {
			return "", fmt.Errorf("yazar adresi sorgulanamadı: %w", err)
		}
		if !taken {
			return cand, nil
		}
	}
	return "", ErrDuplicateSlug
}

// translateWriteErr, benzersizlik ihlalini kısıt adına göre domain hatasına çevirir (eşzamanlı iki
// yazımın yarışı: önce bakıp sonra eklemek arasında başka bir işlem aynı adı ya da adresi almış).
func translateWriteErr(err error, what string) error {
	switch c, _ := database.UniqueViolation(err); c {
	case constraintSlug:
		return ErrDuplicateSlug
	case constraintName:
		return ErrNameTaken
	}
	return fmt.Errorf("%s: %w", what, err)
}

func dedupe(ids []int64) []int64 {
	seen := make(map[int64]struct{}, len(ids))
	out := make([]int64, 0, len(ids))
	for _, id := range ids {
		if _, dup := seen[id]; dup {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	return out
}
