import { act } from "react";
import { MemoryRouter } from "react-router-dom";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { render, withQuery } from "../test/render";
import type { Book, LibraryItem, Page, Shelf } from "../api/types";

vi.mock("../api/client", async (importOriginal) => ({
  ...(await importOriginal<typeof import("../api/client")>()),
  api: {},
}));

import { api, ApiError } from "../api/client";
import { today } from "../lib/day";
import { ReadingNow } from "./ReadingNow";
import { ToastProvider } from "./toast";

/*
 * "Şu an okuyorum" şeridi (Faz 20 adım 8): boş durum, hızlı ilerleme, 409 akışı, bitirme. Şeridin
 * ziyaretçiye çizilmediği Home.test'te (kararı Home verir).
 */

const calls: Record<string, unknown[][]> = {};
function stub(impls: Record<string, (...a: any[]) => unknown>) {
  for (const [k, f] of Object.entries(impls)) {
    (api as unknown as Record<string, unknown>)[k] = (...args: unknown[]) => {
      (calls[k] ??= []).push(args);
      return f(...args);
    };
  }
}
const bookOf = (id: number): Book => ({
  id, title: `Kitap ${id}`, slug: `kitap-${id}`, author: "Yazar", description: "", cover_url: "",
  publication_year: null, page_count: null, language: "tr", genres: [], average_rating: null, rating_count: 0,
  created_at: "", updated_at: "",
});
const reading = (id: number, extra: Partial<LibraryItem> = {}): LibraryItem => ({
  book: bookOf(id), status: "READING", added_at: "", my_rating: null, in_catalog: true,
  unit: "page", progress: 42, total_pages: 310, version: 3, ...extra,
});
const pageOf = (items: LibraryItem[], total = items.length): Page<LibraryItem> => ({ items, total, limit: 5, offset: 0 });
const shelfOf = (id: number): Shelf => ({ book_id: id, entry: null, log: [] });

let list: Page<LibraryItem>;
beforeEach(() => {
  for (const k of Object.keys(calls)) delete calls[k];
  list = pageOf([reading(1)]);
  stub({ library: async () => list });
});

const flush = async () => {
  for (let i = 0; i < 5; i++) await act(async () => {});
};
async function mount() {
  const el = render(withQuery(<MemoryRouter><ToastProvider><ReadingNow userId={7} /></ToastProvider></MemoryRouter>));
  await flush();
  return el;
}
const button = (el: ParentNode, text: string) =>
  Array.from(el.querySelectorAll<HTMLButtonElement>("button")).find((b) => b.textContent!.startsWith(text))!;
async function type(el: HTMLElement, value: string) {
  const input = el.querySelector<HTMLInputElement>("input[type=number]")!;
  act(() => {
    Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, "value")!.set!.call(input, value);
    input.dispatchEvent(new Event("input", { bubbles: true }));
  });
}
async function save(el: HTMLElement) {
  await act(async () => {
    el.querySelector("form")!.dispatchEvent(new Event("submit", { bubbles: true, cancelable: true }));
  });
  await flush();
}
// Ortak render ayrık bir <div>'e çizer: bildirim bölgesi belgede değil, o <div>'in içinde aranır.
const toasts = (el: HTMLElement) => el.querySelector("section[aria-label=Bildirimler]")?.textContent ?? "";

