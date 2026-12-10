// e2e-live/reading-summary.spec.ts — yayındaki sitede okuma özeti ve kişisel ana sayfa, GİRİŞSİZ (Faz 20, #175).
//
// NEDEN VAR: özet sayfası ayrı bir parça (lazy) ve yeni bir rota; yayından sonra üç şey ancak gerçek
// sitede görülür: NGINX /library/stats adresini uygulamaya veriyor (derin bağlantı 404 değil), rota
// koruması girişsiz ziyaretçiyi giriş sayfasına gönderiyor ve ana sayfa ziyaretçiye şeridi çizmiyor,
// kitaplık ucunu da sormuyor.
//
// CANLIYA NE BIRAKIR: hiçbir şey. Yalnız okur; oturum açmaz, hesap kullanmaz. Girişli akış (şeritte
// ilerleme, bitirme, özetin artması) yerelde e2e/library.spec.ts'te; canlıda okuma verisi yazmıyoruz.
import { expect, test } from "@playwright/test";

test("okuma özeti: girişsiz ziyaretçi giriş sayfasına gider; ana sayfada şerit yok", async ({ page }) => {
  const errors: string[] = [];
  page.on("pageerror", (err) => errors.push(err.message));
  const library: string[] = [];
  page.on("request", (req) => {
    const { pathname } = new URL(req.url());
    if (pathname.startsWith("/api/me/")) library.push(pathname);
  });

  await test.step("derin bağlantı: /library/stats giriş sayfasına yönlenir", async () => {
    const res = await page.goto("/library/stats?year=2026");
    expect(res?.status(), "NGINX derin bağlantıyı uygulamaya vermeli").toBe(200);
    await expect(page).toHaveURL(/\/login$/);
    await expect(page.getByLabel("E-posta")).toBeVisible();
  });

  await test.step("ana sayfa: ziyaretçiye şerit çizilmez", async () => {
    await page.goto("/");
    await expect(page.getByRole("list", { name: "Kitaplar" }).getByRole("listitem").first()).toBeVisible();
    await expect(page.getByRole("heading", { name: "Şu an okuyorum" })).toHaveCount(0);
  });

  expect(library, "girişsiz ziyaretçi için kullanıcıya özel uç sorulmamalı").toEqual([]);
  expect(errors, "sayfada yakalanmamış hata olmamalı").toEqual([]);
});
