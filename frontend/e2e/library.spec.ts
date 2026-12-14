// library.spec.ts — kişisel kitaplık ve okuma takibi, ÜÇ senaryo TEK girişle:
//  1. Kitaplık (Faz 15; Faz 17A-1'de raf kontrolüyle): ekle → "Zaten okudum" → katalog kartında rozet →
//     Kitaplığım'da süz → çıkar; 360 ve 320 px genişlikte yatay taşma yok (UX-02, F13); sonuçsuz aramadan
//     başlığı dolu öneri formuna geçiş (#185 K1).
//  2. Okuma (Faz 17A-1): başla → ilerle → İKİ SEKMEDE 409 → yarım bırak → devam et → Kitaplığım'da
//     ilerleme → bitir → "Puan ver" (spec Doğrulama 3, 6, 10'un yerel karşılığı).
//  3. Ana sayfa ve özet (Faz 20): başla → ana sayfadaki "Şu an okuyorum" şeridinde ilerle ve bitir →
//     Kitaplığım "Özet"te bu ayın sayısı bir artar; iki görünümde axe taraması.
// RATE LIMIT BÜTÇESİ: 1 login. Tablo: e2e/helpers.ts. İkinci senaryo ayrı bir dosya olsaydı kendi
// girişini yapar ve bütçeyi tavana (11) dayardı; bu yüzden aynı dosyada, aynı sayfayı paylaşarak
// (describe.serial + beforeAll'da tek giriş). İkinci sekme aynı tarayıcı bağlamında açılır: oturum
// çerezle gelir, giriş harcamaz.
//
// Paylaşılan okur (e2e-reader-<RUN_ID>) her koşuda yeni açılır, yani kitaplığı boş başlar. CI'daki
// yeniden deneme ise AYNI hesabı kullanır: ilk deneme kitabı kitaplıkta bırakmış olabilir. Senaryolar
// bu yüzden önce kitabı (varsa) çıkarır ve sonunda kitaplığı yine boş bırakır. Okuma geçmişi çıkarmakla
// silinmez (spec § Kararlar): iddialar geçmişin tamamına değil, en yeni satıra bakar.
import AxeBuilder from "@axe-core/playwright";
import { expect, test, type Page } from "@playwright/test";

import { READER_EMAIL, READER_NAME, readerPassword } from "./env";
import { expectLoggedIn, expectNoHorizontalOverflow, topbar, uiLogin } from "./helpers";

/** Demo katalogdaki (backend/scripts/demo_seed.sql) bir kitap. */
const BOOK = "Dune";
/** Katalogda hiçbir kitaba uymayan arama metni. */
const NO_MATCH = "Katalogda olmayan bir kitap";

// Raf kontrolü (ShelfControl): durum rozetinde ekran okuyucu için "Kitaplığında: …" yazar; komutlar
// düğmelerde ve "Diğer seçenekler" menüsünde.
const shelfGroup = (page: Page) => page.getByRole("group", { name: "Kitaplık" });
const moreButton = (page: Page) => shelfGroup(page).getByRole("button", { name: "Diğer seçenekler" });
const addButton = (page: Page) => page.getByRole("button", { name: "Okumak istiyorum", exact: true });
const expectShelfStatus = (page: Page, label: string) => expect(shelfGroup(page)).toContainText(`Kitaplığında: ${label}`);

async function openBookFromCatalog(page: Page) {
  await page.getByPlaceholder("Başlık ya da yazar ara…").fill(BOOK);
  await page.getByRole("button", { name: "Ara" }).click();
  await page.getByRole("list", { name: "Kitaplar" }).getByRole("link", { name: BOOK, exact: true }).click();
  await expect(page.getByRole("heading", { name: BOOK, level: 1 })).toBeVisible();
}

async function removeFromLibrary(page: Page) {
  await moreButton(page).click();
  await page.getByRole("menuitem", { name: "Kitaplığımdan çıkar" }).click();
  const dialog = page.getByRole("dialog");
  await expect(dialog).toContainText("silinmez");
  await dialog.getByRole("button", { name: "Çıkar", exact: true }).click();
  await expect(addButton(page)).toBeEnabled();
}


// İki senaryo aynı sayfayı paylaşır: biri düşerse öteki anlamsız (ve yeniden deneme ikisini birlikte
// koşar, girişi de bir kez tekrarlar; bütçe tablosundaki "yeniden deneme" satırıyla aynı hesap).
test.describe.configure({ mode: "serial" });

let page: Page;

