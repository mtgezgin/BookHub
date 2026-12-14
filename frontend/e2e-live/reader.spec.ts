// e2e-live/reader.spec.ts — yayındaki sitede GİRİŞLİ OKUR akışı: ana sayfadaki "Şu an okuyorum" şeridi
// ve Kitaplığım "Özet" (Faz 20), fare kullanmadan.
//
// NEDEN VAR: her yayından sonra "kendi hesabınla bir bak" adımı kullanıcıya kalıyordu (Faz 20'de girişli
// akış ve klavye adımı). Kullanıcı kararı (2026-12-11): girişli doğrulama da otomatik; okur ve yönetici
// ayrı senaryolarda. Bu dosya okurun payı.
//
// NE SINAR:
//  1. Şerit: okunan kitap yokken boş durum; kitap okunmaya başlayınca kart.
//  2. Klavye: alana Tab'la gelinir, değer Enter'la kaydedilir, "Bitirdim" Tab + Enter ile çalışır;
//     odak her durakta GÖRÜNÜR (çerçeve ya da halka; odaksız hâlinden farklı çizilir).
//  3. Özet: bu ayın sayısı bir artar, kitap "bitenler" listesinde; sekmeler ve yıl düğmesi klavyeyle
//     gezilir.
//  4. Dar ekran (#185): 320 px'te "Kitaplığım" üst çubukta ve sayfa yana taşmaz; sonuçsuz aramadaki
//     "Kitap öner" öneri formunu başlığı arama metniyle dolu açar. Form GÖNDERİLMEZ (öneri kataloğa
//     yazılan bir kayıttır, hesapla silinmez).
//  5. Hesabım sayfası menüden açılır.
//
// CANLIYA NE BIRAKIR: hiçbir şey. Kitap kitaplıktan senaryonun sonunda çıkarılır; okuma geçmişi satırı
// hesapla birlikte silinir (reading ve library_entries: users'a ON DELETE CASCADE; hesabı iş akışı siler,
// scripts/live-check.sh). Okurun kitaplığı ve okuması yalnız kendisine görünür: koşu sırasında başka
// kimsenin gördüğü bir şey değişmez. Audit'e satır düşmez (kitaplık ve okuma audit'e yazılmaz).
//
// GİRİŞ BÜTÇESİ: 1 giriş. Canlıda NGINX'in auth kovası yerelle aynı (anında 11); bir koşunun toplamı
// (kayıt + bütün senaryoların girişleri) bunun çok altında kalmalı.
import { expect, test, type Locator, type Page } from "@playwright/test";

import { expectNoHorizontalOverflow, openAccountMenu, topbar, uiLogin } from "../e2e/helpers";
import { BOOK_PATH, reader } from "./env";

const MONTHS = ["Ocak", "Şubat", "Mart", "Nisan", "Mayıs", "Haziran", "Temmuz", "Ağustos", "Eylül", "Ekim", "Kasım", "Aralık"];

const accountButton = (p: Page) => topbar(p).getByRole("button", { name: /^Hesap menüsü/ });
const shelfGroup = (p: Page) => p.getByRole("group", { name: "Kitaplık" });
const moreButton = (p: Page) => shelfGroup(p).getByRole("button", { name: "Diğer seçenekler" });
const addButton = (p: Page) => p.getByRole("button", { name: "Okumak istiyorum", exact: true });
const strip = (p: Page) => p.getByRole("region", { name: "Şu an okuyorum" });
const tabs = (p: Page) => p.getByRole("navigation", { name: "Kitaplığım görünümleri" });

