// e2e-live/author.spec.ts — yayındaki sitede kitap ↔ yazar sayfası gezintisi (Faz 19A, #144).
//
// NEDEN VAR: yazar kayıtları canlıya bir taşımayla (migration 0021) gelir ve API ile web ayrı ayrı
// yayınlanır. Yayından sonra üç şeyin birlikte doğru olduğu ancak gerçek sitede görülür: taşıma demo
// kitabı bir yazara bağlamış, API kitabın yazarlarını veriyor, arayüz bağlantıyı çiziyor ve yazar
// sayfası o kitabı listeliyor.
//
// CANLIYA NE BIRAKIR: hiçbir şey. Yalnız okur; oturum açmaz, hesap kullanmaz (CLAUDE.md'deki "kendi
// verisini silmeyen senaryo eklenmez" kuralı bozulmaz: silinecek veri yok).
import { expect, test } from "@playwright/test";

import { BOOK_PATH } from "./env";

test("yazar: ziyaretçi kitaptan yazar sayfasına gider, kitabı orada bulur ve geri döner", async ({ page }) => {
  const errors: string[] = [];
  page.on("pageerror", (err) => errors.push(err.message));

  await page.goto(BOOK_PATH);
  const bookHeading = page.getByRole("heading", { level: 1 });
  await expect(bookHeading).toBeVisible();
  const bookTitle = ((await bookHeading.textContent()) ?? "").trim();
  expect(bookTitle, "kitabın başlığı okunamadı").not.toBe("");

  // Kitabın başlığının altındaki yazar bağlantıları. Hiç yoksa kitap yazar kaydına bağlanmamış demektir
  // (taşıma koşmamış ya da API alanı göndermiyor); arayüz o durumda adı düz metin yazar.
  const authorLinks = page.locator("header").filter({ has: bookHeading }).locator('a[href^="/authors/"]');
  await expect(authorLinks.first(), "kitap bir yazar kaydına bağlı olmalı").toBeVisible();
  const authorName = ((await authorLinks.first().textContent()) ?? "").trim();

  await test.step("kitap → yazar sayfası", async () => {
    await authorLinks.first().click();
    await expect(page).toHaveURL(/\/authors\/[a-z0-9]+(-[a-z0-9]+)*$/);
    await expect(page.getByRole("heading", { name: authorName, level: 1 })).toBeVisible();
  });

  // Demo katalogda hiçbir yazarın 24'ten çok kitabı yok; kitap ilk sayfadadır.
  const books = page.getByRole("list", { name: `${authorName}: kitapları` });

  await test.step("yazar sayfası kitabı listeler; adres paylaşılabilir", async () => {
    await expect(books.getByRole("link", { name: bookTitle, exact: true })).toBeVisible();
    // Baştaki sayı listeyle tutarlı: "N kitap", N en az listede görünen kadar (tek sayfada eşit).
    const shown = await books.getByRole("listitem").count();
    const countText = (await page.getByText(/^\d+ kitap$/).textContent()) ?? "";
    expect(Number(/^\d+/.exec(countText)?.[0]), "kitap sayısı listeyle tutarlı olmalı").toBeGreaterThanOrEqual(shown);

    // Tam yükleme: adres doğrudan açılınca aynı sayfa gelir (NGINX SPA yönlendirmesi + API).
    await page.reload();
    await expect(page.getByRole("heading", { name: authorName, level: 1 })).toBeVisible();
    await expect(books.getByRole("link", { name: bookTitle, exact: true })).toBeVisible();
  });

  await test.step("yazar sayfası → kitap", async () => {
    await books.getByRole("link", { name: bookTitle, exact: true }).click();
    await expect(page).toHaveURL(new RegExp(`${BOOK_PATH}$`));
    await expect(page.getByRole("heading", { name: bookTitle, level: 1 })).toBeVisible();
  });

  await test.step("olmayan yazar adresi bulunamadı ekranı verir", async () => {
    await page.goto("/authors/boyle-bir-yazar-yok");
    await expect(page.getByRole("heading", { name: "Yazar bulunamadı", level: 1 })).toBeVisible();
  });

  expect(errors, "sayfalarda yakalanmamış hata olmamalı").toEqual([]);
});