test.beforeAll(async ({ browser }) => {
  // browser fixture'ı Playwright Test'te config'deki `use` ayarlarıyla (baseURL dahil) bağlam açar.
  // Bağlam AÇIKÇA: browser.newPage()'in kendi bağlamına ikinci sekme eklenemiyor (okuma senaryosu ekler).
  const context = await browser.newContext();
  page = await context.newPage();
  await uiLogin(page, READER_EMAIL, readerPassword());
  await expectLoggedIn(page, READER_NAME);
});

test.afterAll(async () => {
  await page.context().close();
});

test("kitabı ekle, durumunu değiştir, rozeti gör, Kitaplığım'da süz ve çıkar", async () => {
  await openBookFromCatalog(page);

  // Durum yüklenene kadar düğmeler pasif; ikisinden biri etkinleşince kitabın yeri belli olur.
  await expect(moreButton(page)).toBeEnabled();
  if (!(await addButton(page).isVisible())) await removeFromLibrary(page);

  await addButton(page).click();
  await expectShelfStatus(page, "Okumak istiyorum");
  await moreButton(page).click();
  await page.getByRole("menuitem", { name: "Zaten okudum" }).click();
  await expectShelfStatus(page, "Okudum");

  // Katalog kartında rozet (durum ayrı, toplu bir istekle geliyor).
  await topbar(page).getByRole("link", { name: "BookHub" }).click();
  await page.getByPlaceholder("Başlık ya da yazar ara…").fill(BOOK);
  await page.getByRole("button", { name: "Ara" }).click();
  await expect(page.getByRole("list", { name: "Kitaplar" }).getByRole("listitem").filter({ hasText: BOOK })).toContainText("Okudum");

  // Kitaplığım: sekmeler adrese yazılır ve listeyi süzer.
  await topbar(page).getByRole("link", { name: "Kitaplığım" }).click();
  const shelf = page.getByRole("list", { name: "Kitaplığım" });
  await page.getByRole("group", { name: "Durum" }).getByRole("button", { name: "Okudum" }).click();
  await expect(page).toHaveURL(/status=READ\b/);
  await expect(shelf.getByRole("link", { name: BOOK, exact: true })).toBeVisible();
  await page.getByRole("group", { name: "Durum" }).getByRole("button", { name: "Şu an okuyorum" }).click();
  await expect(page.getByRole("heading", { name: "Sonuç bulunamadı" })).toBeVisible();
  await page.getByRole("group", { name: "Durum" }).getByRole("button", { name: "Okudum" }).click();
  await expect(shelf.getByRole("link", { name: BOOK, exact: true })).toBeVisible();

  // Dar ekran: Kitaplığım ve kitap sayfası yatay taşmasın.
  await page.setViewportSize({ width: 360, height: 800 });
  await expectNoHorizontalOverflow(page);
  await shelf.getByRole("link", { name: BOOK, exact: true }).click();
  await expect(page.getByRole("heading", { name: BOOK, level: 1 })).toBeVisible();
  await expectNoHorizontalOverflow(page);

  // Vazgeç sonrası sayfa tıklanabilir kalmalı: menüden açılan modal diyalog, kapanınca body'de
  // pointer-events: none bırakmamalı (Radix menü + diyalog etkileşimi). Ardından gerçekten çıkar.
  await moreButton(page).click();
  await page.getByRole("menuitem", { name: "Kitaplığımdan çıkar" }).click();
  await page.getByRole("dialog").getByRole("button", { name: "Vazgeç" }).click();
  await expect(page.getByRole("dialog")).toBeHidden();
  await expectShelfStatus(page, "Okudum");

  // Çıkar: kitap sayfasında, onayla. Kitaplığım dar ekranda da üst çubukta (#185 K5).
  await removeFromLibrary(page);
  await topbar(page).getByRole("link", { name: "Kitaplığım" }).click();
  await expect(page.getByRole("heading", { name: "Kitaplığın boş" })).toBeVisible();
  await expectNoHorizontalOverflow(page);
  // 320 px: okurun üst çubuğu Kitaplığım'la birlikte sığar (#185 K6; ok simgesi 360 px'in altında gizli).
  await page.setViewportSize({ width: 320, height: 800 });
  await expectNoHorizontalOverflow(page);

  // Sonuçsuz aramadan öneri formuna (#185 K1): başlık arama metniyle dolu açılır. Form gönderilmez
  // (gönderim moderation.spec'te; burada kuyruğa kayıt bırakılmaz).
  await topbar(page).getByRole("link", { name: "BookHub" }).click();
  await page.getByPlaceholder("Başlık ya da yazar ara…").fill(NO_MATCH);
  await page.getByRole("button", { name: "Ara" }).click();
  await expect(page.getByRole("heading", { name: "Sonuç bulunamadı" })).toBeVisible();
  await page.getByRole("link", { name: "Kitap öner" }).click();
  await expect(page.getByRole("heading", { name: "Kitap öner", level: 1 })).toBeVisible();
  await expect(page.getByLabel("Başlık")).toHaveValue(NO_MATCH);
  await expectNoHorizontalOverflow(page);
  await page.setViewportSize({ width: 360, height: 800 }); // sonraki senaryolar 360 px'te sürer (önceki hâl)
});

