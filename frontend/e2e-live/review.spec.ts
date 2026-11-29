// e2e-live/review.spec.ts — yayındaki sitede inceleme akışı, üç tarayıcı bağlamıyla (#128).
//
// NEDEN VAR: yayından sonraki doğrulamada iki şey tek oturumla görülemiyor. Kendi incelemen "yazar
// kipinde" açık görünür (başka okurun kısmi spoiler'ı için ikinci hesap gerekir) ve kendi incelemende
// "gizle" düğmesi çıkmaz (gizleme için yönetici + başka okurun incelemesi gerekir). Bu senaryo ikisini
// de geçici iki hesapla yapar (scripts/live-check.sh açar ve siler): okur yazar, ziyaretçi okur,
// yönetici gizleyip geri açar, okur siler.
//
// CANLIYA NE BIRAKIR: inceleme silinir, sayım baştaki değerine döner. KALAN tek iz audit kaydındaki
// satırlardır (inceleme yazma/silme ve gizleme/geri açma); gerekçede koşu kimliği yazar.
// Koşu sırasında inceleme birkaç saniye herkese açıktır.
//
// YARIDA KALIRSA: temizlik yine denenir; o da olmazsa iş akışı okurun hesabını siler, inceleme de
// onunla gider (ON DELETE CASCADE).
import { expect, test, type Browser, type Page } from "@playwright/test";

import { topbar, uiLogin } from "../e2e/helpers";
import { BOOK_PATH, RUN_ID, admin, reader } from "./env";

/** Açık kısım: ziyaretçi bunu düğmeye basmadan görür. */
const OPEN = `Canlı kontrol ${RUN_ID} (otomatik, silinecek). Sonu`;
/** Spoiler parçası: düğmeye basılana kadar sayfanın HTML'inde olmamalı. */
const PIECE = `GIZLI-${RUN_ID}`;
const REASON = `canlı kontrol ${RUN_ID}; hemen geri açılır`;

const reviews = (p: Page) => p.getByRole("region", { name: /^İncelemeler/ });
const myReview = (p: Page) => p.getByRole("region", { name: "Senin incelemen" });
const editor = (p: Page) => p.getByRole("form", { name: "İncelemeni yaz" });
const field = (p: Page) => editor(p).getByRole("textbox", { name: "İncelemen" });
const tool = (p: Page, name: string) => editor(p).getByRole("toolbar", { name: "Biçim" }).getByRole("button", { name, exact: true });
const spoilerTool = (p: Page) => tool(p, "Spoiler");
/** İç içe liste (#135): düğmeyle yazılır, sunucu kabul eder, okuyan iç içe görür. */
const OUTER = "üst madde";
const INNER = "alt madde";
/** Bu koşunun incelemesinin listedeki kartı (ziyaretçinin ve yöneticinin gördüğü). */
const card = (p: Page) => reviews(p).getByRole("listitem").filter({ hasText: OPEN });
const toasts = (p: Page) => p.getByRole("region", { name: "Bildirimler" });

