import { NavLink } from "react-router-dom";
import { cn } from "../lib/utils";

/**
 * Kitaplığım'ın iki görünümü (Faz 20, K2): kitaplar ve okuma özeti. Sekmeler GERÇEK bağlantıdır
 * (role="tab" değil): her biri kendi adresinde ayrı bir sayfa, yenilemede ve paylaşılan adreste aynı
 * görünüm açılır, tarayıcının geri tuşu çalışır. Seçili olanı aria-current="page" söyler (NavLink).
 */
export function LibraryTabs() {
  const tab = ({ isActive }: { isActive: boolean }) =>
    cn(
      "-mb-px border-b-2 px-1 pb-2 text-sm font-medium transition-colors",
      isActive ? "border-primary text-foreground" : "border-transparent text-muted-foreground hover:text-foreground",
    );
  return (
    <nav aria-label="Kitaplığım görünümleri" className="flex gap-6 border-b">
      {/* end: /library/stats açıkken "Kitaplar" seçili görünmesin. */}
      <NavLink to="/library" end className={tab}>Kitaplar</NavLink>
      <NavLink to="/library/stats" className={tab}>Özet</NavLink>
    </nav>
  );
}
