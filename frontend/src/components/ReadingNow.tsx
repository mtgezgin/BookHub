import { BookOpen } from "lucide-react";
import { useState } from "react";
import { Link } from "react-router-dom";
import { ApiError } from "../api/client";
import { useLibrary, useShelfCommand, useUpdateReading } from "../api/libraryQueries";
import type { LibraryItem } from "../api/types";
import { today } from "../lib/day";
import { progressText } from "../lib/shelf";
import { BookCover } from "./BookCover";
import { ErrorBox } from "./common";
import { ReadingProgress } from "./ReadingProgress";
import { useToast } from "./toast";
import { Button } from "./ui/button";
import { Input } from "./ui/input";
import { Skeleton } from "./ui/skeleton";

/*
 * "Şu an okuyorum" şeridi (Faz 20, K1 ve K4): giriş yapmış okurun ana sayfasının en üstünde süren
 * okumaları ve tek alanlı hızlı ilerleme. AYRI parça: Home ana pakette, bu dosya ise kitaplık kancalarını
 * (api/libraryQueries.ts) getiriyor; ziyaretçi bu kodu hiç indirmez (Home onu lazy ile yükler).
 *
 * Veri Kitaplığım'ın liste ucundan (status=READING): yeni okuma ucu yok. Kitap sayfasındaki raf kontrolü
 * ilerlemeyi değiştirince liste eskir (useUpdateReading "list"i eskitir), şerit kendiliğinden tazelenir.
 */

/** Şeritte en çok bu kadar kitap; fazlası "Hepsini gör" ile Kitaplığım'da. */
export const READING_NOW_LIMIT = 5;

const READING_PARAMS = { status: "READING", limit: READING_NOW_LIMIT } as const;

export function ReadingNow({ userId }: Readonly<{ userId: number }>) {
  const library = useLibrary(userId, READING_PARAMS);
  const page = library.data;

  return (
    <section aria-labelledby="reading-now-heading" className="mb-10">
      <div className="mb-4 flex flex-wrap items-baseline justify-between gap-x-4 gap-y-1">
        <h2 id="reading-now-heading" className="text-2xl font-semibold">Şu an okuyorum</h2>
        {page && page.total > page.items.length && (
          <Link to="/library?status=READING" className="text-sm font-medium text-primary underline-offset-4 hover:underline">
            Hepsini gör ({page.total})
          </Link>
        )}
      </div>

      {/* Şeridin hatası yalnız şeridi etkiler: katalog (arama, liste) aşağıda çalışmaya devam eder. */}
      <ErrorBox error={library.error} />

      {!page && !library.error && (
        // <output>: durum bildiriminin HTML'deki kendi öğesi (örtük role="status"; App.tsx'teki gibi).
        <output aria-label="Okudukların yükleniyor" className="flex gap-4">
          <Skeleton className="h-28 w-full max-w-md" />
        </output>
      )}

      {page?.items.length === 0 && (
        <p className="rounded-xl border border-dashed px-5 py-6 text-sm text-muted-foreground">
          <BookOpen aria-hidden="true" className="mr-2 inline size-4 align-text-bottom" />
          Şu an okuduğun kitap yok. Aşağıdan bir kitap seçip sayfasında “Okumaya başla”ya basabilir ya da{" "}
          <Link to="/library?status=WANT_TO_READ" className="font-medium text-primary underline-offset-4 hover:underline">
            okumak istediklerine
          </Link>{" "}
          bakabilirsin.
        </p>
      )}

      {page && page.items.length > 0 && (
        <ul aria-label="Şu an okuduklarım" className="grid gap-4 md:grid-cols-2">
          {page.items.map((item) => (
            <li key={item.book.id}>
              <ReadingNowCard userId={userId} item={item} refreshing={library.isFetching} onStale={() => library.refetch()} />
            </li>
          ))}
        </ul>
      )}
    </section>
  );
}

/**
 * Bir süren okuma: kapak, ilerleme, hızlı ilerleme ve "Bitirdim".
 *
 * 409 akışı kitap sayfasındaki formla aynı karar (components/ShelfForms.tsx): başka bir sekmede ilerleme
 * değişmişse sunucu eski sürümü reddeder; liste yeniden okunur (yeni ilerleme ve yeni sürüm karta gelir),
 * okurun yazdığı değer alanda kalır ve ikinci basış onu YENİ sürümle gönderir. Sessiz yeniden deneme yok:
 * öteki sekmede yazılanı okur görmeden ezmek, sürümün önlemek için var olduğu kayıp güncellemedir.
 */
