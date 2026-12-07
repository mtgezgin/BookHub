import { act } from "react";
import { createRoot } from "react-dom/client";
import { MemoryRouter, Route, Routes, useNavigate } from "react-router-dom";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type { Book, Literature, LiteratureAuthor, Page } from "../api/types";
import { withQuery } from "../test/render";

(globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }).IS_REACT_ACT_ENVIRONMENT = true;

vi.mock("../api/client", async (importOriginal) => ({
  ...(await importOriginal<typeof import("../api/client")>()),
  api: {},
}));
vi.mock("../auth/AuthContext", () => ({ useAuth: () => ({ user: null, ready: true }) }));

import { api, ApiError } from "../api/client";
import { LiteraturePage } from "./Literature";
import { Literatures } from "./Literatures";

const calls: Record<string, unknown[][]> = {};
function stub(impls: Record<string, (...a: any[]) => unknown>) {
  for (const [k, f] of Object.entries(impls)) {
    (api as unknown as Record<string, unknown>)[k] = (...args: unknown[]) => {
      (calls[k] ??= []).push(args);
      return f(...args);
    };
  }
}

const literatureOf = (slug: string, over: Partial<Literature> = {}): Literature => ({
  id: 1, name: "Rus edebiyatı", slug, description: "Rusça yazan yazarların eserleri.", author_count: 60, book_count: 30, ...over,
});
const authorOf = (id: number): LiteratureAuthor => ({ id, name: `Yazar ${id}`, slug: `yazar-${id}`, book_count: id });
const bookOf = (id: number): Book => ({
  id, title: `Kitap ${id}`, slug: `kitap-${id}`, author: "Yazar", description: "", cover_url: "",
  publication_year: null, page_count: null, language: "ru", genres: [], average_rating: null, rating_count: 0,
  created_at: "", updated_at: "",
});
function pageOf<T>(make: (id: number) => T, offset: number, limit: number, total: number): Page<T> {
  return { items: Array.from({ length: Math.max(0, Math.min(limit, total - offset)) }, (_, i) => make(offset + i + 1)), total, limit, offset };
}
type PageArgs = { limit: number; offset: number };

const cleanup: (() => void)[] = [];
afterEach(() => cleanup.splice(0).forEach((f) => f()));
beforeEach(() => {
  for (const k of Object.keys(calls)) delete calls[k];
  stub({
    literatures: async () => [
      literatureOf("alman-edebiyati", { id: 6, name: "Alman edebiyatı", description: "", author_count: 2, book_count: 2 }),
      literatureOf("rus-edebiyati", { author_count: 2, book_count: 3 }),
    ],
    literature: async (slug: string) => literatureOf(slug),
    literatureAuthors: async (_slug: string, p: PageArgs) => pageOf(authorOf, p.offset, p.limit, 60),
    literatureBooks: async (_slug: string, p: PageArgs) => pageOf(bookOf, p.offset, p.limit, 30),
  });
});

const flush = async () => {
  for (let i = 0; i < 4; i++) await act(async () => {});
};

async function render(path: string) {
  const nav: { go?: (to: string) => void } = {};
  function Nav() {
    nav.go = useNavigate();
    return null;
  }
  const el = document.createElement("div");
  document.body.appendChild(el);
  const root = createRoot(el);
  act(() =>
    root.render(
      withQuery(
        <MemoryRouter initialEntries={[path]}>
          <Routes>
            <Route path="/literatures" element={<Literatures />} />
            <Route path="/literatures/:slug" element={<><LiteraturePage /><Nav /></>} />
          </Routes>
        </MemoryRouter>,
      ),
    ),
  );
  cleanup.push(() => {
    act(() => root.unmount());
    el.remove();
  });
  await flush();
  return { el, nav };
}

const section = (el: HTMLElement, heading: string) => el.querySelector<HTMLElement>(`section[aria-labelledby="${heading}"]`)!;
const authorsOf = (el: HTMLElement) => section(el, "literature-authors-heading");
const booksOf = (el: HTMLElement) => section(el, "literature-books-heading");
const button = (el: ParentNode, text: string) => Array.from(el.querySelectorAll("button")).find((b) => b.textContent === text)!;
const texts = (el: ParentNode, selector: string) => Array.from(el.querySelectorAll(selector)).map((n) => n.textContent);

