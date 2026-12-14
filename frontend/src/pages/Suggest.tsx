import { useState } from "react";
import { useSearchParams } from "react-router-dom";
import { api } from "../api/client";
import { ErrorBox, PageTitle } from "../components/common";
import { Alert } from "../components/ui/alert";
import { Button } from "../components/ui/button";
import { Card } from "../components/ui/card";
import { Input, Textarea } from "../components/ui/input";
import { Label } from "../components/ui/label";

/** Kullanıcı önerisi: kitap PENDING doğar, admin onaylayana kadar listede görünmez. */
export function Suggest() {
  // Sonuçsuz aramadan gelindiyse (Home → "Kitap öner", #185 K1) başlık arama metniyle dolu açılır. Yalnız
  // ilk değer: alan bundan sonra okurundur. maxLength formdakiyle aynı; uzun adres alanı taşırmasın.
  const [params] = useSearchParams();
  const initialTitle = (params.get("title") ?? "").trim().slice(0, 300);
  const [form, setForm] = useState({ title: initialTitle, author: "", description: "", year: "" });
  const [done, setDone] = useState<string | null>(null);
  const [error, setError] = useState<unknown>(null);
  const [busy, setBusy] = useState(false);
  const set = (k: keyof typeof form) => (e: React.ChangeEvent<HTMLInputElement | HTMLTextAreaElement>) =>
    setForm({ ...form, [k]: e.target.value });

  const submit = async (e: React.FormEvent) => {
    e.preventDefault();
    setError(null);
    setBusy(true);
    try {
      const b = await api.suggest({
        title: form.title,
        author: form.author,
        description: form.description || undefined,
        publication_year: form.year ? Number(form.year) : undefined,
      });
      setDone(`"${b.title}" incelemeye gönderildi. Bir yönetici onaylayınca katalogda görünecek.`);
      setForm({ title: "", author: "", description: "", year: "" });
    } catch (err) {
      setError(err);
    } finally {
      setBusy(false);
    }
  };

  return (
    <Card className="mx-auto mt-4 w-full max-w-lg p-6 sm:mt-10 sm:p-8">
      <PageTitle title="Kitap öner" />
      <form onSubmit={submit} className="flex flex-col gap-4">
        <header>
          <h1 className="text-2xl font-semibold">Kitap öner</h1>
          <p className="mt-1 text-sm text-muted-foreground">Önerin bir yönetici onaylayınca katalogda görünür.</p>
        </header>
        <Label>Başlık<Input value={form.title} onChange={set("title")} required maxLength={300} /></Label>
        <Label>Yazar<Input value={form.author} onChange={set("author")} required maxLength={200} /></Label>
        <Label>Yayın yılı<Input type="number" value={form.year} onChange={set("year")} min={1450} className="w-32" /></Label>
        <Label>Açıklama<Textarea value={form.description} onChange={set("description")} maxLength={5000} /></Label>
        <ErrorBox error={error} />
        {done && <Alert variant="success" role="status">{done}</Alert>}
        <Button type="submit" disabled={busy}>{busy ? "Gönderiliyor…" : "Öner"}</Button>
      </form>
    </Card>
  );
}
