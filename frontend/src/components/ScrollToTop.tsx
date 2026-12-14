import { useLayoutEffect } from "react";
import { useLocation, useNavigationType } from "react-router-dom";

/**
 * Sayfa (yol) değişince görünümü en üste alır; kaydırma konumu TEK yerde yönetilir (REVIEW_FEEDBACK F40,
 * #185 K4).
 *
 * Neden: tam sayfa yüklemesinde tarayıcı konumu kendisi sıfırlar; tek sayfalı uygulamada bağlantıya basmak
 * sayfayı yeniden yüklemediği için konum yeni sayfaya taşınıyordu. Canlıda ölçüldü (390 px): kitap sayfasının
 * dibinden logoya basınca ana sayfa 2.248 px aşağıda açıldı; ana sayfadan bir kitaba geçince kitap sayfası
 * 536 px'te açıldı (sayfanın kendi scrollTo'su, içerik yüklenmeden çalıştığı için yetmiyordu).
 *
 * - Yalnız YOL değişince: aynı sayfada arama, tür ya da sıra değişince (adresin `?` kısmı) okur olduğu yerde
 *   kalır; yalnız `#` değişince (İçeriğe atla) de.
 * - Geri/ileri (POP) hariç: tarayıcı eski konumu kendisi geri getirir (yerelde ölçüldü: kısa bir kitap
 *   sayfasından dönüşte de doğru). İlk açılış da POP sayılır; yenilemede tarayıcının davranışı geçerli.
 * - useLayoutEffect: yeni sayfa ekrana çizilmeden önce çalışır; eski konumda bir kare görünmez.
 */
export function ScrollToTop() {
  const { pathname } = useLocation();
  const navigationType = useNavigationType();
  useLayoutEffect(() => {
    if (navigationType === "POP") return;
    // Süslü parantez şart: yeni Chromium'da scrollTo bir Promise döndürüyor; etki onu döndürseydi React
    // ayrılırken Promise'i temizlik fonksiyonu sanıp çağırır, uygulama boş ekranla çökerdi.
    window.scrollTo(0, 0);
    // navigationType bilerek bağımlılık değil: geri tuşundan sonraki ilk süzgeç değişikliği (PUSH, yol aynı)
    // görünümü başa atmasın. Karar yalnız yol değiştiği anda, o gezinmenin türüyle verilir.
  }, [pathname]);
  return null;
}