// ------------------------------------------------------------------------------------------------
// Okuma (Faz 17A-1)

const progressBar = (tab: Page) => shelfGroup(tab).getByRole("progressbar", { name: "Okuma ilerlemen" });
const progressForm = (tab: Page) => tab.getByRole("form", { name: "İlerleme" });
const historyRows = (tab: Page) => tab.getByRole("region", { name: "Okuma geçmişin" }).getByRole("listitem");

async function saveProgress(tab: Page, value: number) {
  await shelfGroup(tab).getByRole("button", { name: "İlerlemeyi güncelle" }).click();
  await progressForm(tab).getByLabel("Kaçıncı sayfadasın?").fill(String(value));
  await progressForm(tab).getByRole("button", { name: "Kaydet", exact: true }).click();
  await expect(progressForm(tab)).toBeHidden();
}

test("okuma: başla, ilerle, iki sekmede 409, yarım bırak, devam et, Kitaplığım'da ilerleme, bitir", async () => {
  await page.setViewportSize({ width: 1280, height: 800 });
  await page.goto("/");
  await expectLoggedIn(page, READER_NAME);
  await openBookFromCatalog(page);
  await expect(moreButton(page)).toBeEnabled();
  if (!(await addButton(page).isVisible())) await removeFromLibrary(page);

  // Başla: tek tık, varsayılan baskı, birim sayfa (Dune'un sayfa toplamı biliniyor).
  await moreButton(page).click();
  await page.getByRole("menuitem", { name: "Okumaya başla" }).click();
  await expectShelfStatus(page, "Şu an okuyorum");
  await expect(progressBar(page)).toHaveAttribute("aria-valuetext", /^0 \/ \d+ sayfa$/);
  const total = Number((await progressBar(page).getAttribute("aria-valuetext"))!.match(/\/ (\d+)/)![1]);
  const pages = (n: number) => `${n} / ${total} sayfa`;

  await saveProgress(page, 42);
  await expect(progressBar(page)).toHaveAttribute("aria-valuetext", pages(42));

  // İKİ SEKME (spec Doğrulama 3): A formu açar ve yazar; B bu arada kaydeder; A gönderince sürümü eskidir.
  const second = await page.context().newPage();
  await second.goto(page.url());
  await expect(progressBar(second)).toHaveAttribute("aria-valuetext", pages(42));

  await shelfGroup(page).getByRole("button", { name: "İlerlemeyi güncelle" }).click();
  await progressForm(page).getByLabel("Kaçıncı sayfadasın?").fill("50");
  await saveProgress(second, 57);
  await expect(progressBar(second)).toHaveAttribute("aria-valuetext", pages(57));

  await progressForm(page).getByRole("button", { name: "Kaydet", exact: true }).click();
  // 409: satır değişmedi (B'nin 57'si duruyor), A öteki sekmenin değerini görür, kendi 50'si korunur.
  await expect(progressForm(page).getByRole("alert")).toContainText(`İlerlemen başka bir yerde güncellenmiş: ${pages(57)}`);
  await expect(progressForm(page).getByLabel("Kaçıncı sayfadasın?")).toHaveValue("50");
  await second.reload();
  await expect(progressBar(second)).toHaveAttribute("aria-valuetext", pages(57));

  // Kullanıcı karar verir: yeni sürümle yeniden gönderir.
  await progressForm(page).getByRole("button", { name: "Benimkini kaydet" }).click();
  await expect(progressBar(page)).toHaveAttribute("aria-valuetext", pages(50));
  await second.reload();
  await expect(progressBar(second)).toHaveAttribute("aria-valuetext", pages(50));
  await second.close();

  // Yarım bırak → Devam et (Doğrulama 6): sayfa geri gelir, günlük satırı kalmaz.
  await moreButton(page).click();
  await page.getByRole("menuitem", { name: "Yarım bıraktım" }).click();
  await expectShelfStatus(page, "Yarım bıraktım");
  await expect(shelfGroup(page)).toContainText(`Yarım bıraktın · ${pages(50)}`);
  await expect(historyRows(page).first()).toContainText(`Yarım bıraktın · ${pages(50)}`);

  await shelfGroup(page).getByRole("button", { name: "Devam et" }).click();
  await expectShelfStatus(page, "Şu an okuyorum");
  await expect(progressBar(page)).toHaveAttribute("aria-valuetext", pages(50));
  await expect(historyRows(page).filter({ hasText: `Yarım bıraktın · ${pages(50)}` })).toHaveCount(0);

  // Dar ekran: okurken (çubuk, açık form, geçmiş) kitap sayfası yatay taşmasın.
  await page.setViewportSize({ width: 360, height: 800 });
  await shelfGroup(page).getByRole("button", { name: "İlerlemeyi güncelle" }).click();
  await expectNoHorizontalOverflow(page);
  await progressForm(page).getByRole("button", { name: "Vazgeç" }).click();
  await page.setViewportSize({ width: 1280, height: 800 });

  // Kitaplığım: "Şu an okuyorum" kartında aynı ilerleme (adım 6).
  await topbar(page).getByRole("link", { name: "Kitaplığım" }).click();
  await page.getByRole("group", { name: "Durum" }).getByRole("button", { name: "Şu an okuyorum" }).click();
  const card = page.getByRole("list", { name: "Kitaplığım" }).getByRole("listitem").filter({ hasText: BOOK });
  await expect(card.getByRole("progressbar", { name: `${BOOK}: okuma ilerlemen` })).toHaveAttribute("aria-valuetext", pages(50));
  await card.getByRole("link", { name: BOOK, exact: true }).click();

  // Bitir: bugünün yerel günüyle; puanı olmayan kitapta "Puan ver" puan seçiciye götürür.
  await shelfGroup(page).getByRole("button", { name: "Bitirdim" }).click();
  await expectShelfStatus(page, "Okudum");
  await expect(shelfGroup(page)).toContainText("Bugün bitirdin");
  await expect(historyRows(page).first()).toContainText("Bitirdin");
  await shelfGroup(page).getByRole("button", { name: "Puan ver" }).click();
  await expect(page.getByRole("group", { name: "Senin puanın" }).getByRole("button").first()).toBeFocused();

  // Kitaplığı boş bırak (geçmiş kalır).
  await removeFromLibrary(page);
  await expect(historyRows(page).first()).toContainText("Bitirdin");
});