test("inceleme: okur yazar, ziyaretçi parçayı düğmeyle açar, yönetici gizleyip geri açar, okur siler", async ({ browser }) => {
  const errors: string[] = [];
  const readerPage = await signedIn(browser, reader(), errors);
  const visitorPage = await open(browser, errors);
  let failure: unknown;
  try {
    await deleteMyReviewIfAny(readerPage); // yerelde aynı hesapla yeniden koşulduysa
    await visitorPage.goto(BOOK_PATH);
    const before = await reviewCount(visitorPage);

    await test.step("okur kısmi spoiler'lı inceleme yazar", async () => {
      await readerPage.getByRole("button", { name: "İnceleme yaz" }).click();
      await field(readerPage).click();
      await readerPage.keyboard.type(`${OPEN} `);
      await spoilerTool(readerPage).click();
      await readerPage.keyboard.type(PIECE);
      await spoilerTool(readerPage).click();
      await readerPage.keyboard.type(" diye biter.");
      // İç içe liste, girinti düğmesiyle (#135). Fareyle tıklamada imleç editörde kalır.
      await readerPage.keyboard.press("Enter");
      await tool(readerPage, "Madde listesi").click();
      await readerPage.keyboard.type(OUTER);
      await readerPage.keyboard.press("Enter");
      await readerPage.keyboard.type(INNER);
      await tool(readerPage, "Girintiyi artır").click();
      await expect(field(readerPage).locator("ul ul > li")).toHaveText(INNER);
      await editor(readerPage).getByRole("button", { name: "Kaydet" }).click();
      // Yazar kipi: kendi incelemende parça açık ve işaretli görünür.
      await expect(myReview(readerPage).locator("mark")).toHaveText(PIECE);
      await expect(myReview(readerPage).locator("ul ul > li")).toHaveText(INNER);
    });

    await test.step("ziyaretçi: parça sayfada yok, düğmesi klavyeyle açar", async () => {
      await visitorPage.reload();
      await expect(card(visitorPage)).toBeVisible();
      expect(await reviewCount(visitorPage)).toBe(before + 1);
      expect(await visitorPage.content(), "spoiler parçası açılmadan HTML'de olmamalı").not.toContain(PIECE);
      await expect(card(visitorPage).getByText("Spoiler içeriyor")).toHaveCount(0); // tamamı spoiler değil
      // Kaydedilen iç içe liste sunucudan geri geldi ve okuma tarafı onu iç içe çizdi.
      await expect(card(visitorPage).locator("ul > li").first()).toContainText(OUTER);
      await expect(card(visitorPage).locator("ul ul > li")).toHaveText(INNER);
      const toggle = card(visitorPage).getByRole("button", { name: "Spoiler'ı göster" });
      await expect(toggle).toHaveAttribute("aria-expanded", "false");
      await toggle.focus();
      await visitorPage.keyboard.press("Enter");
      await expect(card(visitorPage).getByText(PIECE)).toBeVisible();
      await expect(card(visitorPage).getByRole("button", { name: "Spoiler'ı gizle" })).toHaveAttribute("aria-expanded", "true");
      // Okuyan düzenleyiciyi indirmez (ayrı parça, yalnız yazarken yüklenir).
      const editorChunks = await visitorPage.evaluate(
        () => performance.getEntriesByType("resource").filter((r) => /\/assets\/ReviewRichEditor-.*\.js$/.test(r.name)).length,
      );
      expect(editorChunks, "ziyaretçi düzenleyici parçasını indirmemeli").toBe(0);
    });

    const adminPage = await signedIn(browser, admin(), errors);
    try {
      await test.step("yönetici gerekçeyle gizler: listeden kalkar, sahibi gerekçeyi görür", async () => {
        await card(adminPage).getByRole("button", { name: "gizle", exact: true }).click();
        const dialog = adminPage.getByRole("dialog");
        await dialog.getByLabel("Gerekçe").fill(REASON);
        await dialog.getByRole("button", { name: "Gizle", exact: true }).click();
        await expect(toasts(adminPage)).toContainText("İnceleme gizlendi");

        await visitorPage.reload();
        await expect(reviews(visitorPage)).toBeVisible();
        await expect(card(visitorPage)).toHaveCount(0);
        expect(await reviewCount(visitorPage)).toBe(before);

        await reloadSignedIn(readerPage);
        await expect(myReview(readerPage)).toContainText(`Bu inceleme yönetici tarafından gizlendi: ${REASON}`);
      });

      await test.step("yönetici geri açar: listeye döner, not kalkar", async () => {
        await reviews(adminPage).getByRole("button", { name: "Geri aç" }).click();
        await expect(toasts(adminPage)).toContainText("İnceleme yeniden yayında");

        await visitorPage.reload();
        await expect(card(visitorPage)).toBeVisible();

        await reloadSignedIn(readerPage);
        await expect(myReview(readerPage).locator("mark")).toHaveText(PIECE);
        await expect(myReview(readerPage)).not.toContainText("gizlendi");
      });
    } finally {
      await adminPage.context().close();
    }

    await test.step("okur siler: sayım baştaki değerine döner", async () => {
      await deleteMyReviewIfAny(readerPage);
      await visitorPage.reload();
      await expect(reviews(visitorPage)).toBeVisible();
      await expect(card(visitorPage)).toHaveCount(0);
      expect(await reviewCount(visitorPage)).toBe(before);
    });

    expect(errors, "sayfalarda yakalanmamış hata olmamalı").toEqual([]);
  } catch (err) {
    failure = err;
  }

  // Temizlik her durumda denenir; asıl hatayı örtmez.
  try {
    await reloadSignedIn(readerPage);
    await deleteMyReviewIfAny(readerPage);
  } catch (err) {
    failure ??= err;
  }
  await readerPage.context().close();
  await visitorPage.context().close();
  if (failure !== undefined) throw failure;
});

/** Yeni, çerezsiz bir bağlamda sayfa; yakalanmamış sayfa hatalarını toplar. */
async function open(browser: Browser, errors: string[]): Promise<Page> {
  const context = await browser.newContext();
  const page = await context.newPage();
  page.on("pageerror", (err) => errors.push(err.message));
  return page;
}

/** Arayüzden giriş yapıp kitabın sayfasına gider. Görünen ad üst çubuktan okunur (ayrı bir sır olmasın). */
async function signedIn(browser: Browser, who: { email: string; password: string }, errors: string[]): Promise<Page> {
  const page = await open(browser, errors);
  await uiLogin(page, who.email, who.password);
  await expect(topbar(page).getByRole("button", { name: /^Hesap menüsü/ })).toBeVisible();
  // SPA gezintisi değil tam yükleme: oturumun çerezle geri gelmesini bekleriz.
  await page.goto(BOOK_PATH);
  await expect(topbar(page).getByRole("button", { name: /^Hesap menüsü/ })).toBeVisible();
  return page;
}

async function reloadSignedIn(page: Page): Promise<void> {
  await page.goto(BOOK_PATH);
  await expect(topbar(page).getByRole("button", { name: /^Hesap menüsü/ })).toBeVisible();
}

/** Okurun bu kitapta incelemesi varsa (gizli olsa da) arayüzden siler. */
async function deleteMyReviewIfAny(page: Page): Promise<void> {
  const write = page.getByRole("button", { name: "İnceleme yaz" });
  await expect(write.or(myReview(page))).toBeVisible();
  if (await write.isVisible()) return;
  await myReview(page).getByRole("button", { name: "Sil" }).click();
  await page.getByRole("dialog").getByRole("button", { name: "Sil", exact: true }).click();
  await expect(write).toBeVisible();
}

/** "İncelemeler (3)" → 3 */
async function reviewCount(page: Page): Promise<number> {
  const heading = reviews(page).getByRole("heading", { name: /^İncelemeler \(\d+\)$/ });
  await expect(heading).toBeVisible();
  return Number(/\((\d+)\)/.exec((await heading.textContent()) ?? "")![1]);
}
