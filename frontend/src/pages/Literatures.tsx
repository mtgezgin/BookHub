import { Globe } from "lucide-react";
import { Link } from "react-router-dom";
import { useLiteratures } from "../api/queries";
import { ErrorBox, PageTitle } from "../components/common";
import { EmptyState } from "../components/EmptyState";
import { Skeleton } from "../components/ui/skeleton";

/**
 * Edebiyatlar listesi (Faz 19B): her edebiyat adı, açıklaması, yazar ve kitap sayısıyla; ada göre.
 * Sunucu yalnız yayında kitabı olan yazarı bulunan edebiyatları verir; sayfalama yok (liste kısa).
 */
export function Literatures() {
  const query = useLiteratures();
  const items = query.data;

  return (
    <div className="mx-auto max-w-5xl">
      <PageTitle title="Edebiyatlar" />
      <header className="flex flex-col gap-2">
        <h1 className="text-3xl font-semibold sm:text-4xl">Edebiyatlar</h1>
        <p className="max-w-2xl text-muted-foreground">Yazarlar, yazdıkları geleneğe göre. Bir edebiyatı seç; yazarlarını ve kitaplarını gör.</p>
      </header>

      <ErrorBox error={query.error} className="mt-6" />

      {!items && !query.error && (
        <div role="status" aria-label="Edebiyatlar yükleniyor" className="mt-8 grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
          {Array.from({ length: 6 }, (_, i) => <Skeleton key={i} className="h-32" />)}
        </div>
      )}

      {items?.length === 0 && (
        <EmptyState icon={Globe} title="Henüz edebiyat yok" className="mt-8">
          Yazarlar bir edebiyata bağlandıkça burada listelenir.
        </EmptyState>
      )}

      {items && items.length > 0 && (
        <ul aria-label="Edebiyatlar" className="mt-8 grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
          {items.map((l) => (
            <li key={l.id}>
              {/* Kartın tamamı tek bağlantı: içinde başka etkileşimli öğe yok. */}
              <Link
                to={`/literatures/${l.slug}`}
                className="flex h-full flex-col gap-2 rounded-xl border bg-card p-5 text-card-foreground shadow-sm transition-colors hover:border-primary/50 hover:bg-accent/40"
              >
                <h2 className="text-xl font-semibold">{l.name}</h2>
                {l.description && <p className="text-sm text-muted-foreground">{l.description}</p>}
                <p className="mt-auto pt-2 text-sm tabular-nums">{l.author_count} yazar · {l.book_count} kitap</p>
              </Link>
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}