describe("Edebiyatlar listesi", () => {
  it("her edebiyat adı, açıklaması ve sayılarıyla sayfasına bağlantı; sunucunun sırasıyla", async () => {
    const { el } = await render("/literatures");
    expect(el.querySelector("h1")!.textContent).toBe("Edebiyatlar");
    const links = Array.from(el.querySelectorAll<HTMLAnchorElement>('ul[aria-label="Edebiyatlar"] a'));
    expect(links.map((a) => a.getAttribute("href"))).toEqual(["/literatures/alman-edebiyati", "/literatures/rus-edebiyati"]);
    expect(texts(el, 'ul[aria-label="Edebiyatlar"] h2')).toEqual(["Alman edebiyatı", "Rus edebiyatı"]);
    expect(links[1].textContent).toContain("Rusça yazan yazarların eserleri.");
    expect(links[1].textContent).toContain("2 yazar · 3 kitap");
    expect(document.title).toContain("Edebiyatlar");
  });

  it("açıklaması boş edebiyatta boş paragraf çizilmez", async () => {
    const { el } = await render("/literatures");
    expect(el.querySelectorAll('a[href="/literatures/alman-edebiyati"] p')).toHaveLength(1); // yalnız sayılar
  });

  it("boş liste: boş durum ekranı, liste öğesi yok", async () => {
    stub({ literatures: async () => [] });
    const { el } = await render("/literatures");
    expect(el.textContent).toContain("Henüz edebiyat yok");
    expect(el.querySelector('ul[aria-label="Edebiyatlar"]')).toBeNull();
  });

  it("hata: mesajı gösterir; \"yükleniyor\" ve boş durum çizilmez", async () => {
    stub({ literatures: () => Promise.reject(new ApiError(500, "internal", "beklenmeyen bir hata oluştu")) });
    const { el } = await render("/literatures");
    expect(el.querySelector("[role=alert]")!.textContent).toBe("beklenmeyen bir hata oluştu");
    expect(el.querySelector("[role=status]")).toBeNull();
    expect(el.textContent).not.toContain("Henüz edebiyat yok");
  });
});