function ReadingNowCard({ userId, item, refreshing, onStale }: Readonly<{
  userId: number;
  item: LibraryItem;
  refreshing: boolean;
  onStale: () => Promise<unknown>;
}>) {
  const { book } = item;
  const toast = useToast();
  const update = useUpdateReading(userId, book.id);
  const command = useShelfCommand(userId, book.id);
  const [value, setValue] = useState("");
  const [conflict, setConflict] = useState(false);
  const [error, setError] = useState<string | null>(null);
  // refreshing: kayıttan sonra liste yeniden okunurken (yeni sürüm henüz kartta değil) düğmeler kapalı. Yoksa
  // art arda iki kayıtta ikincisi ESKİ sürümle gider ve okur kendi kaydı yüzünden 409 uyarısı görürdü.
  const busy = update.isPending || command.isPending || refreshing;

  // Hızlı ilerleme yalnız birimi belli okumada (K4): birim seçimi ilerlemeyi sıfırlayan bir karar, kitap
  // sayfasında yapılır. Katalogdan kalkmış kitapta komut gönderilemez (sunucu 404 döner).
  const quick = item.in_catalog && item.unit !== null && item.version !== null;
  const max = item.unit === "percent" ? 100 : (item.total_pages ?? undefined);
  const inputId = `reading-now-${book.id}`;
  const unitLabel = item.unit === "percent" ? "Yüzde" : "Sayfa";
  const saveLabel = conflict ? "Benimkini kaydet" : "Kaydet";
  const errorId = `${inputId}-error`;

  function fail(err: unknown, fallback: string) {
    if (err instanceof ApiError && err.code === "version_conflict") {
      // Önce liste: uyarı, yeni ilerleme karta geldikten sonra görünsün.
      void onStale().finally(() => setConflict(true));
    } else if (err instanceof ApiError && err.status === 404) {
      // Okuma başka bir yerde kapanmış: kart listeden düşecek.
      toast(err.message, "error");
      void onStale();
    } else {
      setError(err instanceof ApiError ? err.message : fallback);
    }
  }

  function save(e: React.FormEvent) {
    e.preventDefault();
    if (busy || item.version === null) return;
    const n = Number(value);
    if (value.trim() === "" || !Number.isInteger(n) || n < 0 || (max !== undefined && n > max)) {
      setError(max === undefined ? "0 ya da daha büyük bir tam sayı gir." : `0 ile ${max} arasında bir tam sayı gir.`);
      return;
    }
    setError(null);
    update.mutate({ version: item.version, progress: n }, {
      onSuccess: () => {
        setValue("");
        setConflict(false);
        toast("İlerlemen kaydedildi");
      },
      onError: (err) => fail(err, "Kaydedilemedi"),
    });
  }

  function finish() {
    if (busy) return;
    setError(null);
    // mutateAsync, mutate'in geri çağrıları değil: bitince liste yeniden okunur ve bu kart ekrandan kalkar;
    // TanStack, sökülmüş bileşenin mutate geri çağrılarını ÇALIŞTIRMAZ, bildirim hiç çıkmazdı.
    command.mutateAsync({ command: "finish", body: { ended_on: today() } }).then(
      () => toast(`“${book.title}” bitti`, "success", { label: "Kitaba git", to: `/books/${book.id}` }),
      (err: unknown) => fail(err, "Kitaplık güncellenemedi"),
    );
  }

  const title = item.in_catalog
    ? <Link to={`/books/${book.id}`} className="rounded-sm hover:underline">{book.title}</Link>
    : book.title;

  return (
    <article className="flex gap-4 rounded-xl border bg-card p-4 shadow-sm">
      <div className="w-20 shrink-0">
        <BookCover title={book.title} author={book.author} src={book.cover_url} className={item.in_catalog ? undefined : "opacity-50 grayscale"} />
      </div>
      <div className="flex min-w-0 flex-1 flex-col gap-2">
        <div>
          <h3 className="line-clamp-2 text-base leading-snug font-semibold">{title}</h3>
          <p className="truncate text-sm text-muted-foreground">{item.in_catalog ? book.author : "Katalogdan kaldırıldı"}</p>
        </div>
        <ReadingProgress reading={item} label={`${book.title}: okuma ilerlemen`} empty="İlerleme girilmedi" />

        {conflict && (
          <p role="alert" className="text-sm">
            İlerlemen başka bir yerde güncellenmiş: <strong>{progressText(item) ?? "ilerleme girilmemiş"}</strong>. Yazdığın
            değer duruyor; kaydedersen onun yerine geçer.
          </p>
        )}

        {quick ? (
          // noValidate: sınırı submit denetler, mesaj role="alert" (gerekçe: ShelfForms.tsx ProgressForm).
          <form noValidate onSubmit={save} className="flex flex-wrap items-end gap-2">
            <label htmlFor={inputId} className="flex flex-col gap-1 text-sm font-medium">
              {unitLabel}
              <Input
                id={inputId}
                type="number"
                inputMode="numeric"
                min={0}
                max={max}
                value={value}
                onChange={(e) => setValue(e.target.value)}
                // Görünen etiket kısa ("Sayfa"); erişilebilir ad kitabı da söyler, çünkü şeritte beş alan
                // olabilir. Ad görünen metinle BAŞLAR (WCAG 2.5.3: sesle kontrol görünen metni söyler).
                aria-label={`${unitLabel}: ${book.title}`}
                aria-invalid={error !== null}
                aria-describedby={error ? errorId : undefined}
                className="w-24"
              />
            </label>
            <Button type="submit" size="sm" disabled={busy} aria-label={`${saveLabel}: ${book.title}`}>{saveLabel}</Button>
            <Button type="button" size="sm" variant="outline" disabled={busy} aria-label={`Bitirdim: ${book.title}`} onClick={finish}>Bitirdim</Button>
          </form>
        ) : (
          item.in_catalog && (
            <Link to={`/books/${book.id}`} className="self-start text-sm font-medium text-primary underline-offset-4 hover:underline">
              İlerleme gir
            </Link>
          )
        )}
        {error && <p id={errorId} role="alert" className="text-sm text-destructive">{error}</p>}
      </div>
    </article>
  );
}
