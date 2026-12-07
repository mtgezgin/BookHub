import { useState } from "react";
import { Link, useParams } from "react-router-dom";
import { ApiError } from "../api/client";
import { useLiterature, useLiteratureAuthors, useLiteratureBooks } from "../api/queries";
import { BookCard } from "../components/BookCard";
import { ErrorBox, PageTitle } from "../components/common";
import { NotFound } from "../components/NotFound";
import { Skeleton } from "../components/ui/skeleton";
import { useLibraryStatuses } from "../components/useLibraryStatuses";
import { Pager, usePageView } from "../components/usePaged";

/** Sayfa başına yazar: üç sütunda on altı satır. Demo katalogda en kalabalık edebiyat 9 yazarlı. */
const AUTHOR_PAGE_SIZE = 48;
/** Sayfa başına kitap: yazar sayfasıyla aynı (6 sütunlu ızgarada dört satır). */
const BOOK_PAGE_SIZE = 24;

/**
 * Edebiyat sayfası (Faz 19B): ad, açıklama, yazarlar (ada göre) ve yayındaki kitaplar (en yeni önce).
 * Başka bir edebiyata geçince bileşen yeniden kurulur (key): iki listenin sayfa numarası yenisinde kalmaz.
 */
export function LiteraturePage() {
  const { slug = "" } = useParams();
  return <LiteratureView key={slug} slug={slug} />;
}

function LiteratureView({ slug }: Readonly<{ slug: string }>) {
  const [authorOffset, setAuthorOffset] = useState(0);
  const [bookOffset, setBookOffset] = useState(0);
  const literatureQuery = useLiterature(slug);
  const literature = literatureQuery.data;
  // Edebiyat bilinmeden listeler istenmez: olmayan adreste iki 404 isteği daha gitmesin.
  const known = literature !== undefined;
  const authorsQuery = useLiteratureAuthors(slug, { limit: AUTHOR_PAGE_SIZE, offset: authorOffset }, known);
  const booksQuery = useLiteratureBooks(slug, { limit: BOOK_PAGE_SIZE, offset: bookOffset }, known);
  const authors = usePageView(authorsQuery, authorOffset, setAuthorOffset);
  const books = usePageView(booksQuery, bookOffset, setBookOffset);
  const statuses = useLibraryStatuses((books.page?.items ?? []).map((b) => b.id));

  if (!literature) {
    const error = literatureQuery.error;
    if (error instanceof ApiError && error.status === 404) {
      return <NotFound title="Edebiyat bulunamadı">Bu edebiyat katalogda yok ya da yayında kitabı olan yazarı kalmadı.</NotFound>;
    }
    if (error) return <><PageTitle title="Edebiyat yüklenemedi" /><ErrorBox error={error} /></>;
    return (
      <>
        <PageTitle title="Yükleniyor" />
        {/* <output>: örtük role="status" (Sonar S6819). */}
        <output aria-label="Edebiyat yükleniyor" className="mx-auto flex max-w-5xl flex-col gap-3">
          <Skeleton className="h-9 w-1/2" />
          <Skeleton className="h-4 w-1/4" />
          <Skeleton className="h-20 w-full" />
        </output>
      </>
    );
  }

  return (
    <article aria-labelledby="literature-name" className="mx-auto max-w-5xl">
      <PageTitle title={literature.name} />
      <header className="flex flex-col gap-2">
        <p className="text-sm">
          <Link to="/literatures" className="font-medium text-primary underline-offset-4 hover:underline">← Edebiyatlar</Link>
        </p>
        <h1 id="literature-name" className="text-3xl font-semibold sm:text-4xl">{literature.name}</h1>
        <p className="text-sm text-muted-foreground tabular-nums">{literature.author_count} yazar · {literature.book_count} kitap</p>
        {/* Açıklama düz metindir ve React'te METİN olarak basılır (ham HTML yasağı, CLAUDE.md). */}
        {literature.description && <p className="mt-2 max-w-3xl text-lg leading-relaxed whitespace-pre-wrap">{literature.description}</p>}
      </header>

      <section aria-labelledby="literature-authors-heading" className="mt-10">
        <h2 id="literature-authors-heading" className="text-2xl font-semibold">Yazarlar</h2>
        <ErrorBox error={authorsQuery.error} className="mt-4" />
        <ul aria-label={`${literature.name}: yazarları`} className="mt-6 grid gap-x-6 gap-y-2 sm:grid-cols-2 lg:grid-cols-3">
          {authors.page?.items.map((a) => (
            <li key={a.id} className="flex items-baseline justify-between gap-3 border-b py-2">
              <Link to={`/authors/${a.slug}`} className="font-medium underline-offset-4 hover:underline">{a.name}</Link>
              <span className="shrink-0 text-sm text-muted-foreground tabular-nums">{a.book_count} kitap</span>
            </li>
          ))}
        </ul>
        {authors.showPager && authors.page && (
          <Pager page={authors.page} offset={authorOffset} onChange={setAuthorOffset} label="Yazar sayfaları" />
        )}
      </section>

      <section aria-labelledby="literature-books-heading" className="mt-12">
        <h2 id="literature-books-heading" className="text-2xl font-semibold">Kitaplar</h2>
        <ErrorBox error={booksQuery.error} className="mt-4" />
        <ul aria-label={`${literature.name}: kitapları`} className="mt-6 grid grid-cols-2 gap-x-4 gap-y-8 sm:grid-cols-3 lg:grid-cols-6">
          {books.page?.items.map((b) => <li key={b.id}><BookCard book={b} headingLevel="h3" status={statuses[b.id]} /></li>)}
        </ul>
        {books.showPager && books.page && (
          <Pager page={books.page} offset={bookOffset} onChange={setBookOffset} label="Kitap sayfaları" />
        )}
      </section>
    </article>
  );
}
