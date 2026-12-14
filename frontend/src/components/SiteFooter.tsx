import { Link } from "react-router-dom";
import { FEEDBACK_URL, SOURCE_URL } from "../lib/site";

// min-h-6: bağlantı en az 24 px yüksekliğinde dokunma alanı (WCAG 2.5.8); metin yine satır içinde görünür.
const LINK = "inline-flex min-h-6 items-center rounded-sm underline-offset-4 hover:text-foreground hover:underline";

/**
 * Her sayfanın alt bilgisi (UX-04'ün ilk yarısı, #185 K3): sitenin ne olduğu, geri bildirim ve kaynak kod.
 * Gizlilik ve Koşullar sayfaları (LEGAL-01) ve iletişim adresi beta kapısında buraya eklenir.
 * <footer> sayfanın "contentinfo" bölgesidir; ekran okuyucu bölgeler arasında ona doğrudan atlar.
 */
export function SiteFooter() {
  return (
    <footer className="border-t">
      <div className="mx-auto flex max-w-6xl flex-wrap items-center justify-between gap-x-6 gap-y-2 px-4 py-6 text-sm text-muted-foreground sm:px-6">
        <p>BookHub · okurlar için kitap takibi</p>
        <nav aria-label="Site bilgileri">
          <ul className="flex flex-wrap gap-x-5 gap-y-1">
            <li><Link to="/about" className={LINK}>Hakkında</Link></li>
            <li><a href={FEEDBACK_URL} className={LINK}>Geri bildirim (GitHub)</a></li>
            <li><a href={SOURCE_URL} className={LINK}>Kaynak kod</a></li>
          </ul>
        </nav>
      </div>
    </footer>
  );
}