test("okur: şeritte klavyeyle ilerler ve bitirir; özet bu ay bir artar", async ({ browser }) => {
  const context = await browser.newContext();
  const page = await context.newPage();
  const errors: string[] = [];
  page.on("pageerror", (err) => errors.push(err.message));
  let failure: unknown;
  try {
    await uiLogin(page, reader().email, reader().password);
    await expect(accountButton(page)).toBeVisible();

    const title = await openBook(page);
    await removeFromLibraryIfAny(page); // yerelde aynı hesapla yeniden koşulduysa
    const before = await finishedThisMonth(page);

    const card = strip(page).getByRole("list", { name: "Şu an okuduklarım" }).getByRole("listitem").filter({ hasText: title });
    const bar = card.getByRole("progressbar", { name: `${title}: okuma ilerlemen` });
    const input = card.getByLabel(`Sayfa: ${title}`);
    const save = card.getByRole("button", { name: `Kaydet: ${title}` });
    const finish = card.getByRole("button", { name: `Bitirdim: ${title}` });

    await test.step("şerit: önce boş, okumaya başlayınca kart", async () => {
      await page.goto("/");
      await expect(strip(page)).toContainText("Şu an okuduğun kitap yok");

      await openBook(page);
      await moreButton(page).click();
      await page.getByRole("menuitem", { name: "Okumaya başla" }).click();
      await expect(shelfGroup(page)).toContainText("Kitaplığında: Şu an okuyorum");

      await page.goto("/");
      await expect(bar).toHaveAttribute("aria-valuetext", /^0 \/ \d+ sayfa$/);
    });

    await test.step("klavye: Tab ile alana, Enter ile kaydet, Tab + Enter ile bitir", async () => {
      const total = Number((await bar.getAttribute("aria-valuetext"))!.match(/\/ (\d+)/)![1]);
      const progress = Math.min(30, total);
      const rest = { input: await focusStyle(input), save: await focusStyle(save), finish: await focusStyle(finish) };

      // Kartın başlık bağlantısından sonraki durak ilerleme alanıdır.
      await card.getByRole("link", { name: title, exact: true }).focus();
      await page.keyboard.press("Tab");
      await expectVisibleFocus(input, rest.input, "ilerleme alanı");
      await page.keyboard.type(String(progress));
      await page.keyboard.press("Enter");
      await expect(bar).toHaveAttribute("aria-valuetext", `${progress} / ${total} sayfa`);
      await expect(input).toHaveValue("");
      // Kayıttan sonra liste yeniden okunurken düğmeler kapalı; kapalı düğme Tab durağı değildir.
      await expect(save).toBeEnabled();
      await expect(input).toBeFocused();

      await page.keyboard.press("Tab");
      await expectVisibleFocus(save, rest.save, "Kaydet");
      await page.keyboard.press("Tab");
      await expectVisibleFocus(finish, rest.finish, "Bitirdim");
      await page.keyboard.press("Enter");

      const toast = page.getByRole("region", { name: "Bildirimler" });
      await expect(toast).toContainText(`“${title}” bitti`);
      await expect(toast.getByRole("link", { name: "Kitaba git" })).toHaveAttribute("href", /^\/books\/\d+$/);
      await expect(strip(page)).toContainText("Şu an okuduğun kitap yok");
    });

    await test.step("özet: bu ay bir okuma daha; sekmeler ve yıl klavyeyle gezilir", async () => {
      expect(await finishedThisMonth(page)).toBe(before + 1);
      const year = await page.evaluate(() => new Date().getFullYear());
      const finished = page.getByRole("region", { name: `${year} yılında bitenler` });
      await expect(finished.getByRole("link", { name: title, exact: true }).first()).toBeVisible();

      const books = tabs(page).getByRole("link", { name: "Kitaplar" });
      const summary = tabs(page).getByRole("link", { name: "Özet" });
      const yearButton = page.getByRole("group", { name: "Yıl" }).getByRole("button", { name: String(year) });
      const rest = { summary: await focusStyle(summary), year: await focusStyle(yearButton) };
      await books.focus();
      await page.keyboard.press("Tab");
      await expectVisibleFocus(summary, rest.summary, "Özet sekmesi");
      // Yıl düğmeleri sekmelerden hemen sonra gelir; bu yıl seçili olandır ve yeni hesapta tektir.
      await page.keyboard.press("Tab");
      await expect(page.getByRole("group", { name: "Yıl" }).getByRole("button").first()).toBeFocused();
      await yearButton.focus();
      await expectVisibleFocus(yearButton, rest.year, "yıl düğmesi");

      // "Kitaplar" sekmesi Enter ile açılır; biten kitap listede.
      await books.focus();
      await page.keyboard.press("Enter");
      await expect(page.getByRole("list", { name: "Kitaplığım" }).getByRole("link", { name: title, exact: true })).toBeVisible();
    });

    await test.step("dar ekran: Kitaplığım üst çubukta, taşma yok; sonuçsuz arama başlığı dolu öneri formuna götürür", async () => {
      const size = page.viewportSize();
      await page.setViewportSize({ width: 320, height: 720 });
      await page.goto("/");
      await topbar(page).getByRole("link", { name: "Kitaplığım" }).click();
      await expect(page.getByRole("list", { name: "Kitaplığım" })).toBeVisible();
      await expectNoHorizontalOverflow(page);

      const query = "Katalogda olmayan bir kitap";
      await page.goto(`/?q=${encodeURIComponent(query)}`);
      await expect(page.getByRole("heading", { name: "Sonuç bulunamadı" })).toBeVisible();
      await expectNoHorizontalOverflow(page);
      await page.getByRole("link", { name: "Kitap öner" }).click();
      await expect(page.getByRole("heading", { name: "Kitap öner", level: 1 })).toBeVisible();
      await expect(page.getByLabel("Başlık")).toHaveValue(query);
      await expectNoHorizontalOverflow(page);
      if (size) await page.setViewportSize(size);
    });

    await test.step("Hesabım sayfası menüden açılır", async () => {
      await openAccountMenu(page);
      await page.getByRole("link", { name: "Hesabım" }).click();
      await expect(page.getByRole("heading", { name: "Hesabım", level: 1 })).toBeVisible();
      await expect(page.getByRole("heading", { name: "Parola değiştir" })).toBeVisible();
    });

    expect(errors, "sayfalarda yakalanmamış hata olmamalı").toEqual([]);
  } catch (err) {
    failure = err;
  }

  // Temizlik her durumda denenir; asıl hatayı örtmez. O da olmazsa hesap silinince her şey gider.
  try {
    await openBook(page);
    await removeFromLibraryIfAny(page);
  } catch (err) {
    failure ??= err;
  }
  await context.close();
  if (failure !== undefined) throw failure;
});

