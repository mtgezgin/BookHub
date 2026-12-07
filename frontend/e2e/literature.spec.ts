// literature.spec.ts — edebiyatlar: liste, edebiyat sayfası ve yazar ile kitap sayfasından bağlantılar (Faz 19B, #144).
// RATE LIMIT BÜTÇESİ: 0 login/register (anonim). Tablo: e2e/helpers.ts.
//
// Demo veriye dayanır (make demo-seed: migration 0023 seed'den sonra yeniden uygulanır): "Rus edebiyatı"nda
// Fyodor Dostoyevski ve Lev Tolstoy, kitapları arasında "Suç ve Ceza". İddialar İÇERME üzerine (catalog.spec
// ile aynı gerekçe): demo katalog büyüyebilir.
import AxeBuilder from "@axe-core/playwright";
import { expect, test, type Page } from "@playwright/test";

const LITERATURE = "Rus edebiyatı";
const AUTHOR = "Fyodor Dostoyevski";
const BOOK = "Suç ve Ceza";

/** axe: sayfada WCAG 2.1 A/AA ihlali yok. Renk geçişleri bitmeden ölçülmesin diye hareket kapalı. */
async function expectNoA11yViolations(page: Page, what: string) {
  await page.emulateMedia({ reducedMotion: "reduce" });
  const result = await new AxeBuilder({ page }).withTags(["wcag2a", "wcag2aa", "wcag21a", "wcag21aa"]).analyze();
  expect(result.violations, `${what}: erişilebilirlik ihlali olmamalı`).toEqual([]);
}

test("edebiyatlar: menüden listeye, edebiyattan yazara ve kitaba; bağlantılar geri getirir", async ({ page }) => {
  const errors: string[] = [];
  page.on("pageerror", (err) => errors.push(err.message));

  await page.goto("/");

  await test.step("ana menü → edebiyatlar listesi", async () => {
    await page.getByRole("navigation", { name: "Ana menü" }).getByRole("link", { name: "Edebiyatlar" }).click();
    await expect(page).toHaveURL(/\/literatures$/);
    await expect(page.getByRole("heading", { name: "Edebiyatlar", level: 1 })).toBeVisible();
    const list = page.getByRole("list", { name: "Edebiyatlar" });
    const card = list.getByRole("link", { name: new RegExp(LITERATURE) });
    await expect(card).toBeVisible();
    await expect(card).toContainText(/\d+ yazar · \d+ kitap/);
    await expectNoA11yViolations(page, "edebiyatlar listesi");
    await card.click();
  });

  const authors = page.getByRole("list", { name: `${LITERATURE}: yazarları` });
  const books = page.getByRole("list", { name: `${LITERATURE}: kitapları` });

  await test.step("edebiyat sayfası yazarlarını ve kitaplarını listeler; adres paylaşılabilir", async () => {
    await expect(page).toHaveURL(/\/literatures\/rus-edebiyati$/);
    await expect(page.getByRole("heading", { name: LITERATURE, level: 1 })).toBeVisible();
    await expect(authors.getByRole("link", { name: AUTHOR, exact: true })).toBeVisible();
    await expect(authors.getByRole("link", { name: "Lev Tolstoy", exact: true })).toBeVisible();
    await expect(books.getByRole("link", { name: BOOK, exact: true })).toBeVisible();
    // Başka edebiyatın yazarı burada yok: süzme sunucuda.
    await expect(authors).not.toContainText("Oğuz Atay");
    await expectNoA11yViolations(page, "edebiyat sayfası");

    // Tam yükleme: adres doğrudan açılınca aynı sayfa gelir (NGINX SPA yönlendirmesi + API).
    await page.reload();
    await expect(page.getByRole("heading", { name: LITERATURE, level: 1 })).toBeVisible();
    await expect(authors.getByRole("link", { name: AUTHOR, exact: true })).toBeVisible();
  });

  await test.step("edebiyat → yazar sayfası; yazar sayfası edebiyata geri bağlar", async () => {
    await authors.getByRole("link", { name: AUTHOR, exact: true }).click();
    await expect(page).toHaveURL(/\/authors\/fyodor-dostoyevski$/);
    await expect(page.getByRole("heading", { name: AUTHOR, level: 1 })).toBeVisible();
    await page.getByRole("article", { name: AUTHOR }).locator("header").getByRole("link", { name: LITERATURE }).click();
    await expect(page).toHaveURL(/\/literatures\/rus-edebiyati$/);
  });

  await test.step("edebiyat → kitap; kitap sayfası yazarın edebiyatını gösterir", async () => {
    await books.getByRole("link", { name: BOOK, exact: true }).click();
    await expect(page.getByRole("heading", { name: BOOK, level: 1 })).toBeVisible();
    const header = page.getByRole("article", { name: BOOK }).locator("header");
    await header.getByRole("link", { name: LITERATURE }).click();
    await expect(page).toHaveURL(/\/literatures\/rus-edebiyati$/);
    await expect(page.getByRole("heading", { name: LITERATURE, level: 1 })).toBeVisible();
  });

  await test.step("olmayan edebiyat adresi bulunamadı ekranı verir", async () => {
    await page.goto("/literatures/boyle-bir-edebiyat-yok");
    await expect(page.getByRole("heading", { name: "Edebiyat bulunamadı", level: 1 })).toBeVisible();
  });

  expect(errors, "sayfalarda yakalanmamış hata olmamalı").toEqual([]);
});

test("edebiyatlar: dar ekranda ziyaretçi ana sayfadaki bağlantıyla ulaşır", async ({ page }) => {
  await page.setViewportSize({ width: 360, height: 740 });
  await page.goto("/");
  // Üst çubukta bağlantı gizli (sığmıyor); yol ana sayfadaki cümle.
  await expect(page.getByRole("navigation", { name: "Ana menü" }).getByRole("link", { name: "Edebiyatlar" })).toBeHidden();
  await page.getByRole("link", { name: "edebiyatlara göz at" }).click();
  await expect(page.getByRole("heading", { name: "Edebiyatlar", level: 1 })).toBeVisible();
  // Yatay taşma yok: kartlar tek sütuna iner.
  const overflow = await page.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth);
  expect(overflow, "sayfa yatayda taşmamalı").toBeLessThanOrEqual(0);
});
