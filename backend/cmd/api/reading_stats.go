package main

import (
	"net/http"
	"strconv"

	"github.com/mtgezgin/bookhub/backend/internal/library"
)

// Okuma özeti (Faz 20). Yıl zorunlu: "bu yıl"ı sunucunun saati değil okurun tarayıcısı söyler
// (bitiş günleri de öyle girilir), yoksa yılbaşı gecesi sunucu ile okur farklı yılda olabilir.
const (
	minStatsYear = 1000
	maxStatsYear = 9999
)

type readingStatsResponse struct {
	Year          int32 `json:"year"`
	FinishedCount int64 `json:"finished_count"`
	DistinctBooks int64 `json:"distinct_books"`
	// ByMonth her zaman 12 eleman (Ocak → Aralık); okuması olmayan ay 0.
	ByMonth              [12]int64                 `json:"by_month"`
	UndatedFinishedCount int64                     `json:"undated_finished_count"`
	Years                []int32                   `json:"years"`
	Items                []finishedReadingResponse `json:"items"`
	// ItemsTruncated true = liste tavanda kesildi; sayılar yine tamdır.
	ItemsTruncated bool `json:"items_truncated"`
}

type finishedReadingResponse struct {
	LogID     int64             `json:"log_id"`
	EndedOn   string            `json:"ended_on"`
	StartedOn *string           `json:"started_on"` // null = bilinmiyor
	InCatalog bool              `json:"in_catalog"`
	Book      statsBookResponse `json:"book"`
}

// statsBookResponse, özet listesindeki kitabın kart bilgisi; tam kitap cevabı (türler, puan) burada
// gerekmez ve her satır için ayrı sorgu demek olurdu.
type statsBookResponse struct {
	ID       int64  `json:"id"`
	Title    string `json:"title"`
	Slug     string `json:"slug"`
	Author   string `json:"author"`
	CoverURL string `json:"cover_url"`
}

// handleReadingStats, GET /api/me/reading-stats?year=2026 — okurun KENDİ özeti. Adreste kullanıcı
// kimliği yok: kimin özeti olduğunu token söyler (IDOR yok).
func handleReadingStats(ls libraryStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, ok := actorFrom(w, r)
		if !ok {
			return
		}
		year, err := strconv.Atoi(r.URL.Query().Get("year"))
		if err != nil || year < minStatsYear || year > maxStatsYear {
			writeError(w, http.StatusBadRequest, "validation_error", "year zorunlu ve dört haneli bir yıl olmalı")
			return
		}
		s, err := ls.Stats(r.Context(), user, int32(year)) // #nosec G115 -- aralık yukarıda sınandı
		if err != nil {
			writeInternalError(w, "ReadingStats", err)
			return
		}
		writeJSON(w, http.StatusOK, toReadingStatsResponse(s))
	}
}

func toReadingStatsResponse(s library.Stats) readingStatsResponse {
	out := readingStatsResponse{
		Year: s.Year, FinishedCount: s.FinishedCount, DistinctBooks: s.DistinctBooks, ByMonth: s.ByMonth,
		UndatedFinishedCount: s.UndatedFinishedCount, Years: s.Years, ItemsTruncated: s.Truncated,
		Items: make([]finishedReadingResponse, 0, len(s.Items)),
	}
	if out.Years == nil {
		out.Years = []int32{}
	}
	for _, it := range s.Items {
		ended := it.EndedOn
		out.Items = append(out.Items, finishedReadingResponse{
			LogID: it.LogID, EndedOn: *day(&ended), StartedOn: day(it.StartedOn), InCatalog: it.InCatalog,
			Book: statsBookResponse{ID: it.BookID, Title: it.Title, Slug: it.Slug, Author: it.Author, CoverURL: it.CoverURL},
		})
	}
	return out
}
