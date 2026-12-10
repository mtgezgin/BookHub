import { BookCheck } from "lucide-react";
import { Link, useSearchParams } from "react-router-dom";
import { useReadingStats } from "../api/libraryQueries";
import type { FinishedReading } from "../api/types";
import { useAuth } from "../auth/AuthContext";
import { ErrorBox, PageTitle } from "../components/common";
import { EmptyState } from "../components/EmptyState";
import { Chip } from "../components/filters";
import { LibraryTabs } from "../components/LibraryTabs";
import { buttonVariants } from "../components/ui/button";
import { Skeleton } from "../components/ui/skeleton";
import { formatDay, today } from "../lib/day";
import { cn } from "../lib/utils";

const MONTHS = ["Ocak", "Şubat", "Mart", "Nisan", "Mayıs", "Haziran", "Temmuz", "Ağustos", "Eylül", "Ekim", "Kasım", "Aralık"];
const MONTHS_SHORT = ["Oca", "Şub", "Mar", "Nis", "May", "Haz", "Tem", "Ağu", "Eyl", "Eki", "Kas", "Ara"];

/**
 * Adresteki yıl: dört haneli değilse içinde bulunulan yıl (elle bozulmuş adres API'ye gitmez, 400 olmaz).
 * "Bu yıl"ı tarayıcı söyler (lib/day.ts today): yılbaşı gecesi sunucunun saati okurunkinden farklı olabilir.
 */
function asYear(param: string | null, current: number): number {
  return param !== null && /^[1-9]\d{3}$/.test(param) ? Number(param) : current;
}

/**
 * Okuma özeti (Faz 20, STATS-01): seçilen yılda biten okumalar. Sayılar sunucuda her istekte okuma
 * geçmişinden türetilir; kitap sayfasında bir bitiş günü düzeltilince bu sayfa kendiliğinden değişir.
 */
export function LibraryStats() {
  const { user } = useAuth();
  const [params, setParams] = useSearchParams();
  const current = Number(today().slice(0, 4));
  const year = asYear(params.get("year"), current);

  const stats = useReadingStats(user?.id, year);
  const data = stats.data;
  const loading = stats.isPlaceholderData;

  // Seçenekler: okuması olan yıllar, içinde bulunulan yıl ve (adresle gelinmişse) seçili yıl; yeniden eskiye.
  const years = [...new Set([current, year, ...(data?.years ?? [])])].sort((a, b) => b - a);
  const selectYear = (y: number) => {
    if (y === year) return;
    setParams(y === current ? new URLSearchParams() : new URLSearchParams({ year: String(y) }));
  };

  return (
    <div>
      <PageTitle title="Okuma özeti" />
      <section className="mb-8 flex flex-col gap-4">
        <h1 className="text-3xl font-semibold sm:text-4xl">Kitaplığım</h1>
        <LibraryTabs />
        {/* <fieldset>: düğme grubunun HTML'deki kendi öğesi (örtük role="group"). min-w-0: fieldset'in
            varsayılan en küçük genişliği içeriği kadardır, yatay kaydırma çalışmazdı. */}
        <fieldset aria-label="Yıl" className="-mx-1 flex min-w-0 gap-2 overflow-x-auto px-1 pb-1">
          {years.map((y) => <Chip key={y} active={y === year} onClick={() => selectYear(y)}>{y}</Chip>)}
        </fieldset>
      </section>

      <ErrorBox error={stats.error} className="mb-6" />

      {!data && !stats.error && (
        <output aria-label="Okuma özeti yükleniyor" className="flex flex-col gap-4">
          <Skeleton className="h-20 w-full max-w-md" />
          <Skeleton className="h-40 w-full" />
        </output>
      )}

      {data && (
        <div aria-busy={loading} className={cn("flex flex-col gap-10 transition-opacity", loading && "opacity-60")}>
          {data.finished_count === 0 ? (
            <EmptyState
              icon={BookCheck}
              title={`${data.year}: biten okuma yok`}
              action={<Link to="/" className={buttonVariants({ variant: "outline" })}>Kataloğa göz at</Link>}
            >
              Bir kitabı bitirdiğinde bitiş gününe göre burada sayılır.
            </EmptyState>
          ) : (
            <>
              <dl className="grid max-w-md grid-cols-2 gap-4">
                <Figure label="Biten okuma" value={data.finished_count} />
                <Figure label="Farklı kitap" value={data.distinct_books} />
              </dl>
              <MonthChart year={data.year} byMonth={data.by_month} />
              <FinishedList year={data.year} items={data.items} truncated={data.items_truncated} />
            </>
          )}

          {data.undated_finished_count > 0 && (
            <p className="text-sm text-muted-foreground">
              Bitiş günü bilinmeyen {data.undated_finished_count} okuma hiçbir yıla sayılmıyor. Kitabın sayfasındaki
              okuma geçmişinden tarih ekleyebilirsin.
            </p>
          )}
        </div>
      )}
    </div>
  );
}

