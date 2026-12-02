// moderation.spec.ts — öneri → admin kuyruğu → onay / red.
// RATE LIMIT BÜTÇESİ: 2 login (okur + admin). Tablo: e2e/helpers.ts.
//
// Admin AYRI bir tarayıcı bağlamında: storageState paylaşmıyoruz. Paylaşsaydık iki bağlam
// AYNI refresh çerezini taşır, ikisi de yenilemeye kalkar ve sunucu bunu "tekrar kullanım"
// sayıp ailenin tamamını iptal ederdi — testler sebepsiz yere oturumdan düşerdi.
import AxeBuilder from "@axe-core/playwright";
import { expect, test, type Page } from "@playwright/test";

import {
  ADMIN_NAME,
  READER_EMAIL,
  READER_NAME,
  RUN_ID,
  adminEmail,
  adminPassword,
  e2eTitlePrefix,
  readerPassword,
} from "./env";
import { expectLoggedIn, topbar, uiLogin } from "./helpers";

test("admin öneriyi yazarını açarak onaylar, diğerini gerekçeyle reddeder; ziyaretçi yazar sayfasına gider", async ({ page, browser }) => {
  // Başlıklarda E2E_RUN_ID: arka arkaya koşular birbirinin kuyruğundaki satırı seçmesin.
  // DENEMEYE ÖZEL rastgelelik de şart (e2eTitlePrefix): CI'da `retries: 1` var ve yeniden
  // deneme AYNI E2E_RUN_ID ile koşar — başlık aynı kalsaydı slug da aynı olurdu, ilk
  // denemenin bıraktığı kitap yüzünden API 409 döner ve test "başarı mesajı yok" diye gerçek
  // sebebi söylemeyen bir yerde patlardı (ayrıntı: e2e/env.ts).
  // ORTAK ÖNEK bilerek başta ve bitişik: arama ILIKE '%q%' ile çalışıyor, bu denemenin iki
  // kitabını tek sorguda bulabilmek için ortak parçanın bitişik olması gerekiyor.
  const prefix = e2eTitlePrefix();
  const approvedTitle = `${prefix} Onaylanan Kitap`;
  const rejectedTitle = `${prefix} Reddedilen Kitap`;
  const reason = `E2E gerekçesi ${RUN_ID}: demo veri`;
  // Yazar da denemeye özel: kayıtlı OLMAYAN bir ad olmalı ki onay "yazar kayıtlı değil" desin (Faz 19A).
  const authorName = `${prefix} Yazarı`;

  // --- Okur iki kitap önerir (ikisi de PENDING doğar, katalogda görünmez) ---
  await uiLogin(page, READER_EMAIL, readerPassword());
  await expectLoggedIn(page, READER_NAME);
  await topbar(page).getByRole("link", { name: "Kitap öner" }).click();
  await suggest(page, approvedTitle, authorName);
  await suggest(page, rejectedTitle, authorName);

  // --- Admin ayrı bir bağlamda ---
  const adminContext = await browser.newContext();
  const admin = await adminContext.newPage();
  try {
    await uiLogin(admin, adminEmail(), adminPassword());
    await expectLoggedIn(admin, ADMIN_NAME);
    await topbar(admin).getByRole("link", { name: "Moderasyon" }).click();

    // Onayla: okurun yazdığı yazar kayıtlı değil, kitap yayına giremez (Faz 19A, spec K3). Hata kutusu
    // yerine yazar çözme diyaloğu açılır; yönetici adı yeni yazar olarak açar, sonra onaylar.
    await queueRow(admin, approvedTitle).getByRole("button", { name: "Onayla" }).click();
    const resolver = admin.getByRole("dialog");
    await expect(resolver).toContainText("yazar kayıtlı değil");
    await expect(admin.getByRole("alert")).toHaveCount(0);
    const unmatched = resolver.getByRole("list", { name: "Kayıtlı olmayan yazar adları" });
    await expect(unmatched.getByRole("listitem")).toHaveCount(1);
    await expect(unmatched.getByRole("listitem")).toContainText(authorName);
    await expect(resolver.getByRole("button", { name: "Onayla" })).toBeDisabled();
    const dialogA11y = await new AxeBuilder({ page: admin }).include('[role="dialog"]').withTags(["wcag2a", "wcag2aa", "wcag21a", "wcag21aa"]).analyze();
    expect(dialogA11y.violations.map((v) => v.id), "yazar çözme diyaloğu").toEqual([]);
    await unmatched.getByRole("button", { name: "Yeni yazar olarak aç" }).click();
    await expect(resolver.getByRole("status")).toContainText("Yazarlar hazır");
    await resolver.getByRole("button", { name: "Onayla" }).click();
    await expect(resolver).toHaveCount(0);
    // Satır bekleyen kuyruğundan çıkar (liste yeniden yüklenir).
    await expect(queueRow(admin, approvedTitle)).toHaveCount(0);

    // Reddet, gerekçe soran bir diyalog açar (Faz 14; önceden window.prompt'tu). Karar
    // yalnız diyalogdaki "Reddet"le verilir.
    await queueRow(admin, rejectedTitle).getByRole("button", { name: "Reddet" }).click();
    const dialog = admin.getByRole("dialog");
    await dialog.getByLabel("Gerekçe (isteğe bağlı)").fill(reason);
    await dialog.getByRole("button", { name: "Reddet" }).click();
    await expect(queueRow(admin, rejectedTitle)).toHaveCount(0);

    // Gerekçe kayıtlı: red son duraktır, sebebi kuyruğun "Reddedilen" sekmesinde durur.
    await admin.getByRole("button", { name: "Reddedilen" }).click();
    await expect(queueRow(admin, rejectedTitle)).toContainText(`Red gerekçesi: ${reason}`);
  } finally {
    await adminContext.close();
  }

  // --- Onaylanan kitap artık ANONİM katalogda; reddedilen değil ---
  const visitorContext = await browser.newContext();
  const visitor = await visitorContext.newPage();
  try {
    await visitor.goto("/");
    await visitor.getByPlaceholder("Başlık ya da yazar ara…").fill(prefix);
    await visitor.getByRole("button", { name: "Ara" }).click();

    const grid = visitor.getByRole("list", { name: "Kitaplar" });
    await expect(grid).toContainText(approvedTitle);
    await expect(grid).not.toContainText(rejectedTitle);

    // Kitap → yazar sayfası → kitap (Faz 19A). Yazarın yalnız YAYINDAKİ kitabı görünür: aynı yazarla
    // önerilip reddedilen kitap sayılmaz ve listelenmez.
    await grid.getByRole("link", { name: approvedTitle, exact: true }).click();
    await expect(visitor.getByRole("heading", { name: approvedTitle, level: 1 })).toBeVisible();
    await visitor.getByRole("link", { name: authorName, exact: true }).click();
    await expect(visitor).toHaveURL(/\/authors\/[a-z0-9-]+$/);
    await expect(visitor.getByRole("heading", { name: authorName, level: 1 })).toBeVisible();
    await expect(visitor.getByText("1 kitap", { exact: true })).toBeVisible();
    const authorBooks = visitor.getByRole("list", { name: `${authorName}: kitapları` });
    await expect(authorBooks.getByRole("listitem")).toHaveCount(1);
    await expect(authorBooks).toContainText(approvedTitle);
    const authorA11y = await new AxeBuilder({ page: visitor }).withTags(["wcag2a", "wcag2aa", "wcag21a", "wcag21aa"]).analyze();
    expect(authorA11y.violations.map((v) => v.id), "yazar sayfası").toEqual([]);
    // Adres paylaşılabilir: yeniden yüklenince aynı sayfa açılır.
    await visitor.reload();
    await expect(visitor.getByRole("heading", { name: authorName, level: 1 })).toBeVisible();
    await authorBooks.getByRole("link", { name: approvedTitle, exact: true }).click();
    await expect(visitor.getByRole("heading", { name: approvedTitle, level: 1 })).toBeVisible();
    // Yazarın başka kitabı yok: "Yazarın diğer kitapları" şeridi çizilmez.
    await expect(visitor.getByRole("heading", { name: "Yazarın diğer kitapları" })).toHaveCount(0);

    // Olmayan yazar adresi: bulunamadı ekranı (boş sayfa ya da hata kutusu değil).
    await visitor.goto("/authors/boyle-bir-yazar-yok");
    await expect(visitor.getByRole("heading", { name: "Yazar bulunamadı", level: 1 })).toBeVisible();
  } finally {
    await visitorContext.close();
  }
});

/** Moderasyon kuyruğunda başlığı geçen satır. */
function queueRow(page: Page, title: string) {
  return page.getByRole("list", { name: "Moderasyon kuyruğu" }).getByRole("listitem").filter({ hasText: title });
}

/** Öneri formunu doldurup gönderir (zaten /suggest sayfasındayız). */
async function suggest(page: Page, title: string, author: string): Promise<void> {
  await page.getByLabel("Başlık").fill(title);
  await page.getByLabel("Yazar").fill(author);
  await page.getByRole("button", { name: "Öner" }).click();
  await expect(page.getByRole("status")).toContainText(title);
}
