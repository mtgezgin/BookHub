// visitor-ui.spec.ts — ziyaretçinin gördüğü küçük arayüz parçaları (#185, ürün incelemesi K1–K6):
// sonuçsuz aramadan öneriye geçiş, karşılama, alt bilgi ve Hakkında, sayfa geçişinde kaydırma,
// 320/360/390 px'te yatay taşma. Girişli okurun başlığı dolu öneri formu library.spec'te (giriş paylaşılır).
// RATE LIMIT BÜTÇESİ: 0 login/register (giriş yok). Tablo: e2e/helpers.ts.
import AxeBuilder from "@axe-core/playwright";
import { expect, test, type Page } from "@playwright/test";

import { expectNoHorizontalOverflow, topbar } from "./helpers";

/** Katalogda hiçbir kitaba uymayan arama metni. */
const NO_MATCH = "Katalogda olmayan bir kitap";
/**
 * Demo katalogda (backend/scripts/demo_seed.sql) uzun bir kitap sayfası: 390 px'te sayfa kaydırılabilir
 * uzunlukta. Başlığı tek bir uzun kelime: 320 px'te satıra sığmıyordu (8 px taşma, #185 K6).
 */
const LONG_BOOK = "Tutunamayanlar";

const scrollY = (page: Page) => page.evaluate(() => window.scrollY);

/** axe: WCAG 2.1 A/AA ihlali yok. Renk geçişleri bitmeden ölçülmesin diye hareket kapalı. */
async function expectNoA11yViolations(page: Page, what: string) {
  await page.emulateMedia({ reducedMotion: "reduce" });
  const result = await new AxeBuilder({ page }).withTags(["wcag2a", "wcag2aa", "wcag21a", "wcag21aa"]).analyze();
  expect(result.violations, `${what}: erişilebilirlik ihlali olmamalı`).toEqual([]);
}

async function openLongBook(page: Page) {
  await page.goto(`/?q=${encodeURIComponent(LONG_BOOK)}`);
  await page.getByRole("list", { name: "Kitaplar" }).getByRole("link", { name: LONG_BOOK, exact: true }).click();
  await expect(page.getByRole("heading", { name: LONG_BOOK, level: 1 })).toBeVisible();
}

test("sonuçsuz arama: 'Kitap öner' bağlantısı var, ziyaretçiyi girişe götürür; sayfa axe temiz", async ({ page }) => {
  await page.goto(`/?q=${encodeURIComponent(NO_MATCH)}`);
  await expect(page.getByRole("heading", { name: "Sonuç bulunamadı" })).toBeVisible();
  await expectNoA11yViolations(page, "sonuçsuz arama");
  await page.getByRole("link", { name: "Kitap öner" }).click();
  // Girişten sonra aynı forma dönüş (adresin ? kısmı dahil) birim testlerde: App.test, Auth.test.
  await expect(page).toHaveURL(/\/login$/);
});

test("ziyaretçi karşılaması kayda, alt bilgideki Hakkında sayfasına götürür", async ({ page }) => {
  await page.goto("/");
  await expect(page.getByRole("link", { name: "Hesap aç" })).toHaveAttribute("href", "/register");

  const footer = page.getByRole("contentinfo");
  await expect(footer.getByRole("link", { name: "Geri bildirim (GitHub)" })).toHaveAttribute(
    "href",
    "https://github.com/mtgezgin/BookHub/issues/new/choose",
  );
  await expect(footer.getByRole("link", { name: "Kaynak kod" })).toBeVisible();
  await footer.getByRole("link", { name: "Hakkında" }).click();
  await expect(page.getByRole("heading", { name: "BookHub hakkında", level: 1 })).toBeVisible();
  await expectNoA11yViolations(page, "Hakkında");
});

test("sayfa geçişinde yeni sayfa en üstte açılır; geri tuşu eski konumu korur", async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 844 });
  await openLongBook(page);
  await page.evaluate(() => window.scrollTo(0, document.documentElement.scrollHeight));
  await expect.poll(() => scrollY(page)).toBeGreaterThan(300);
  const bottom = await scrollY(page);

  // Canlıda ölçülen hata: kitap sayfasının dibinden logoya basınca ana sayfa aşağıda açılıyordu.
  await topbar(page).getByRole("link", { name: "BookHub" }).click();
  await expect(page.getByRole("heading", { name: "Bir sonraki kitabını bul" })).toBeVisible();
  await expect.poll(() => scrollY(page)).toBe(0);

  // Geri: tarayıcı kitap sayfasındaki konumu geri getirir (ScrollToTop geri/ileriye dokunmaz).
  await page.goBack();
  await expect(page.getByRole("heading", { name: LONG_BOOK, level: 1 })).toBeVisible();
  await expect.poll(async () => Math.abs((await scrollY(page)) - bottom)).toBeLessThanOrEqual(2);

  // Aynı sayfada yalnız süzgeç değişince konum yerinde kalır.
  await page.goto("/");
  await page.evaluate(() => window.scrollTo(0, 250));
  await expect.poll(() => scrollY(page)).toBe(250);
  await page.getByRole("group", { name: "Türler" }).getByRole("button").nth(1).click();
  await expect(page).toHaveURL(/[?&]genre=/);
  expect(await scrollY(page)).toBe(250);
});

for (const width of [320, 360, 390]) {
  test(`${width} px: ziyaretçi sayfalarında yatay taşma yok`, async ({ page }) => {
    await page.setViewportSize({ width, height: 800 });
    for (const path of ["/", `/?q=${encodeURIComponent(NO_MATCH)}`, "/literatures", "/about", "/login", "/register"]) {
      await page.goto(path);
      await expect(page.getByRole("main")).not.toBeEmpty();
      await expect(page.getByRole("contentinfo")).toBeVisible();
      await expectNoHorizontalOverflow(page);
    }
    await openLongBook(page);
    await expectNoHorizontalOverflow(page);
  });
}
