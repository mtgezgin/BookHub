// playwright.live.config.ts — YAYINDAKİ siteye karşı koşan dar kontrol (e2e-live/).
//
// NEDEN ayrı yapılandırma: `npm run e2e` (playwright.config.ts) test verisi bırakır ve canlıya karşı
// çalıştırılmaz (CLAUDE.md). Buradaki senaryolar o kuralın yazılı istisnasıdır: ya hiçbir şey yazmazlar
// ya da geçici iki hesapla koşarlar (scripts/live-check.sh açar ve siler) ve canlıda kalıcı kayıt
// bırakmazlar (yazdığını kendi siler ya da satır hesapla birlikte silinir).
// Çalıştıran: .github/workflows/live-check.yml (`npm run e2e:live`).
import { defineConfig } from "@playwright/test";

import { BASE_URL } from "./e2e-live/env";

export default defineConfig({
  testDir: "./e2e-live",
  // globalSetup YOK: hesapları iş akışı açar (scripts/live-check.sh).

  // Tek worker: senaryolar sırayla koşar, canlıya aynı anda tek oturum yazar.
  workers: 1,
  fullyParallel: false,
  forbidOnly: true,

  // Yeniden deneme YOK: her deneme yeni girişler ve audit'e yeni satırlar demek. Kırmızı koşu elle yeniden
  // başlatılır.
  retries: 0,

  // Canlı site yerel yığından yavaş (soğuk başlangıç, uzak veritabanı).
  timeout: 120_000,
  expect: { timeout: 15_000 },

  // Yalnız satır raporu. HTML raporu, trace ve ekran görüntüsü KAPALI: çerez ve parola taşırlar,
  // bu koşunun yönetici hesabı ise gerçek sitede.
  reporter: [["list"]],
  use: {
    baseURL: BASE_URL,
    trace: "off",
    screenshot: "off",
    video: "off",
  },

  projects: [{ name: "chromium", use: { browserName: "chromium" } }],
});