describe("Edebiyat sayfası", () => {
  it("adı, sayıları, açıklamayı, yazarları ve kitapları gösterir; sekme başlığı edebiyatın adı", async () => {
    const { el } = await render("/literatures/rus-edebiyati");
    expect(el.querySelector("h1")!.textContent).toBe("Rus edebiyatı");
    expect(el.querySelector("header")!.textContent).toContain("60 yazar · 30 kitap");
    expect(el.querySelector("header")!.textContent).toContain("Rusça yazan yazarların eserleri.");
    expect(el.querySelector('header a[href="/literatures"]')).not.toBeNull();
    expect(calls.literature).toEqual([["rus-edebiyati"]]);
    expect(calls.literatureAuthors[0]).toEqual(["rus-edebiyati", { limit: 48, offset: 0 }]);
    expect(calls.literatureBooks[0]).toEqual(["rus-edebiyati", { limit: 24, offset: 0 }]);
    expect(texts(booksOf(el), "h3")).toHaveLength(24);
    expect(document.title).toContain("Rus edebiyatı");
  });

  it("yazarlar kendi sayfalarına bağlantı, kitap sayılarıyla; sunucunun sırasıyla", async () => {
    stub({ literatureAuthors: async (_s: string, p: PageArgs) => pageOf(authorOf, p.offset, p.limit, 2) });
    const { el } = await render("/literatures/rus-edebiyati");
    const items = Array.from(authorsOf(el).querySelectorAll('ul[aria-label="Rus edebiyatı: yazarları"] li'));
    expect(items.map((li) => [li.querySelector("a")!.getAttribute("href"), li.textContent])).toEqual([
      ["/authors/yazar-1", "Yazar 11 kitap"], ["/authors/yazar-2", "Yazar 22 kitap"],
    ]);
    expect(authorsOf(el).querySelector("nav")).toBeNull(); // tek sayfa: sayfalayıcı yok
  });

  it("açıklama metin olarak basılır: içindeki HTML çalışmaz, görünür", async () => {
    stub({ literature: async (slug: string) => literatureOf(slug, { description: '<img src=x onerror="alert(1)"> <b>kalın</b>' }) });
    const { el } = await render("/literatures/rus-edebiyati");
    expect(el.querySelector("header img")).toBeNull();
    expect(el.querySelector("header b")).toBeNull();
    expect(el.querySelector("header")!.textContent).toContain("<b>kalın</b>");
  });

  it("iki sayfalayıcı birbirinden bağımsız ve adları farklı", async () => {
    const { el } = await render("/literatures/rus-edebiyati");
    expect(el.querySelectorAll("nav")).toHaveLength(2);
    expect(authorsOf(el).querySelector("nav")!.getAttribute("aria-label")).toBe("Yazar sayfaları");
    expect(booksOf(el).querySelector("nav")!.getAttribute("aria-label")).toBe("Kitap sayfaları");

    await act(async () => button(booksOf(el), "Sonraki →").click());
    await flush();
    expect(calls.literatureBooks.at(-1)).toEqual(["rus-edebiyati", { limit: 24, offset: 24 }]);
    expect(texts(booksOf(el), "h3")).toEqual(["Kitap 25", "Kitap 26", "Kitap 27", "Kitap 28", "Kitap 29", "Kitap 30"]);
    expect(calls.literatureAuthors.every((c) => (c[1] as PageArgs).offset === 0)).toBe(true);

    await act(async () => button(authorsOf(el), "Sonraki →").click());
    await flush();
    expect(calls.literatureAuthors.at(-1)).toEqual(["rus-edebiyati", { limit: 48, offset: 48 }]);
    expect(texts(authorsOf(el), "li a")).toHaveLength(12);
    expect(calls.literatureBooks.at(-1)).toEqual(["rus-edebiyati", { limit: 24, offset: 24 }]);
  });

  it("olmayan edebiyat (404): bulunamadı ekranı; listeler hiç istenmez", async () => {
    stub({ literature: () => Promise.reject(new ApiError(404, "not_found", "edebiyat bulunamadı")) });
    const { el } = await render("/literatures/yok");
    expect(el.querySelector("h1")!.textContent).toBe("Edebiyat bulunamadı");
    expect(calls.literatureAuthors).toBeUndefined();
    expect(calls.literatureBooks).toBeUndefined();
  });

  it("başka hata: mesajı gösterir, bulunamadı demez", async () => {
    stub({ literature: () => Promise.reject(new ApiError(500, "internal", "beklenmeyen bir hata oluştu")) });
    const { el } = await render("/literatures/rus-edebiyati");
    expect(el.querySelector("[role=alert]")!.textContent).toBe("beklenmeyen bir hata oluştu");
    expect(el.textContent).not.toContain("Edebiyat bulunamadı");
  });

  it("listelerden biri başarısız olursa öteki yine çizilir", async () => {
    stub({ literatureAuthors: () => Promise.reject(new ApiError(500, "internal", "yazarlar okunamadı")) });
    const { el } = await render("/literatures/rus-edebiyati");
    expect(authorsOf(el).querySelector("[role=alert]")!.textContent).toBe("yazarlar okunamadı");
    expect(booksOf(el).querySelector("[role=alert]")).toBeNull();
    expect(texts(booksOf(el), "h3")).toHaveLength(24);
  });

  it("başka bir edebiyata geçince iki liste de birinci sayfadan başlar", async () => {
    const { el, nav } = await render("/literatures/rus-edebiyati");
    await act(async () => button(booksOf(el), "Sonraki →").click());
    await act(async () => button(authorsOf(el), "Sonraki →").click());
    await flush();
    await act(async () => nav.go!("/literatures/turk-edebiyati"));
    await flush();
    expect(calls.literatureAuthors.at(-1)).toEqual(["turk-edebiyati", { limit: 48, offset: 0 }]);
    expect(calls.literatureBooks.at(-1)).toEqual(["turk-edebiyati", { limit: 24, offset: 0 }]);
  });
});
