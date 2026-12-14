import { useEffect, useState } from "react";
import { Link } from "react-router-dom";
import { PageTitle } from "../components/common";
import { Card } from "../components/ui/card";
import { FEEDBACK_URL, SOURCE_URL } from "../lib/site";

const LINK = "font-medium text-primary underline-offset-4 hover:underline";
// Sunucunun yazdığı derleme kimliği (Dockerfile: NF_GIT_SHA → /version.txt). Kısa ya da tam commit özeti;
// başka bir şey gelirse (yerelde dosya yok, ağ geçidi hata sayfası) gösterilmez.
const COMMIT = /^[0-9a-f]{7,40}$/;

/** Yayındaki sürüm: /version.txt'ten okunur. Bilinmiyorsa null; sayfa yine açılır. */
function useDeployedCommit(): string | null {
  const [commit, setCommit] = useState<string | null>(null);
  useEffect(() => {
    const ctrl = new AbortController();
    fetch("/version.txt", { signal: ctrl.signal, cache: "no-store" })
      .then((res) => (res.ok ? res.text() : ""))
      .then((text) => {
        const value = text.trim();
        if (COMMIT.test(value)) setCommit(value);
      })
      // Sürüm süs bilgisi: okunamazsa satır görünmez, hata kutusu çıkmaz.
      .catch(() => {});
    return () => ctrl.abort();
  }, []);
  return commit;
}

/** Hakkında (UX-04'ün ilk yarısı, #185 K3): site ne, bugün ne yapılabiliyor, nereye yazılır. */
export function About() {
  const commit = useDeployedCommit();
  return (
    <Card className="mx-auto mt-4 w-full max-w-2xl p-6 sm:mt-10 sm:p-8">
      <PageTitle title="Hakkında" />
      <article className="flex flex-col gap-4 leading-relaxed">
        <h1 className="text-2xl font-semibold sm:text-3xl">BookHub hakkında</h1>
        <p>
          BookHub, okuduğun kitapları takip etmen ve başka okurların puanlarına, yorumlarına bakarak
          sıradakini seçmen için bir kitap sitesi.
        </p>
        <h2 className="mt-2 text-xl font-semibold">Neler yapabilirsin</h2>
        <ul className="list-disc space-y-1 pl-5">
          <li>Katalogda başlık ya da yazara göre ara; yazarları ve edebiyat geleneklerini gez.</li>
          <li>Kitapları kitaplığına ekle: okumak istiyorum, okuyorum, okudum, yarım bıraktım.</li>
          <li>Okurken hangi sayfada olduğunu işle; bitirince puan ver, inceleme ve yorum yaz.</li>
          <li>Yıl içinde kaç kitap bitirdiğini ve hangi aylarda okuduğunu okuma özetinde gör.</li>
          <li>Katalogda olmayan bir kitabı öner; bir yönetici onaylayınca herkes görür.</li>
        </ul>
        <h2 className="mt-2 text-xl font-semibold">Bugünkü durum</h2>
        <p>
          BookHub bir öğrenme projesi ve şimdilik demo: e-posta adresi doğrulanmaz, veriler silinebilir. Başka bir
          yerde kullandığın parolayı burada kullanma.
        </p>
        <h2 className="mt-2 text-xl font-semibold">Geri bildirim ve kaynak kod</h2>
        <p>
          Bir hata gördüysen ya da bir isteğin varsa{" "}
          <a href={FEEDBACK_URL} className={LINK}>GitHub'da bir kayıt aç</a>. GitHub hesabı gerekir ve yazdığın
          herkese açık görünür; kişisel bilgi yazma.
        </p>
        <p>
          Sitenin bütün kodu açık: <a href={SOURCE_URL} className={LINK}>GitHub'da BookHub</a> (MIT lisansı).
        </p>
        {commit && (
          <p className="text-sm text-muted-foreground">
            Yayındaki sürüm:{" "}
            <a href={`${SOURCE_URL}/commit/${commit}`} className={LINK}>
              <code>{commit.slice(0, 7)}</code>
            </a>
          </p>
        )}
        <p>
          <Link to="/" className={LINK}>Kataloğa dön</Link>
        </p>
      </article>
    </Card>
  );
}
