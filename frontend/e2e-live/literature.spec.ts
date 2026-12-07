// e2e-live/literature.spec.ts — yayındaki sitede edebiyatlar listesi ↔ edebiyat ↔ yazar gezintisi (Faz 19B, #144).
//
// NEDEN VAR: edebiyatlar canlıya bir veri migration'ıyla (0023) gelir; yazarlar orada ADLA eşlenir ve API ile
// web ayrı ayrı yayınlanır. Yayından sonra üçünün birlikte doğru olduğu ancak gerçek sitede görülür: veri
// yazarları bağlamış, API listeleri veriyor, arayüz sayfaları ve geri bağlantıyı çiziyor.
//
// CANLIYA NE BIRAKIR: hiçbir şey. Yalnız okur; oturum açmaz, hesap kullanmaz (CLAUDE.md'deki "kendi
// verisini silmeyen senaryo eklenmez" kuralı bozulmaz: silinecek veri yok).
//
// Belirli bir edebiyat adına dayanmaz: listedeki İLK edebiyatı izler (editör adları değiştirebilir).
import { expect, test } from "@playwright/test";

test("edebiyat: ziyaretçi listeden edebiyata, oradan yazara gider; yazar sayfası edebiyata geri bağlar", async ({ page }) => {
  const errors: string[] = [];
  page.on("pageerror", (err) => errors.push(err.message));

  await page.goto("/literatures");
  await expect(page.getByRole("heading", { name: "Edebiyatlar", level: 1 })).toBeVisible();
  const first = page.getByRole("list", { name: "Edebiyatlar" }).getByRole("listitem").first();
  await expect(first, "en az bir edebiyat listelenmeli").toBeVisible();
  const name = ((await first.getByRole("heading", { level: 2 }).textContent()) ?? "").trim();
  expect(name, "edebiyatın adı okunamadı").not.toBe("");

  const authors = page.getByRole("list", { name: `${name}: yazarları` });
  const books = page.getByRole("list", { name: `${name}: kitapları` });
  let authorName = "";

  await test.step("liste → edebiyat sayfası; yazarları ve kitapları var, sayılar listelerle tutarlı", async () => {
    await first.getByRole("link").click();
    await expect(page).toHaveURL(/\/literatures\/[a-z0-9]+(-[a-z0-9]+)*$/);
    await expect(page.getByRole("heading", { name, level: 1 })).toBeVisible();
    await expect(authors.getByRole("listitem").first(), "edebiyatın en az bir yazarı olmalı").toBeVisible();
    await expect(books.getByRole("listitem").first(), "edebiyatın en az bir kitabı olmalı").toBeVisible();

    // Baştaki sayılar listelerle tutarlı: N en az o sayfada görünen kadar (tek sayfada eşit).
    const counts = /^(\d+) yazar · (\d+) kitap$/.exec(((await page.getByText(/^\d+ yazar · \d+ kitap$/).textContent()) ?? "").trim());
    expect(counts, "yazar ve kitap sayısı okunamadı").not.toBeNull();
    expect(Number(counts?.[1])).toBeGreaterThanOrEqual(await authors.getByRole("listitem").count());
    expect(Number(counts?.[2])).toBeGreaterThanOrEqual(await books.getByRole("listitem").count());

    // Tam yükleme: adres doğrudan açılınca aynı sayfa gelir (NGINX SPA yönlendirmesi + API).
    await page.reload();
    await expect(page.getByRole("heading", { name, level: 1 })).toBeVisible();
    await expect(authors.getByRole("listitem").first()).toBeVisible();
  });

  await test.step("edebiyat → yazar sayfası → edebiyata geri", async () => {
    const authorLink = authors.getByRole("link").first();
    authorName = ((await authorLink.textContent()) ?? "").trim();
    await authorLink.click();
    await expect(page).toHaveURL(/\/authors\/[a-z0-9]+(-[a-z0-9]+)*$/);
    await expect(page.getByRole("heading", { name: authorName, level: 1 })).toBeVisible();
    await page.getByRole("article", { name: authorName }).locator("header").getByRole("link", { name, exact: true }).click();
    await expect(page).toHaveURL(/\/literatures\/[a-z0-9]+(-[a-z0-9]+)*$/);
    await expect(page.getByRole("heading", { name, level: 1 })).toBeVisible();
  });

  await test.step("olmayan edebiyat adresi bulunamadı ekranı verir", async () => {
    await page.goto("/literatures/boyle-bir-edebiyat-yok");
    await expect(page.getByRole("heading", { name: "Edebiyat bulunamadı", level: 1 })).toBeVisible();
  });

  expect(errors, "sayfalarda yakalanmamış hata olmamalı").toEqual([]);
});
