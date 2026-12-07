import { useState } from "react";
import { Link, useParams } from "react-router-dom";
import { ApiError } from "../api/client";
import { useAuthor, useAuthorBooks } from "../api/queries";
import { BookCard } from "../components/BookCard";
import { ErrorBox, PageTitle } from "../components/common";
import { NotFound } from "../components/NotFound";
import { Skeleton } from "../components/ui/skeleton";
import { useLibraryStatuses } from "../components/useLibraryStatuses";
import { Pager, usePageView } from "../components/usePaged";

/** Sayfa başına kitap: 6 sütunlu ızgarada dört satır. */
const PAGE_SIZE = 24;

/**
 * Yazar sayfası (Faz 19A): ad, biyografi ve yazarın yayındaki kitapları. Başka bir yazara geçince
 * bileşen yeniden kurulur (key): önceki yazarın sayfa numarası ve kitapları yenisinde kalmaz.
 */
export function AuthorPage() {
  const { slug = "" } = useParams();
  return <AuthorView key={slug} slug={slug} />;
}

function AuthorView({ slug }: Readonly<{ slug: string }>) {
  const [offset, setOffset] = useState(0);
  const authorQuery = useAuthor(slug);
  const author = authorQuery.data;
  // Yazar bilinmeden kitaplar istenmez: olmayan adreste ikinci bir 404 isteği gitmesin.
  const booksQuery = useAuthorBooks(slug, { limit: PAGE_SIZE, offset }, author !== undefined);
  const { page, showPager } = usePageView(booksQuery, offset, setOffset);
  const statuses = useLibraryStatuses((page?.items ?? []).map((b) => b.id));

  if (!author) {
    const error = authorQuery.error;
    if (error instanceof ApiError && error.status === 404) {
      return <NotFound title="Yazar bulunamadı">Bu yazar katalogda yok ya da yayında kitabı kalmadı.</NotFound>;
    }
    if (error) return <><PageTitle title="Yazar yüklenemedi" /><ErrorBox error={error} /></>;
    return (
      <>
        <PageTitle title="Yükleniyor" />
        <div role="status" aria-label="Yazar yükleniyor" className="mx-auto flex max-w-5xl flex-col gap-3">
          <Skeleton className="h-9 w-1/2" />
          <Skeleton className="h-4 w-1/4" />
          <Skeleton className="h-20 w-full" />
        </div>
      </>
    );
  }

  return (
    <article aria-labelledby="author-name" className="mx-auto max-w-5xl">
      <PageTitle title={author.name} />
      <header className="flex flex-col gap-2">
        <h1 id="author-name" className="text-3xl font-semibold sm:text-4xl">{author.name}</h1>
        <p className="text-sm text-muted-foreground">
          <span>{author.book_count} kitap</span>
          {author.literature && (
            <>
              {" · "}
              <Link to={`/literatures/${author.literature.slug}`} className="font-medium text-foreground underline-offset-4 hover:underline">
                {author.literature.name}
              </Link>
            </>
          )}
        </p>
        {/* Biyografi düz metindir ve React'te METİN olarak basılır (ham HTML yasağı, CLAUDE.md). */}
        {author.bio && <p className="mt-2 max-w-3xl text-lg leading-relaxed whitespace-pre-wrap">{author.bio}</p>}
      </header>

      <section aria-labelledby="author-books-heading" className="mt-10">
        <h2 id="author-books-heading" className="text-2xl font-semibold">Kitapları</h2>
        <ErrorBox error={booksQuery.error} className="mt-4" />
        <ul aria-label={`${author.name}: kitapları`} className="mt-6 grid grid-cols-2 gap-x-4 gap-y-8 sm:grid-cols-3 lg:grid-cols-6">
          {page?.items.map((b) => <li key={b.id}><BookCard book={b} headingLevel="h3" status={statuses[b.id]} /></li>)}
        </ul>
        {showPager && page && <Pager page={page} offset={offset} onChange={setOffset} />}
      </section>
    </article>
  );
}