/** Kitabın sayfasını tam yüklemeyle açar (oturum çerezle geri gelir) ve başlığını döndürür. */
async function openBook(page: Page): Promise<string> {
  await page.goto(BOOK_PATH);
  await expect(accountButton(page)).toBeVisible();
  const heading = page.getByRole("heading", { level: 1 });
  await expect(heading).toBeVisible();
  // Durum yüklenene kadar raf düğmeleri pasif.
  await expect(moreButton(page)).toBeEnabled();
  return ((await heading.textContent()) ?? "").trim();
}

/** Kitap kitaplıktaysa çıkarır. Okuma geçmişi çıkarmakla silinmez; o satır hesapla birlikte gider. */
async function removeFromLibraryIfAny(page: Page): Promise<void> {
  if (await addButton(page).isVisible()) return;
  await moreButton(page).click();
  await page.getByRole("menuitem", { name: "Kitaplığımdan çıkar" }).click();
  await page.getByRole("dialog").getByRole("button", { name: "Çıkar", exact: true }).click();
  await expect(addButton(page)).toBeEnabled();
}

/** Özet sayfasında bu ayın biten okuma sayısı; hiç okuma yoksa grafik çizilmez, sayı 0'dır. */
async function finishedThisMonth(page: Page): Promise<number> {
  await page.goto("/library/stats");
  await expect(tabs(page).getByRole("link", { name: "Özet" })).toHaveAttribute("aria-current", "page");
  const empty = page.getByRole("heading", { name: /biten okuma yok$/ });
  const chart = page.getByRole("list", { name: /aylara göre biten okumalar$/ });
  await expect(empty.or(chart)).toBeVisible();
  if (await empty.isVisible()) return 0;
  // Tarayıcının yerel ayı: sayfa da "bugün"ü tarayıcıdan alır (lib/day.ts).
  const month = MONTHS[await page.evaluate(() => new Date().getMonth())]!;
  const text = await chart.getByRole("listitem").filter({ hasText: new RegExp(`^${month}: \\d+ okuma`) }).textContent();
  return Number(text!.match(/: (\d+) okuma/)![1]);
}

/** Odak göstergesini taşıyan iki özellik: çerçeve (outline) ve halka (box-shadow). */
function focusStyle(target: Locator): Promise<string> {
  return target.evaluate((el) => {
    const s = getComputedStyle(el);
    return `${s.outlineStyle} ${s.outlineWidth} ${s.outlineColor} | ${s.boxShadow}`;
  });
}

/**
 * Öğe odakta VE odağı görünür: çerçevesi ya da halkası odaksız hâlinden (`rest`) farklı çizilir.
 * Yoklamayla: halka bir geçişle gelir, ilk karede eski değer okunabilir.
 */
async function expectVisibleFocus(target: Locator, rest: string, what: string): Promise<void> {
  await expect(target, `${what}: klavye odağı burada olmalı`).toBeFocused();
  await expect.poll(() => focusStyle(target), { message: `${what}: klavye odağı görünür olmalı` }).not.toBe(rest);
}