// ------------------------------------------------------------------------------------------------
// Ana sayfa şeridi ve okuma özeti (Faz 20)

const MONTHS = ["Ocak", "Şubat", "Mart", "Nisan", "Mayıs", "Haziran", "Temmuz", "Ağustos", "Eylül", "Ekim", "Kasım", "Aralık"];
const strip = (tab: Page) => tab.getByRole("region", { name: "Şu an okuyorum" });
const stripCard = (tab: Page) => strip(tab).getByRole("list", { name: "Şu an okuduklarım" }).getByRole("listitem").filter({ hasText: BOOK });

/** axe: sayfada WCAG 2.1 A/AA ihlali yok. Renk geçişleri bitmeden ölçülmesin diye hareket kapalı. */
async function expectNoA11yViolations(tab: Page, what: string) {
  await tab.emulateMedia({ reducedMotion: "reduce" });
  const result = await new AxeBuilder({ page: tab }).withTags(["wcag2a", "wcag2aa", "wcag21a", "wcag21aa"]).analyze();
  expect(result.violations, `${what}: erişilebilirlik ihlali olmamalı`).toEqual([]);
}

/**
 * Özet sayfasında bu ayın biten okuma sayısı. Önceki senaryo aynı gün bir okuma bitirdiği (ve CI'daki
 * yeniden deneme aynı hesabı kullandığı) için mutlak sayı bilinmez; iddia "bir arttı"dır. Hiç okuma
 * yoksa grafik çizilmez, sayı 0'dır.
 */
async function finishedThisMonth(tab: Page): Promise<number> {
  await tab.goto("/library/stats");
  await expect(tab.getByRole("navigation", { name: "Kitaplığım görünümleri" }).getByRole("link", { name: "Özet" })).toHaveAttribute("aria-current", "page");
  const empty = tab.getByRole("heading", { name: /biten okuma yok$/ });
  const chart = tab.getByRole("list", { name: /aylara göre biten okumalar$/ });
  await expect(empty.or(chart)).toBeVisible();
  if (await empty.isVisible()) return 0;
  // Tarayıcının yerel ayı: sayfa da "bugün"ü tarayıcıdan alır (lib/day.ts).
  const month = MONTHS[await tab.evaluate(() => new Date().getMonth())]!;
  const text = await chart.getByRole("listitem").filter({ hasText: new RegExp(`^${month}: \\d+ okuma`) }).textContent();
  return Number(text!.match(/: (\d+) okuma/)![1]);
}

