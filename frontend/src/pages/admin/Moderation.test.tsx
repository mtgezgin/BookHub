import { act } from "react";
import { createRoot } from "react-dom/client";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type { AdminBook, BookStatus, Page } from "../../api/types";
import { withQuery } from "../../test/render";

(globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }).IS_REACT_ACT_ENVIRONMENT = true;

// Gerçek ApiError korunur; api nesnesi testte düz fonksiyonlarla doldurulur.
vi.mock("../../api/client", async (importOriginal) => ({
  ...(await importOriginal<typeof import("../../api/client")>()),
  api: {},
}));

import { api, ApiError } from "../../api/client";
import { ToastProvider } from "../../components/toast";
import { Moderation } from "./Moderation";

const calls: Record<string, unknown[][]> = {};
function stub(impls: Record<string, (...a: any[]) => unknown>) {
  for (const [k, f] of Object.entries(impls)) {
    (api as unknown as Record<string, unknown>)[k] = (...args: unknown[]) => {
      (calls[k] ??= []).push(args);
      return f(...args);
    };
  }
}

const book = (id: number, status: BookStatus): AdminBook => ({
  id, title: `Kitap ${id}`, slug: `kitap-${id}`, author: "Yazar", description: "", cover_url: "",
  publication_year: null, page_count: null, language: "tr", genres: [], average_rating: null, rating_count: 0,
  created_at: "2026-09-01T00:00:00Z", updated_at: "", status, submitted_by: null, rejection_reason: null,
  moderated_by: null, moderated_at: null,
});
const pageOf = (items: AdminBook[]): Page<AdminBook> => ({ items, total: items.length, limit: 20, offset: 0 });

const cleanup: (() => void)[] = [];
afterEach(() => cleanup.splice(0).forEach((f) => f()));
beforeEach(() => {
  for (const k of Object.keys(calls)) delete calls[k];
  stub({ adminBooks: async () => pageOf([book(1, "PENDING")]) });
});

const flush = async () => {
  for (let i = 0; i < 3; i++) await act(async () => {});
};

async function render() {
  const el = document.createElement("div");
  document.body.appendChild(el);
  const root = createRoot(el);
  act(() => root.render(withQuery(<ToastProvider><Moderation /></ToastProvider>)));
  cleanup.push(() => {
    act(() => root.unmount());
    el.remove();
  });
  await flush();
  return el;
}
const button = (el: ParentNode, text: string) =>
  Array.from(el.querySelectorAll("button")).find((b) => b.textContent === text);
const QUEUE = 'ul[aria-label="Moderasyon kuyruğu"] > li';
const alertText = (el: HTMLElement) => el.querySelector("[role=alert]")?.textContent ?? null;
// Diyalog document.body'ye "portal"la çizilir (sayfanın kutusunun dışında).
const dialog = () => document.querySelector<HTMLElement>("[role=dialog]");
const dialogButton = (text: string) => Array.from(dialog()!.querySelectorAll("button")).find((b) => b.textContent === text)!;

