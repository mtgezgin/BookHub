import { useState } from "react";
import { useAdminBook, useAuthorSearch, useCreateAuthor, useSetBookAuthors } from "../../api/adminQueries";
import type { AdminBook, AuthorRef } from "../../api/types";
import { ErrorBox } from "../../components/common";
import { Button } from "../../components/ui/button";
import { Dialog, DialogClose, DialogContent, DialogDescription, DialogTitle } from "../../components/ui/dialog";
import { Input } from "../../components/ui/input";

/**
 * Yazar çözme diyaloğu (Faz 19A, spec K3). Okurun önerdiği kitabın yazar metninde kayıtlı olmayan bir ad
 * varsa onay 409 `authors_required` alır; moderasyon ekranı o zaman bu diyaloğu açar. İki yol:
 *
 *  1. Ad doğru ve yazar gerçekten yeni: "Yeni yazar olarak aç". Bütün adlar kayıtlı olunca kitap
 *     onaylanabilir (sunucu onayda metni yeniden eşler).
 *  2. Ad yanlış ya da başka bir yazımla yazılmış: var olan yazarları ara, sırayla seç, kaydet. Kitabın
 *     yazar metni seçilen kayıtlardan yeniden üretilir.
 *
 * Diyalog hangi adların kayıtlı olmadığını kitabın yönetici görünümünden okur (`unmatched_authors`);
 * yazar açıldıkça o görünüm yenilenir ve liste kısalır.
 */
export function AuthorResolver({ book, onClose, onApprove }: Readonly<{
  book: AdminBook | null;
  onClose: () => void;
  /** Yazarlar hazır olunca "Onayla": onayı moderasyon ekranı yeniden dener. */
  onApprove: (book: AdminBook) => void;
}>) {
  return (
    <Dialog open={book !== null} onOpenChange={(open) => !open && onClose()}>
      <DialogContent>
        {/* key: başka bir kitap için açılınca arama kutusu ve seçilenler sıfırdan başlar. */}
        {book && <Resolver key={book.id} book={book} onApprove={onApprove} />}
      </DialogContent>
    </Dialog>
  );
}

function Resolver({ book, onApprove }: Readonly<{ book: AdminBook; onApprove: (book: AdminBook) => void }>) {
  const detail = useAdminBook(book.id);
  const createAuthor = useCreateAuthor();
  const setAuthors = useSetBookAuthors(book.id);
  const [search, setSearch] = useState("");
  const [chosen, setChosen] = useState<AuthorRef[]>([]);
  const results = useAuthorSearch(search);

  const unmatched = detail.data?.unmatched_authors;
  const ready = unmatched?.length === 0;
  const busy = createAuthor.isPending || setAuthors.isPending;
  const error = createAuthor.error ?? setAuthors.error ?? detail.error ?? results.error;
  const candidates = (results.data?.items ?? []).filter((a) => !chosen.some((c) => c.id === a.id));

  return (
    <div className="flex flex-col gap-4">
      <DialogTitle>“{book.title}”: yazar kayıtlı değil</DialogTitle>
      <DialogDescription>
        Yayındaki her kitap bir yazar kaydına bağlı olmalı. Önerideki yazar metni: <strong className="font-medium text-foreground">{book.author}</strong>
      </DialogDescription>
      <ErrorBox error={error} />

      {/* <output> (örtük role="status"): yazar açıldıkça listenin kısaldığını ve sonunda hazır olduğunu ekran
          okuyucu duyar. İçinde yalnız satır içi öğe olabilir; o yüzden <p> değil blok <span>. */}
      <output className="block">
        {unmatched === undefined && !detail.error && <span className="block text-sm text-muted-foreground">Yazarlar denetleniyor…</span>}
        {ready && <span className="block text-sm">Yazarlar hazır: kitap onaylanabilir.</span>}
        {unmatched && unmatched.length > 0 && (
          <span className="block text-sm text-muted-foreground">Kayıtlı olmayan {unmatched.length} ad var.</span>
        )}
      </output>

      {unmatched && unmatched.length > 0 && (
        <>
          <ul aria-label="Kayıtlı olmayan yazar adları" className="flex flex-col gap-2">
            {unmatched.map((name) => (
              <li key={name} className="flex items-center justify-between gap-3 rounded-md border p-3">
                <span className="min-w-0 break-words font-medium">{name}</span>
                <Button size="sm" variant="outline" disabled={busy} onClick={() => createAuthor.mutate(name)}>Yeni yazar olarak aç</Button>
              </li>
            ))}
          </ul>

          <section aria-labelledby="pick-authors-heading" className="flex flex-col gap-2 border-t pt-4">
            <h3 id="pick-authors-heading" className="text-sm font-semibold">Ya da var olan yazarları seç</h3>
            <p className="text-sm text-muted-foreground">Ad yanlış ya da başka bir yazımla yazılmışsa. Seçtiğin sıra kapaktaki sıra olur.</p>
            <Input aria-label="Yazar ara" value={search} onChange={(e) => setSearch(e.target.value)} placeholder="En az iki harf…" maxLength={100} />
            {search.trim().length >= 2 && results.data && candidates.length === 0 && (
              <p className="text-sm text-muted-foreground">Eşleşen yazar yok.</p>
            )}
            {candidates.length > 0 && (
              <ul aria-label="Bulunan yazarlar" className="flex flex-col gap-1">
                {candidates.map((a) => (
                  <li key={a.id} className="flex items-center justify-between gap-3">
                    <span className="min-w-0 break-words">{a.name}</span>
                    <Button size="sm" variant="ghost" aria-label={`Seç: ${a.name}`} onClick={() => setChosen((c) => [...c, a])}>Seç</Button>
                  </li>
                ))}
              </ul>
            )}
            {chosen.length > 0 && (
              <>
                <ol aria-label="Seçilen yazarlar" className="flex list-decimal flex-col gap-1 pl-5">
                  {chosen.map((a) => (
                    <li key={a.id}>
                      <span className="flex items-center justify-between gap-3">
                        <span className="min-w-0 break-words">{a.name}</span>
                        <Button size="sm" variant="ghost" aria-label={`Çıkar: ${a.name}`} onClick={() => setChosen((c) => c.filter((x) => x.id !== a.id))}>Çıkar</Button>
                      </span>
                    </li>
                  ))}
                </ol>
                <Button className="self-start" size="sm" disabled={busy} onClick={() => setAuthors.mutate(chosen.map((a) => a.id))}>
                  Seçilenleri kitabın yazarları yap
                </Button>
              </>
            )}
          </section>
        </>
      )}

      <div className="flex justify-end gap-2">
        <DialogClose asChild>
          <Button type="button" variant="outline">Kapat</Button>
        </DialogClose>
        <Button type="button" disabled={!ready || busy} onClick={() => onApprove(book)}>Onayla</Button>
      </div>
    </div>
  );
}
