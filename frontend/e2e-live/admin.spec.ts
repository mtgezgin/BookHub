// e2e-live/admin.spec.ts — yayındaki sitede YÖNETİCİ ekranı ve rol sınırı (F41, #180).
//
// NEDEN VAR: girişli doğrulama otomatik (kullanıcı kararı, 2026-12-11); bu dosya yöneticinin payı.
// reader.spec.ts okurun akışını, review.spec.ts inceleme gizlemeyi (yöneticinin canlıdaki tek yazan
// işlemi; kendini geri alır) sınar.
//
// NE SINAR:
//  1. Yönetici: üst çubukta "Moderasyon" bağlantısı; sayfa açılır, kuyruğun dört durumu da sunucudan
//     200 ile gelir (liste ya da "Bu listede kitap yok."), hata kutusu çıkmaz.
//  2. Rol sınırı, arayüz: okurda "Moderasyon" bağlantısı yok; /admin adresi "yetkin yok" der.
//  3. Rol sınırı, sunucu: /api/admin/books okurun token'ıyla 403, token'sız 401 döner. Arayüzdeki koruma
//     yalnız kullanıcı deneyimidir (App.tsx RequireRole); asıl kapı budur.
//
// CANLIYA NE BIRAKIR: hiçbir şey; yalnız okur. Hiçbir düğmeye (Onayla, Reddet, Arşivle, tür ekleme)
// BASILMAZ: kataloğa yazan yönetici işlemleri hesap silinince geri gitmez, canlıda sınanmaz (CLAUDE.md).
// Onların senaryosu yerelde: e2e/moderation.spec.ts.
//
// GİRİŞ BÜTÇESİ: 2 giriş (yönetici + okur), ayrı tarayıcı bağlamlarında (storageState paylaşılmaz:
// iki bağlam aynı refresh çerezini yenilemeye kalkarsa sunucu aileyi iptal eder).
import { expect, test, type Browser, type Page } from "@playwright/test";

import { topbar, uiLogin } from "../e2e/helpers";
import { admin, reader } from "./env";

const STATUSES = ["Bekleyen", "Yayında", "Reddedilen", "Arşiv"];

const accountButton = (p: Page) => topbar(p).getByRole("button", { name: /^Hesap menüsü/ });
const moderationLink = (p: Page) => topbar(p).getByRole("link", { name: "Moderasyon" });
const isQueueRequest = (url: string) => new URL(url).pathname === "/api/admin/books";

test("yönetici: moderasyon kuyruğunun her durumu açılır", async ({ browser }) => {
  const errors: string[] = [];
  const page = await signedIn(browser, admin(), errors);
  try {
    // Sayfa açılırken ilk durumun (Bekleyen) isteği gider.
    const first = page.waitForResponse((res) => isQueueRequest(res.url()));
    await moderationLink(page).click();
    expect((await first).status(), "kuyruğun ilk isteği").toBe(200);
    await expect(page.getByRole("heading", { name: "Moderasyon", level: 1 })).toBeVisible();

    const statusGroup = page.getByRole("group", { name: "Durum" });
    const queue = page.getByRole("list", { name: "Moderasyon kuyruğu" });
    const empty = page.getByText("Bu listede kitap yok.");
    for (const status of STATUSES) {
      await test.step(`durum: ${status}`, async () => {
        const button = statusGroup.getByRole("button", { name: status, exact: true });
        if ((await button.getAttribute("aria-pressed")) !== "true") {
          const loaded = page.waitForResponse((res) => isQueueRequest(res.url()));
          await button.click();
          expect((await loaded).status(), `${status} isteği`).toBe(200);
        }
        await expect(button).toHaveAttribute("aria-pressed", "true");
        await expect(queue.getByRole("listitem").first().or(empty)).toBeVisible();
        await expect(page.getByRole("alert")).toHaveCount(0);
      });
    }

    // Demo katalog yayında: "Yayında" durumu boş olamaz.
    await statusGroup.getByRole("button", { name: "Yayında", exact: true }).click();
    await expect(queue.getByRole("listitem").first()).toBeVisible();
    await expect(page.getByRole("form", { name: "Yeni tür" })).toBeVisible();

    expect(errors, "sayfalarda yakalanmamış hata olmamalı").toEqual([]);
  } finally {
    await page.context().close();
  }
});

test("okur: moderasyona arayüzden de sunucudan da giremez", async ({ browser }) => {
  const errors: string[] = [];
  const page = await signedIn(browser, reader(), errors);
  try {
    await expect(moderationLink(page)).toHaveCount(0);

    await page.goto("/admin");
    await expect(accountButton(page)).toBeVisible();
    await expect(page.getByRole("alert")).toHaveText("Bu sayfa için yetkin yok.");
    await expect(page.getByRole("heading", { name: "Moderasyon" })).toHaveCount(0);

    // Okurun token'ı: arayüzün kendi isteğinden okunur (bellekte durur, çerezde değil). Değeri hiçbir
    // yere yazılmaz; yalnız aşağıdaki tek isteğe taşınır.
    const own = page.waitForRequest((req) => new URL(req.url()).pathname.startsWith("/api/me/") && !!req.headers()["authorization"]);
    await page.goto("/library");
    const authorization = (await own).headers()["authorization"]!;

    const asReader = await page.request.get("/api/admin/books", { headers: { Authorization: authorization } });
    expect(asReader.status(), "okurun token'ıyla yönetici API'si").toBe(403);
    const anonymous = await page.request.get("/api/admin/books");
    expect(anonymous.status(), "token'sız yönetici API'si").toBe(401);

    expect(errors, "sayfalarda yakalanmamış hata olmamalı").toEqual([]);
  } finally {
    await page.context().close();
  }
});

/** Yeni bir bağlamda arayüzden giriş yapar; yakalanmamış sayfa hatalarını toplar. */
async function signedIn(browser: Browser, who: { email: string; password: string }, errors: string[]): Promise<Page> {
  const context = await browser.newContext();
  const page = await context.newPage();
  page.on("pageerror", (err) => errors.push(err.message));
  await uiLogin(page, who.email, who.password);
  await expect(accountButton(page)).toBeVisible();
  return page;
}