describe("Moderation", () => {
  it("\"Reddet\" gerekçe soran bir diyalog açar; \"Vazgeç\" api.reject'i ÇAĞIRMAZ", async () => {
    stub({ reject: async () => book(1, "REJECTED") });
    const el = await render();
    await act(async () => button(el, "Reddet")!.click());
    expect(dialog()!.textContent).toContain("geri alınamaz");
    await act(async () => dialogButton("Vazgeç").click());
    expect(dialog()).toBeNull();
    expect(calls.reject).toBeUndefined();
  });

  it("başarılı işlem kısa bir bildirimle onaylanır", async () => {
    stub({ approve: async () => book(1, "APPROVED") });
    const el = await render();
    await act(async () => button(el, "Onayla")!.click());
    await flush();
    expect(el.querySelector('[aria-label="Bildirimler"]')!.textContent).toContain("“Kitap 1” yayına alındı");
  });

  it("başarısız işlem (409 invalid_transition) mesajını ErrorBox'ta gösterir", async () => {
    stub({ approve: () => Promise.reject(new ApiError(409, "invalid_transition", "APPROVED ✗ approve")) });
    const el = await render();
    await act(async () => button(el, "Onayla")!.click());
    await flush();
    expect(alertText(el)).toBe("APPROVED ✗ approve");
  });

  it("başarılı işlem sayfayı yeniden yükler", async () => {
    stub({ approve: async () => book(1, "APPROVED") });
    const el = await render();
    const before = calls.adminBooks.length;
    await act(async () => button(el, "Onayla")!.click());
    await flush();
    expect(calls.approve).toEqual([[1]]);
    expect(calls.adminBooks).toHaveLength(before + 1);
    expect(alertText(el)).toBeNull();
  });

  it("düğmeler statüye göre: PENDING onay/red, APPROVED arşiv, ARCHIVED geri yayın", async () => {
    stub({ adminBooks: async () => pageOf([book(1, "PENDING"), book(2, "APPROVED"), book(3, "ARCHIVED"), book(4, "REJECTED")]) });
    const el = await render();
    const labels = Array.from(el.querySelectorAll(QUEUE)).map((li) =>
      Array.from(li.querySelectorAll("button")).map((b) => b.textContent),
    );
    expect(labels).toEqual([["Onayla", "Reddet"], ["Arşivle"], ["Geri yayınla"], []]);
  });

  it("seçili sekme aria-pressed=true, diğerleri false", async () => {
    const el = await render();
    expect(button(el, "Bekleyen")!.getAttribute("aria-pressed")).toBe("true");
    expect(button(el, "Yayında")!.getAttribute("aria-pressed")).toBe("false");
  });

  it("sekme değiştirmek görünen hatayı temizler", async () => {
    stub({ approve: () => Promise.reject(new ApiError(409, "invalid_transition", "geçersiz geçiş")) });
    const el = await render();
    await act(async () => button(el, "Onayla")!.click());
    await flush();
    expect(alertText(el)).toBe("geçersiz geçiş");
    await act(async () => button(el, "Yayında")!.click());
    await flush();
    expect(alertText(el)).toBeNull();
    expect(calls.adminBooks.at(-1)).toEqual(["APPROVED", 0]);
  });

  it.each(["spam", ""])("gerekçe %j ile onaylanınca api.reject o gerekçeyle çağrılır, diyalog kapanır", async (reason) => {
    stub({ reject: async () => book(1, "REJECTED") });
    const el = await render();
    const before = calls.adminBooks.length;
    await act(async () => button(el, "Reddet")!.click());
    const ta = dialog()!.querySelector("textarea")!;
    act(() => {
      Object.getOwnPropertyDescriptor(HTMLTextAreaElement.prototype, "value")!.set!.call(ta, reason);
      ta.dispatchEvent(new Event("input", { bubbles: true }));
    });
    await act(async () => dialogButton("Reddet").click());
    await flush();
    expect(calls.reject).toEqual([[1, reason]]);
    expect(calls.adminBooks).toHaveLength(before + 1);
    expect(dialog()).toBeNull();
  });

  it("\"Geri yayınla\" api.restoreBook'u çağırır ve listeyi yeniden yükler", async () => {
    stub({ adminBooks: async () => pageOf([book(3, "ARCHIVED")]), restoreBook: async () => book(3, "APPROVED") });
    const el = await render();
    const before = calls.adminBooks.length;
    await act(async () => button(el, "Geri yayınla")!.click());
    await flush();
    expect(calls.restoreBook).toEqual([[3]]);
    expect(calls.adminBooks).toHaveLength(before + 1);
  });

  it("\"Arşivle\" api.archive'ı çağırır ve listeyi yeniden yükler", async () => {
    stub({ adminBooks: async () => pageOf([book(2, "APPROVED")]), archive: async () => book(2, "ARCHIVED") });
    const el = await render();
    const before = calls.adminBooks.length;
    await act(async () => button(el, "Arşivle")!.click());
    await flush();
    expect(calls.archive).toEqual([[2]]);
    expect(calls.adminBooks).toHaveLength(before + 1);
  });

  it("red gerekçesi olan kitapta \"Red gerekçesi: …\" satırı çizilir", async () => {
    stub({ adminBooks: async () => pageOf([{ ...book(4, "REJECTED"), rejection_reason: "kopya içerik" }, book(5, "REJECTED")]) });
    const el = await render();
    const items = Array.from(el.querySelectorAll(QUEUE));
    expect(items[0].querySelector("p")!.textContent).toBe("Red gerekçesi: kopya içerik");
    expect(items[1].querySelector("p")).toBeNull();
  });

  it("boş kuyruk \"Bu listede kitap yok.\" gösterir", async () => {
    stub({ adminBooks: async () => pageOf([]) });
    const el = await render();
    expect(el.textContent).toContain("Bu listede kitap yok.");
    expect(el.querySelectorAll(QUEUE)).toHaveLength(0);
  });

  async function submitGenre(el: HTMLElement, name: string) {
    const input = el.querySelector<HTMLInputElement>('form[aria-label="Yeni tür"] input')!;
    act(() => {
      Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, "value")!.set!.call(input, name);
      input.dispatchEvent(new Event("input", { bubbles: true }));
    });
    await act(async () => {
      input.form!.dispatchEvent(new Event("submit", { bubbles: true, cancelable: true }));
    });
    await flush();
    return input;
  }

  it("tür oluşturma başarılıysa girdiyi temizler", async () => {
    stub({ createGenre: async (name: string) => ({ id: 9, name, slug: "bilim-kurgu" }) });
    const el = await render();
    const input = await submitGenre(el, "Bilim Kurgu");
    expect(calls.createGenre).toEqual([["Bilim Kurgu"]]);
    expect(input.value).toBe("");
  });

  it("tür oluşturma hata verirse girdi korunur", async () => {
    stub({ createGenre: () => Promise.reject(new ApiError(409, "genre_conflict", "bu tür zaten var")) });
    const el = await render();
    const input = await submitGenre(el, "Roman");
    expect(input.value).toBe("Roman");
    expect(alertText(el)).toBe("bu tür zaten var");
  });

  it("işlem sürerken aynı düğmeye ikinci tıklama ikinci isteği göndermez; hata sonrası düğme yeniden kullanılır", async () => {
    let fail!: () => void;
    stub({ approve: () => new Promise((_, rej) => { fail = () => rej(new ApiError(500, "internal", "onaylanamadı")); }) });
    const el = await render();
    await act(async () => {
      button(el, "Onayla")!.click();
      button(el, "Onayla")!.click();
    });
    expect(calls.approve).toHaveLength(1);
    expect(button(el, "Onayla")!.disabled).toBe(true);
    await act(async () => fail());
    await flush();
    expect(alertText(el)).toBe("onaylanamadı");
    expect(button(el, "Onayla")!.disabled).toBe(false);
  });

  it("tür formu iki kez gönderilse de tek istek gider", async () => {
    let done!: () => void;
    stub({ createGenre: (name: string) => new Promise((res) => { done = () => res({ id: 9, name, slug: "roman" }); }) });
    const el = await render();
    const input = el.querySelector<HTMLInputElement>('form[aria-label="Yeni tür"] input')!;
    act(() => {
      Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, "value")!.set!.call(input, "Roman");
      input.dispatchEvent(new Event("input", { bubbles: true }));
    });
    await act(async () => {
      input.form!.dispatchEvent(new Event("submit", { bubbles: true, cancelable: true }));
      input.form!.dispatchEvent(new Event("submit", { bubbles: true, cancelable: true }));
    });
    expect(calls.createGenre).toHaveLength(1);
    await act(async () => done());
    await flush();
  });

  it("başarılı işlem bittiğinde koruma kalkar: başka bir satırın işlemi yeni istek gönderir", async () => {
    let succeed!: () => void;
    stub({
      adminBooks: async () => pageOf([book(1, "PENDING"), book(2, "PENDING")]),
      approve: () => new Promise((res) => { succeed = () => res(book(1, "APPROVED")); }),
    });
    const el = await render();
    const approveOf = (title: string) =>
      Array.from(el.querySelectorAll(QUEUE)).find((li) => li.textContent!.includes(title))!.querySelector("button")!;
    await act(async () => approveOf("Kitap 1").click());
    expect(approveOf("Kitap 2").disabled).toBe(true);
    await act(async () => succeed());
    await flush();
    expect(approveOf("Kitap 2").disabled).toBe(false);
    await act(async () => approveOf("Kitap 2").click());
    expect(calls.approve).toHaveLength(2);
    await act(async () => succeed());
    await flush();
  });

  it("koruma liste yeniden yüklenene kadar sürer: istek dönse de satır güncellenmeden ikinci onay gitmez", async () => {
    stub({ approve: async () => book(1, "APPROVED") });
    const el = await render();
    let reloaded!: () => void;
    stub({ adminBooks: () => new Promise((res) => { reloaded = () => res(pageOf([])); }) });
    await act(async () => button(el, "Onayla")!.click());
    await flush();
    await act(async () => button(el, "Onayla")?.click());
    expect(calls.approve).toHaveLength(1);
    expect(button(el, "Onayla")!.disabled).toBe(true);
    await act(async () => reloaded());
    await flush();
    expect(button(el, "Onayla")).toBeUndefined();
  });

  it("işlem başarıyla bittiyse o satırın düğmeleri bu sekmede pasif kalır", async () => {
    stub({ approve: async () => book(1, "APPROVED") });
    const el = await render();
    // Yeniden yükleme ESKİ sayfayı döndürse bile (ör. adım geri, bayat cevap) ikinci onay gitmemeli.
    await act(async () => button(el, "Onayla")!.click());
    await flush();
    expect(button(el, "Onayla")!.disabled).toBe(true);
    await act(async () => button(el, "Onayla")!.click());
    expect(calls.approve).toHaveLength(1);
  });

  it("işlem sürerken sekme değişirse eski sekmenin listesi yeni sekmeye yazılmaz", async () => {
    let finish!: () => void;
    stub({
      approve: () => new Promise((res) => { finish = () => res(book(1, "APPROVED")); }),
      adminBooks: async (status: BookStatus) => pageOf([book(status === "PENDING" ? 1 : 2, status)]),
    });
    const el = await render();
    await act(async () => button(el, "Onayla")!.click());
    await act(async () => button(el, "Yayında")!.click());
    await flush();
    expect(el.querySelector(QUEUE)!.textContent).toContain("Kitap 2");
    await act(async () => finish());
    await flush();
    expect(el.querySelector(QUEUE)!.textContent).toContain("Kitap 2");
    expect(calls.adminBooks.at(-1)).toEqual(["APPROVED", 0]);
  });

  it("sekme değişince işlenmiş satır kaydı sıfırlanır: \"Bekleyen\"de onaylanan kitap \"Yayında\"da arşivlenebilir", async () => {
    stub({
      approve: async () => book(1, "APPROVED"),
      adminBooks: async (status: BookStatus) => pageOf([book(1, status)]),
    });
    const el = await render();
    await act(async () => button(el, "Onayla")!.click());
    await flush();
    await act(async () => button(el, "Yayında")!.click());
    await flush();
    expect(button(el, "Arşivle")!.disabled).toBe(false);
  });

  it("işlem sürerken açılan red diyaloğunda \"Reddet\" pasiftir, işlem bitince etkinleşir", async () => {
    let finish!: () => void;
    stub({
      adminBooks: async () => pageOf([book(1, "PENDING"), book(2, "PENDING")]),
      approve: () => new Promise((res) => { finish = () => res(book(2, "APPROVED")); }),
    });
    const el = await render();
    const rowButton = (title: string, text: string) =>
      Array.from(Array.from(el.querySelectorAll(QUEUE)).find((li) => li.textContent!.includes(title))!.querySelectorAll("button"))
        .find((b) => b.textContent === text)!;
    await act(async () => {
      rowButton("Kitap 2", "Onayla").click();
      rowButton("Kitap 1", "Reddet").click();
    });
    expect(dialogButton("Reddet").disabled).toBe(true);
    await act(async () => finish());
    await flush();
    expect(dialogButton("Reddet").disabled).toBe(false);
  });

  it("tür eklenirken \"Ekle\" pasiftir, istek bitince etkinleşir", async () => {
    let done!: () => void;
    stub({ createGenre: (name: string) => new Promise((res) => { done = () => res({ id: 9, name, slug: "roman" }); }) });
    const el = await render();
    await submitGenre(el, "Roman");
    expect(button(el, "Ekle")!.disabled).toBe(true);
    await act(async () => done());
    await flush();
    expect(button(el, "Ekle")!.disabled).toBe(false);
  });

  it("işlem sürerken sekme değişirse işaret yeni sekmeye taşınmaz: taşınan kitabın düğmesi orada açık", async () => {
    let finish!: () => void;
    stub({
      approve: () => new Promise((res) => { finish = () => res(book(1, "APPROVED")); }),
      adminBooks: async (status: BookStatus) => pageOf([book(1, status)]),
    });
    const el = await render();
    await act(async () => button(el, "Onayla")!.click());
    await act(async () => button(el, "Yayında")!.click());
    await flush();
    await act(async () => finish());
    await flush();
    expect(button(el, "Arşivle")!.disabled).toBe(false);
  });

  it("sekme değişirken yeni liste gelene kadar önceki sekmenin satırları görünür ama işlem göremez", async () => {
    let approved!: () => void;
    stub({
      adminBooks: (status: BookStatus) =>
        status === "PENDING"
          ? Promise.resolve(pageOf([book(1, "PENDING")]))
          : new Promise((res) => { approved = () => res(pageOf([book(2, "APPROVED")])); }),
    });
    const el = await render();
    await act(async () => button(el, "Yayında")!.click());
    await flush();
    // Yer tutucu: "Bekleyen"in satırı duruyor (ızgara boşalıp yanıp sönmesin), düğmeleri kilitli.
    expect(el.querySelector(QUEUE)!.textContent).toContain("Kitap 1");
    expect(button(el, "Onayla")!.disabled).toBe(true);
    expect(button(el, "Reddet")!.disabled).toBe(true);
    await act(async () => approved());
    await flush();
    expect(el.querySelector(QUEUE)!.textContent).toContain("Kitap 2");
    expect(button(el, "Arşivle")!.disabled).toBe(false);
  });

  it("son sayfadaki son kitap onaylanınca bir sayfa geri gidilir", async () => {
    let total = 21;
    stub({
      adminBooks: async (_s: BookStatus, offset: number) =>
        offset === 0
          ? { items: [book(1, "PENDING")], total, limit: 20, offset }
          : { items: total > 20 ? [book(21, "PENDING")] : [], total, limit: 20, offset },
      approve: async () => { total = 20; return book(21, "APPROVED"); },
    });
    const el = await render();
    await act(async () => button(el, "Sonraki →")!.click());
    await flush();
    expect(el.querySelector(QUEUE)!.textContent).toContain("Kitap 21");
    await act(async () => button(el, "Onayla")!.click());
    await flush();
    expect(calls.adminBooks.at(-1)).toEqual(["PENDING", 0]);
    expect(el.querySelector(QUEUE)!.textContent).toContain("Kitap 1");
    expect(el.textContent).not.toContain("Bu listede kitap yok.");
  });

  it("arşivlenip geri yayınlanan kitap Yayında sekmesinde yeniden arşivlenebilir", async () => {
    stub({
      adminBooks: async (status: BookStatus) => pageOf([book(1, status)]),
      archive: async () => book(1, "ARCHIVED"),
      restoreBook: async () => book(1, "APPROVED"),
    });
    const el = await render();
    await act(async () => button(el, "Yayında")!.click());
    await flush();
    await act(async () => button(el, "Arşivle")!.click());
    await flush();
    await act(async () => button(el, "Arşiv")!.click());
    await flush();
    await act(async () => button(el, "Geri yayınla")!.click());
    await flush();
    await act(async () => button(el, "Yayında")!.click());
    await flush();
    expect(button(el, "Arşivle")!.disabled).toBe(false);
  });

  describe("yazar çözme (Faz 19A)", () => {
    const required = () => Promise.reject(new ApiError(409, "authors_required", "kitabın yazarı kayıtlı değil"));
    const detail = (unmatched: string[], authors: { id: number; name: string; slug: string }[] = []) =>
      ({ ...book(1, "PENDING"), author: "Yeni Yazar, Eski Yazr", editions: [], authors, unmatched_authors: unmatched });
    const dialogText = () => dialog()?.textContent ?? "";
    const dialogButtons = (text: string) => Array.from(dialog()!.querySelectorAll("button")).filter((b) => b.textContent === text);

    it("onay \"yazar kayıtlı değil\" derse hata kutusu değil diyalog açılır; kayıtlı olmayan adlar listelenir", async () => {
      stub({ approve: required, adminBook: async () => detail(["Yeni Yazar", "Eski Yazr"]) });
      const el = await render();
      await act(async () => button(el, "Onayla")!.click());
      await flush();
      expect(alertText(el)).toBeNull();
      expect(dialogText()).toContain("yazar kayıtlı değil");
      expect(Array.from(dialog()!.querySelectorAll('ul[aria-label="Kayıtlı olmayan yazar adları"] li span')).map((s) => s.textContent)).toEqual(["Yeni Yazar", "Eski Yazr"]);
      expect(dialogButton("Onayla").disabled).toBe(true);
      expect(button(el, "Onayla")!.disabled).toBe(false); // satır işlenmiş sayılmaz
      expect(el.querySelector('[aria-label="Bildirimler"]')!.textContent).not.toContain("yayına alındı");
    });

    it("\"Yeni yazar olarak aç\": ad açılır, liste kısalır; hepsi hazır olunca diyalogdaki \"Onayla\" kitabı onaylar", async () => {
      let unmatched = ["Yeni Yazar"];
      let approvals = 0;
      stub({
        approve: () => (approvals++ === 0 ? required() : Promise.resolve(book(1, "APPROVED"))),
        adminBook: async () => detail(unmatched),
        createAuthor: async (name: string) => {
          unmatched = [];
          return { id: 9, name, slug: "yeni-yazar", bio: "" };
        },
      });
      const el = await render();
      await act(async () => button(el, "Onayla")!.click());
      await flush();
      await act(async () => dialogButtons("Yeni yazar olarak aç")[0].click());
      await flush();
      expect(calls.createAuthor).toEqual([["Yeni Yazar"]]);
      expect(dialogText()).toContain("Yazarlar hazır");
      expect(dialogButton("Onayla").disabled).toBe(false);
      await act(async () => dialogButton("Onayla").click());
      await flush();
      expect(dialog()).toBeNull();
      expect(calls.approve).toHaveLength(2);
      expect(el.querySelector('[aria-label="Bildirimler"]')!.textContent).toContain("“Kitap 1” yayına alındı");
    });

    it("var olan yazarları seçme: arama, sırayla seçim, çıkarma ve kaydetme", async () => {
      let saved = false;
      stub({
        approve: required,
        adminBook: async () => detail(saved ? [] : ["Eski Yazr"]),
        searchAuthors: async () => ({ items: [{ id: 4, name: "Eski Yazar", slug: "eski-yazar" }, { id: 6, name: "Eski Yazıcı", slug: "eski-yazici" }] }),
        setBookAuthors: async (_id: number, ids: number[]) => {
          saved = true;
          return detail([], ids.map((id) => ({ id, name: `Yazar ${id}`, slug: `yazar-${id}` })));
        },
      });
      const el = await render();
      await act(async () => button(el, "Onayla")!.click());
      await flush();
      const input = dialog()!.querySelector<HTMLInputElement>('input[aria-label="Yazar ara"]')!;
      const type = async (value: string) => {
        await act(async () => {
          Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, "value")!.set!.call(input, value);
          input.dispatchEvent(new Event("input", { bubbles: true }));
        });
        await flush();
      };
      await type("e");
      expect(calls.searchAuthors).toBeUndefined(); // tek harfle arama yapılmaz
      await type("eski");
      expect(calls.searchAuthors.at(-1)).toEqual(["eski"]);
      const pick = (name: string) => dialog()!.querySelector<HTMLButtonElement>(`button[aria-label="Seç: ${name}"]`)!;
      await act(async () => pick("Eski Yazıcı").click());
      await act(async () => pick("Eski Yazar").click());
      expect(dialog()!.querySelector(`button[aria-label="Seç: Eski Yazar"]`)).toBeNull(); // seçilen sonuçlardan düşer
      await act(async () => dialog()!.querySelector<HTMLButtonElement>('button[aria-label="Çıkar: Eski Yazıcı"]')!.click());
      await act(async () => pick("Eski Yazıcı").click());
      expect(Array.from(dialog()!.querySelectorAll('ol[aria-label="Seçilen yazarlar"] li')).map((li) => li.textContent)).toEqual(["Eski YazarÇıkar", "Eski YazıcıÇıkar"]);

      await act(async () => dialogButton("Seçilenleri kitabın yazarları yap").click());
      await flush();
      expect(calls.setBookAuthors).toEqual([[1, [4, 6]]]);
      expect(dialogText()).toContain("Yazarlar hazır");
      expect(dialogButton("Onayla").disabled).toBe(false);
    });

    it("yazar açılamazsa (ör. ad başkasının) hata diyaloğun içinde görünür; diyalog açık kalır", async () => {
      stub({
        approve: required,
        adminBook: async () => detail(["Yeni Yazar"]),
        createAuthor: () => Promise.reject(new ApiError(409, "author_exists", "bu adla bir yazar zaten var")),
      });
      const el = await render();
      await act(async () => button(el, "Onayla")!.click());
      await flush();
      await act(async () => dialogButtons("Yeni yazar olarak aç")[0].click());
      await flush();
      expect(dialog()!.querySelector("[role=alert]")!.textContent).toBe("bu adla bir yazar zaten var");
      expect(alertText(el)).toBeNull();
    });

    it("\"Kapat\" hiçbir şey değiştirmez; arşivden dönüşte de aynı diyalog açılır", async () => {
      stub({
        adminBooks: async (status: BookStatus) => pageOf([book(1, status)]),
        restoreBook: required,
        adminBook: async () => ({ ...detail(["Yeni Yazar"]), status: "ARCHIVED" }),
      });
      const el = await render();
      await act(async () => button(el, "Arşiv")!.click());
      await flush();
      await act(async () => button(el, "Geri yayınla")!.click());
      await flush();
      expect(dialogText()).toContain("yazar kayıtlı değil");
      await act(async () => dialogButton("Kapat").click());
      expect(dialog()).toBeNull();
      expect(calls.createAuthor).toBeUndefined();
      expect(calls.setBookAuthors).toBeUndefined();
    });
  });
});