test("ana sayfa şeridi: ilerle ve bitir; okuma özeti bu ay bir artar", async () => {
  await page.setViewportSize({ width: 1280, height: 800 });
  const before = await finishedThisMonth(page);

  // Okunan kitap yokken şerit boş durumunu gösterir.
  await page.goto("/");
  await expectLoggedIn(page, READER_NAME);
  await expect(strip(page)).toContainText("Şu an okuduğun kitap yok");

  await openBookFromCatalog(page);
  await expect(moreButton(page)).toBeEnabled();
  if (!(await addButton(page).isVisible())) await removeFromLibrary(page);
  await moreButton(page).click();
  await page.getByRole("menuitem", { name: "Okumaya başla" }).click();
  await expectShelfStatus(page, "Şu an okuyorum");

  // Ana sayfa: kitap şeritte, ilerlemesi 0.
  await topbar(page).getByRole("link", { name: "BookHub" }).click();
  const bar = stripCard(page).getByRole("progressbar", { name: `${BOOK}: okuma ilerlemen` });
  await expect(bar).toHaveAttribute("aria-valuetext", /^0 \/ \d+ sayfa$/);
  const total = Number((await bar.getAttribute("aria-valuetext"))!.match(/\/ (\d+)/)![1]);
  await expectNoA11yViolations(page, "ana sayfa (şerit dolu)");

  // Toplamı aşan değer sunucuya gitmeden reddedilir.
  await stripCard(page).getByLabel(`Sayfa: ${BOOK}`).fill(String(total + 1));
  await stripCard(page).getByRole("button", { name: `Kaydet: ${BOOK}` }).click();
  await expect(stripCard(page).getByRole("alert")).toHaveText(`0 ile ${total} arasında bir tam sayı gir.`);

  // Hızlı ilerleme: tek alan, tek düğme.
  await stripCard(page).getByLabel(`Sayfa: ${BOOK}`).fill("30");
  await stripCard(page).getByRole("button", { name: `Kaydet: ${BOOK}` }).click();
  await expect(bar).toHaveAttribute("aria-valuetext", `30 / ${total} sayfa`);
  await expect(stripCard(page).getByLabel(`Sayfa: ${BOOK}`)).toHaveValue("");

  // Dar ekran: şerit (kapak, alan, iki düğme) yatay taşmasın.
  await page.setViewportSize({ width: 360, height: 800 });
  await expectNoHorizontalOverflow(page);
  await page.setViewportSize({ width: 1280, height: 800 });

  // Bitirdim: onay yok; bildirim kitabın sayfasına bağlantı verir, kart şeritten düşer.
  await stripCard(page).getByRole("button", { name: `Bitirdim: ${BOOK}` }).click();
  const toast = page.getByRole("region", { name: "Bildirimler" });
  await expect(toast).toContainText(`“${BOOK}” bitti`);
  await expect(toast.getByRole("link", { name: "Kitaba git" })).toHaveAttribute("href", /^\/books\/\d+$/);
  await expect(strip(page)).toContainText("Şu an okuduğun kitap yok");

  // Özet: bu ay bir okuma daha; biten kitap listede ve sayfasına bağlı.
  expect(await finishedThisMonth(page)).toBe(before + 1);
  const year = await page.evaluate(() => new Date().getFullYear());
  const finished = page.getByRole("region", { name: `${year} yılında bitenler` });
  await expect(finished.getByRole("link", { name: BOOK, exact: true }).first()).toBeVisible();
  await expectNoA11yViolations(page, "okuma özeti");
  await page.setViewportSize({ width: 360, height: 800 });
  await expectNoHorizontalOverflow(page);
  await page.setViewportSize({ width: 1280, height: 800 });

  // Sekme "Kitaplar"a geri götürür; kitaplığı boş bırak (geçmiş kalır).
  await page.getByRole("navigation", { name: "Kitaplığım görünümleri" }).getByRole("link", { name: "Kitaplar" }).click();
  await page.getByRole("list", { name: "Kitaplığım" }).getByRole("link", { name: BOOK, exact: true }).click();
  await expect(moreButton(page)).toBeEnabled();
  await removeFromLibrary(page);
});
