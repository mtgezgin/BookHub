import { Fragment } from "react";
import { Link } from "react-router-dom";
import { useAuthorBooks, useAuthorLiteratures } from "../api/queries";
import type { AuthorRef } from "../api/types";
import { BookCard } from "./BookCard";
import { useLibraryStatuses } from "./useLibraryStatuses";

/**
 * Kitabın yazarları (Faz 19A): her yazar kendi sayfasına bağlantı, kapaktaki sırayla. Yazar kaydı
 * yoksa (kayda bağlanmamış kitap ya da yayın sırasında eski API) `fallback` metni yazılır: kitabın
 * `author` alanı her zaman doludur.
 */
export function AuthorLinks({ authors, fallback }: Readonly<{ authors: AuthorRef[] | undefined; fallback: string }>) {
  if (!authors || authors.length === 0) return <>{fallback}</>;
  return (
    <>
      {authors.map((a, i) => (
        <Fragment key={a.id}>
          {i > 0 && ", "}
          <Link to={`/authors/${a.slug}`} className="font-medium text-foreground underline-offset-4 hover:underline">{a.name}</Link>
        </Fragment>
      ))}
    </>
  );
}

/**
 * Kitabın yazarlarının edebiyatları (Faz 19B): meta satırının sonunda, edebiyat sayfasına bağlantı.
 * Yardımcı içerik: yazar edebiyatsızsa ya da sorgu başarısızsa hiçbir şey çizilmez. Kendi ayracını
 * (" · ") kendisi yazar; çağıran boş durumda ayraç bırakmaz.
 */
export function AuthorLiteratures({ authors }: Readonly<{ authors: AuthorRef[] | undefined }>) {
  const literatures = useAuthorLiteratures(authors ?? []);
  return (
    <>
      {literatures.map((l) => (
        <Fragment key={l.slug}>
          {" · "}
          <Link to={`/literatures/${l.slug}`} className="underline-offset-4 hover:text-foreground hover:underline">{l.name}</Link>
        </Fragment>
      ))}
    </>
  );
}

/** Şeritte gösterilen en çok kitap; bir fazlası istenir (bu kitabın kendisi çıkınca şerit eksik kalmasın). */
const STRIP_SIZE = 6;

/**
 * "Yazarın diğer kitapları" şeridi (Faz 19A, DISC-05): yazarın yayındaki öteki kitaplarından en çok
 * altısı ve yazar sayfasına bağlantı. Yardımcı içerik: yazarın başka kitabı yoksa ya da sorgu başarısız
 * olursa bölüm hiç çizilmez, hata gösterilmez ("aynı türden kitaplar"daki kural).
 *
 * Ortak yazarlı kitapta şerit İLK yazar içindir ve başlık onun adını taşır; öteki yazarlara kitabın
 * başındaki bağlantılardan gidilir.
 */
export function AuthorStrip({ author, bookId, sole }: Readonly<{ author: AuthorRef; bookId: number; sole: boolean }>) {
  const query = useAuthorBooks(author.slug, { limit: STRIP_SIZE + 1 });
  const others = query.data?.items.filter((b) => b.id !== bookId).slice(0, STRIP_SIZE);
  const statuses = useLibraryStatuses((others ?? []).map((b) => b.id));
  if (!others || others.length === 0) return null;

  return (
    <section aria-labelledby="author-strip-heading" className="mx-auto mt-16 max-w-5xl border-t pt-10">
      <div className="flex flex-wrap items-baseline justify-between gap-x-4 gap-y-1">
        <h2 id="author-strip-heading" className="text-2xl font-semibold">
          {sole ? "Yazarın diğer kitapları" : `${author.name}: diğer kitapları`}
        </h2>
        <Link to={`/authors/${author.slug}`} className="text-sm font-medium text-primary underline-offset-4 hover:underline">
          {author.name}: bütün kitapları
        </Link>
      </div>
      <ul className="mt-6 grid grid-cols-2 gap-x-4 gap-y-8 sm:grid-cols-3 lg:grid-cols-6">
        {others.map((b) => <li key={b.id}><BookCard book={b} headingLevel="h3" status={statuses[b.id]} /></li>)}
      </ul>
    </section>
  );
}
