// e2e-live/env.ts — canlı kontrolün DIŞARIDAN gelen ayarları (Faz 17C sonrası, #128).
//
// NEDEN e2e/env.ts DEĞİL: o dosya adresin localhost olmasını şart koşar ve her koşuda kendi
// kullanıcılarını açıp siler. Canlı kontrolde hesapları senaryo değil scripts/live-check.sh açar ve
// siler (rastgele parolalı, geçici bir okur ve yönetici); senaryo yalnız giriş yapar ve yazdığı tek
// incelemeyi kendi siler. İki dünyayı ayrı dosyalarda
// tutmak, e2e'nin "test verisi bırakan" senaryolarının yanlışlıkla canlıya gitmesini de engeller:
// `npm run e2e` bu klasörü hiç görmez (playwright.config.ts testDir: ./e2e).
//
// PAROLALAR: yalnız ortam değişkeninden gelir (koşu başında üretilir); rapora ya da trace'e yazılmaz
// (playwright.live.config.ts trace ve ekran görüntüsünü kapatır).

/** Sınanacak site. Varsayılan YOK: hangi siteye yazıldığı her koşuda açıkça söylenir. */
export const BASE_URL = requiredEnv("LIVE_BASE_URL");

// Secure refresh çerezi düz http'de yalnız localhost'ta taşınır (bkz. e2e/env.ts). Başka bir http
// adresinde her adım "oturum yok" gibi davranır; ayrıca parolayı şifresiz göndermiş oluruz.
const url = new URL(BASE_URL);
if (url.protocol !== "https:" && url.hostname !== "localhost") {
  throw new Error(`LIVE_BASE_URL https olmalı (yerel deneme için yalnız http://localhost): ${url.origin}`);
}

/**
 * İncelemenin yazılıp silineceği, okurun okuyup bitireceği kitabın sayfası. Canlıda 1 = demo katalogdaki
 * ilk kitap. Sayfa sayısı olan bir kitap olmalı (reader.spec.ts ilerlemeyi sayfayla girer).
 */
export const BOOK_PATH = process.env.LIVE_BOOK_PATH ?? "/books/1";

/** Koşu kimliği: incelemenin ve gizleme gerekçesinin içinde yer alır; audit kaydında koşu bulunabilsin. */
export const RUN_ID = process.env.GITHUB_RUN_ID ?? `yerel-${Date.now()}`;

export const reader = () => ({ email: requiredEnv("LIVE_READER_EMAIL"), password: requiredEnv("LIVE_READER_PASSWORD") });
export const admin = () => ({ email: requiredEnv("LIVE_ADMIN_EMAIL"), password: requiredEnv("LIVE_ADMIN_PASSWORD") });

function requiredEnv(name: string): string {
  const value = process.env[name];
  if (!value) {
    throw new Error(`${name} tanımlı değil. Canlı kontrol .github/workflows/live-check.yml ile koşar (docs/PROCESS.md §6).`);
  }
  return value;
}