function Figure({ label, value }: Readonly<{ label: string; value: number }>) {
  return (
    // Sıra görselde sayı üstte, etiket altta; DOM'da dt önce gelir (ekran okuyucu "Biten okuma, 7" okur).
    <div className="flex flex-col-reverse rounded-xl border bg-card p-4 shadow-sm">
      <dt className="text-sm text-muted-foreground">{label}</dt>
      <dd className="font-serif text-4xl font-semibold tabular-nums">{value}</dd>
    </div>
  );
}

/**
 * Aylara göre dağılım: 12 çubuk, kütüphanesiz. Grafik görsel bir özet; AYNI sayılar metin olarak da
 * verilir: her çubuğun üstünde sayı yazar ve liste öğesi ekran okuyucuya "Mart: 2 okuma" diye okunur
 * (görsel parçalar aria-hidden). Renk tek başına bilgi taşımaz: boş ayın çubuğu yoktur, sayısı 0'dır.
 */
function MonthChart({ year, byMonth }: Readonly<{ year: number; byMonth: number[] }>) {
  const peak = Math.max(1, ...byMonth);
  return (
    <section aria-labelledby="months-heading">
      <h2 id="months-heading" className="mb-4 text-2xl font-semibold">Aylara göre</h2>
      <ol aria-label={`${year} yılında aylara göre biten okumalar`} className="grid grid-cols-12 items-end gap-1 sm:gap-2">
        {byMonth.map((count, i) => (
          <li key={MONTHS[i]} className="flex flex-col items-center gap-1">
            <span className="sr-only">{MONTHS[i]}: {count} okuma</span>
            <span aria-hidden="true" className="text-xs tabular-nums text-muted-foreground">{count > 0 ? count : ""}</span>
            <span aria-hidden="true" className="flex h-28 w-full items-end rounded-sm bg-muted">
              <span className="w-full rounded-sm bg-primary" style={{ height: `${(count / peak) * 100}%` }} />
            </span>
            <span aria-hidden="true" className="text-xs text-muted-foreground">{MONTHS_SHORT[i]}</span>
          </li>
        ))}
      </ol>
    </section>
  );
}

function FinishedList({ year, items, truncated }: Readonly<{ year: number; items: FinishedReading[]; truncated: boolean }>) {
  return (
    <section aria-labelledby="finished-heading">
      <h2 id="finished-heading" className="mb-4 text-2xl font-semibold">{year} yılında bitenler</h2>
      <ul className="divide-y rounded-xl border bg-card">
        {items.map((it) => (
          <li key={it.log_id} className="flex flex-wrap items-baseline justify-between gap-x-4 gap-y-1 px-4 py-3">
            <span className="min-w-0">
              {it.in_catalog ? (
                <Link to={`/books/${it.book.id}`} className="font-medium hover:underline">{it.book.title}</Link>
              ) : (
                <span className="font-medium text-muted-foreground">{it.book.title} (katalogdan kaldırıldı)</span>
              )}
              {it.book.author && <span className="text-sm text-muted-foreground"> · {it.book.author}</span>}
            </span>
            <span className="text-sm tabular-nums text-muted-foreground">{formatDay(it.ended_on)}</span>
          </li>
        ))}
      </ul>
      {truncated && (
        <p className="mt-3 text-sm text-muted-foreground">Liste ilk {items.length} okumayı gösteriyor; sayılar hepsini içerir.</p>
      )}
    </section>
  );
}
