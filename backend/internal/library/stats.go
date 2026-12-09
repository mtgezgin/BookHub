package library

import (
	"context"
	"fmt"
	"time"

	"github.com/mtgezgin/bookhub/backend/internal/db"
)

// MaxFinishedItems, özetin "o yıl bitenler" listesinde dönen en çok satır. Emniyet sınırı: sayılar
// (toplam, aylar) listeden bağımsız hesaplanır, liste kesilse de doğrudur.
const MaxFinishedItems = 200

// Stats, bir okurun bir yıla ait okuma özeti (Faz 20). Hiçbir yerde saklanmaz: her istekte
// reading_log'dan türetilir, bu yüzden bir bitiş günü düzeltilince kendiliğinden değişir.
type Stats struct {
	Year int32
	// FinishedCount, o yıl biten okumalar (tekrar okumalar dahil); DistinctBooks, aynı okumalardaki
	// farklı kitaplar. İki ayrı sayı: "kaç kitap okudum" sorusunun iki dürüst cevabı var.
	FinishedCount, DistinctBooks int64
	// ByMonth, Ocak → Aralık; okuması olmayan ay 0. Toplamı FinishedCount'a eşittir.
	ByMonth [12]int64
	// UndatedFinishedCount, bitiş günü bilinmeyen biten okumalar; yıla bağlanamaz, bütün zamanların sayısı.
	UndatedFinishedCount int64
	// Years, bitiş günü bilinen biten okuması olan yıllar, yeniden eskiye.
	Years []int32
	// Items, o yıl bitenler (en yeni önce), en çok MaxFinishedItems; fazlası varsa Truncated.
	Items     []FinishedReading
	Truncated bool
}

// FinishedReading, özet listesindeki bir satır: bitmiş bir okuma ve kitabının kart bilgisi.
type FinishedReading struct {
	LogID     int64
	StartedOn *time.Time
	EndedOn   time.Time
	BookID    int64
	Title     string
	Slug      string
	Author    string
	CoverURL  string
	// InCatalog false = kitap arşivlenmiş: okuma sayılır, arayüz kitap sayfasına bağlantı vermez.
	InCatalog bool
}

// Stats, userID'nin year yılına ait özetini okur. Dört sorgu tek bir anlık görüntüden okunmaz: arada
// bir okuma biterse sayılarla liste bir kayıt farklı olabilir; kişisel ve salt okunur bir özet için
// kabul edilen bir sapma (bir sonraki okumada düzelir).
func (r *Repository) Stats(ctx context.Context, userID int64, year int32) (Stats, error) {
	out := Stats{Year: year, Years: []int32{}, Items: []FinishedReading{}}

	totals, err := r.q.ReadingStatsTotals(ctx, db.ReadingStatsTotalsParams{UserID: userID, Year: year})
	if err != nil {
		return Stats{}, fmt.Errorf("okuma özeti toplamları: %w", err)
	}
	out.FinishedCount, out.DistinctBooks = totals.FinishedCount, totals.DistinctBooks
	out.UndatedFinishedCount = totals.UndatedFinishedCount

	months, err := r.q.ReadingStatsByMonth(ctx, db.ReadingStatsByMonthParams{UserID: userID, Year: year})
	if err != nil {
		return Stats{}, fmt.Errorf("okuma özeti ayları: %w", err)
	}
	for _, m := range months {
		if m.Month < 1 || m.Month > 12 { // EXTRACT(MONTH) hep 1–12; dizinin dışına yazmamak için
			return Stats{}, fmt.Errorf("okuma özeti: beklenmeyen ay %d", m.Month)
		}
		out.ByMonth[m.Month-1] = m.Finished
	}

	years, err := r.q.ReadingStatsYears(ctx, userID)
	if err != nil {
		return Stats{}, fmt.Errorf("okuma özeti yılları: %w", err)
	}
	out.Years = append(out.Years, years...)

	rows, err := r.q.ListFinishedInYear(ctx, db.ListFinishedInYearParams{UserID: userID, Year: year, Limit: MaxFinishedItems + 1})
	if err != nil {
		return Stats{}, fmt.Errorf("okuma özeti listesi: %w", err)
	}
	if len(rows) > MaxFinishedItems {
		rows, out.Truncated = rows[:MaxFinishedItems], true
	}
	for _, row := range rows {
		if row.EndedOn == nil { // sorgu yıl aralığıyla süzer; NULL buraya düşemez
			return Stats{}, fmt.Errorf("okuma özeti: bitiş günü olmayan satır %d", row.ID)
		}
		out.Items = append(out.Items, FinishedReading{
			LogID: row.ID, StartedOn: row.StartedOn, EndedOn: *row.EndedOn,
			BookID: row.BookID, Title: row.Title, Slug: row.Slug, Author: row.Author, CoverURL: row.CoverUrl,
			InCatalog: row.InCatalog,
		})
	}
	return out, nil
}
