// playwright.live.config.ts — YAYINDAKİ siteye karşı koşan dar kontrol (e2e-live/).
//
// NEDEN ayrı yapılandırma: `npm run e2e` (playwright.config.ts) test verisi bırakır ve canlıya karşı
// çalıştırılmaz (CLAUDE.md). Buradaki tek senaryo o kuralın yazılı istisnasıdır: geçici iki hesapla
// koşar (scripts/live-check.sh açar ve siler), yazdığı tek incelemeyi kendi siler.
// Çalıştıran: .github/workflows/live-check.yml (`npm run e2e:live`).
import { defineConfig } from "@playwright/test";

import { BASE_URL } from "./e2e-live/env";

export default defineConfig({
  testDir: "./e2e-live",
  // globalSetup YOK: hesapları iş akışı açar (scripts/live-check.sh).

  // Tek senaryo, tek worker.
  workers: 1,
  fullyParallel: false,
  forbidOnly: true,

  // Yeniden deneme YOK: her deneme iki giriş ve audit'e yeni satırlar demek. Kırmızı koşu elle yeniden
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