describe("ReadingNow", () => {
  it("süren okumayı ilerlemesiyle gösterir; yalnız READING ve en çok beş kitap ister", async () => {
    const el = await mount();
    expect(calls.library).toEqual([[{ status: "READING", limit: 5 }]]);
    expect(el.querySelector("h3 a")!.getAttribute("href")).toBe("/books/1");
    expect(el.textContent).toContain("42 / 310 sayfa");
    expect(el.querySelector("progress")!.getAttribute("aria-label")).toBe("Kitap 1: okuma ilerlemen");
    // Şeritte birden çok kart olabilir: alanın ve düğmelerin adı kitabı da söyler.
    expect(el.querySelector("label")!.textContent).toBe("Sayfa");
    expect(el.querySelector("input")!.getAttribute("aria-label")).toBe("Sayfa: Kitap 1");
    expect(button(el, "Kaydet").getAttribute("aria-label")).toBe("Kaydet: Kitap 1");
    expect(button(el, "Bitirdim").getAttribute("aria-label")).toBe("Bitirdim: Kitap 1");
  });

  it("okunan kitap yoksa boş durum ve okumak istediklerine bağlantı", async () => {
    list = pageOf([]);
    const el = await mount();
    expect(el.textContent).toContain("Şu an okuduğun kitap yok");
    expect(el.querySelector('a[href="/library?status=WANT_TO_READ"]')).not.toBeNull();
    expect(el.querySelector("ul")).toBeNull();
  });

  it("beşten fazlası varsa 'Hepsini gör' Kitaplığım'ın okunanlarına gider", async () => {
    list = pageOf([reading(1), reading(2)], 7);
    const el = await mount();
    const all = el.querySelector('a[href="/library?status=READING"]')!;
    expect(all.textContent).toBe("Hepsini gör (7)");
  });

  it("hepsi sığıyorsa 'Hepsini gör' yok", async () => {
    const el = await mount();
    expect(el.querySelector('a[href="/library?status=READING"]')).toBeNull();
  });

  it("liste yüklenemezse hata şeridin içinde kalır", async () => {
    stub({ library: async () => { throw new ApiError(500, "internal", "Sunucu hatası"); } });
    const el = await mount();
    expect(el.querySelector("[role=alert]")!.textContent).toContain("Sunucu hatası");
    expect(el.querySelector("h2")!.textContent).toBe("Şu an okuyorum");
  });

  it("kaydet: ilerleme kartın sürümüyle gider, liste yeniden okunur, alan boşalır", async () => {
    stub({ updateReading: async () => { list = pageOf([reading(1, { progress: 57, version: 4 })]); return shelfOf(1); } });
    const el = await mount();
    await type(el, "57");
    await save(el);
    expect(calls.updateReading).toEqual([[1, { version: 3, progress: 57 }]]);
    expect(el.textContent).toContain("57 / 310 sayfa");
    expect(el.querySelector<HTMLInputElement>("input[type=number]")!.value).toBe("");
    expect(toasts(el)).toContain("İlerlemen kaydedildi");
  });

  it("toplam sayfayı aşan, boş ya da tam sayı olmayan değer sunucuya gitmez", async () => {
    stub({ updateReading: async () => shelfOf(1) });
    const el = await mount();
    for (const bad of ["311", "", "-1", "4.5"]) {
      await type(el, bad);
      await save(el);
      expect(el.querySelector("[role=alert]")!.textContent).toBe("0 ile 310 arasında bir tam sayı gir.");
    }
    expect(calls.updateReading).toBeUndefined();
    expect(el.querySelector("input")!.getAttribute("aria-invalid")).toBe("true");
  });

  it("yüzde biriminde üst sınır 100", async () => {
    list = pageOf([reading(1, { unit: "percent", progress: 35, total_pages: null })]);
    stub({ updateReading: async () => shelfOf(1) });
    const el = await mount();
    expect(el.textContent).toContain("%35");
    await type(el, "101");
    await save(el);
    expect(el.querySelector("[role=alert]")!.textContent).toBe("0 ile 100 arasında bir tam sayı gir.");
    expect(calls.updateReading).toBeUndefined();
  });

  it("409: uyarı yeni ilerlemeyi söyler, yazılan değer kalır, ikinci basış yeni sürümle gider", async () => {
    let attempt = 0;
    stub({
      updateReading: async () => {
        attempt += 1;
        if (attempt === 1) {
          // Başka bir sekmede ilerleme 80'e çıkmış, sürüm 4 olmuş.
          list = pageOf([reading(1, { progress: 80, version: 4 })]);
          throw new ApiError(409, "version_conflict", "Kayıt başka bir yerde değişti");
        }
        list = pageOf([reading(1, { progress: 57, version: 5 })]);
        return shelfOf(1);
      },
    });
    const el = await mount();
    await type(el, "57");
    await save(el);

    const alert = el.querySelector("[role=alert]")!;
    expect(alert.textContent).toContain("başka bir yerde güncellenmiş");
    expect(alert.textContent).toContain("80 / 310 sayfa");
    expect(el.querySelector<HTMLInputElement>("input[type=number]")!.value).toBe("57");
    expect(button(el, "Benimkini kaydet")).toBeTruthy();

    await save(el);
    expect(calls.updateReading).toEqual([[1, { version: 3, progress: 57 }], [1, { version: 4, progress: 57 }]]);
    expect(el.querySelector("[role=alert]")).toBeNull();
    expect(el.textContent).toContain("57 / 310 sayfa");
  });

  it("bitirdim: onay sormadan bugünün günüyle bitirir, kart şeritten düşer", async () => {
    stub({ shelfCommand: async () => { list = pageOf([]); return shelfOf(1); } });
    const el = await mount();
    await act(async () => button(el, "Bitirdim").click());
    await flush();
    expect(calls.shelfCommand).toEqual([[1, { command: "finish", body: { ended_on: today() } }]]);
    expect(document.querySelector("[role=dialog]")).toBeNull();
    expect(el.textContent).toContain("Şu an okuduğun kitap yok");
    expect(toasts(el)).toContain("“Kitap 1” bitti");
    // Geri alma yolu: bildirim kitabın sayfasına götürür (bitiş günü ve kayıt orada düzeltilir).
    expect(el.querySelector('section[aria-label=Bildirimler] a')!.getAttribute("href")).toBe("/books/1");
  });

  it("okuma başka yerde kapanmışsa (404) bildirim çıkar ve liste yeniden okunur", async () => {
    stub({ updateReading: async () => { list = pageOf([]); throw new ApiError(404, "not_found", "Süren bir okuma yok"); } });
    const el = await mount();
    await type(el, "57");
    await save(el);
    expect(toasts(el)).toContain("Süren bir okuma yok");
    expect(el.textContent).toContain("Şu an okuduğun kitap yok");
  });

  it("birimi seçilmemiş okumada alan yok, kitap sayfasına 'İlerleme gir' bağlantısı var", async () => {
    list = pageOf([reading(1, { unit: null, progress: null, total_pages: null })]);
    const el = await mount();
    expect(el.querySelector("form")).toBeNull();
    const link = Array.from(el.querySelectorAll("a")).find((a) => a.textContent === "İlerleme gir")!;
    expect(link.getAttribute("href")).toBe("/books/1");
  });

  it("katalogdan kalkmış kitap: bağlantı ve işlem yok", async () => {
    list = pageOf([reading(1, { in_catalog: false })]);
    const el = await mount();
    expect(el.querySelector("h3 a")).toBeNull();
    expect(el.querySelector("form")).toBeNull();
    expect(el.textContent).toContain("Katalogdan kaldırıldı");
  });
});
