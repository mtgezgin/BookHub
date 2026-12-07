import { act } from "react";
import { createRoot } from "react-dom/client";
import { MemoryRouter, Route, Routes, useNavigate } from "react-router-dom";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type { Author, Book, Page } from "../api/types";
import { withQuery } from "../test/render";

(globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }).IS_REACT_ACT_ENVIRONMENT = true;

vi.mock("../api/client", async (importOriginal) => ({
  ...(await importOriginal<typeof import("../api/client")>()),
  api: {},
}));
vi.mock("../auth/AuthContext", () => ({ useAuth: () => ({ user: null, ready: true }) }));

import { api, ApiError } from "../api/client";
import { AuthorPage } from "./Author";

const calls: Record<string, unknown[][]> = {};
function stub(impls: Record<string, (...a: any[]) => unknown>) {
  for (const [k, f] of Object.entries(impls)) {
    (api as unknown as Record<string, unknown>)[k] = (...args: unknown[]) => {
      (calls[k] ??= []).push(args);
      return f(...args);
    };
  }
}

const authorOf = (slug: string, over: Partial<Author> = {}): Author => ({
  id: 5, name: "Oğuz Atay", slug, bio: "Türk romancı.\nİkinci satır.", book_count: 30, ...over,
});
const bookOf = (id: number): Book => ({
  id, title: `Kitap ${id}`, slug: `kitap-${id}`, author: "Oğuz Atay", description: "", cover_url: "",
  publication_year: null, page_count: null, language: "tr", genres: [], average_rating: null, rating_count: 0,
  created_at: "", updated_at: "",
});
const pageOf = (offset: number, limit: number, total: number): Page<Book> => ({
  items: Array.from({ length: Math.max(0, Math.min(limit, total - offset)) }, (_, i) => bookOf(offset + i + 1)),
  total, limit, offset,
});

const cleanup: (() => void)[] = [];
afterEach(() => cleanup.splice(0).forEach((f) => f()));
beforeEach(() => {
  for (const k of Object.keys(calls)) delete calls[k];
  stub({
    author: async (slug: string) => authorOf(slug),
    authorBooks: async (_slug: string, p: { limit: number; offset: number }) => pageOf(p.offset, p.limit, 30),
  });
});

const flush = async () => {
  for (let i = 0; i < 4; i++) await act(async () => {});
};

async function render(path = "/authors/oguz-atay") {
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
            <Route path="/authors/:slug" element={<><AuthorPage /><Nav /></>} />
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
const button = (el: ParentNode, text: string) => Array.from(el.querySelectorAll("button")).find((b) => b.textContent === text);
const titles = (el: HTMLElement) => Array.from(el.querySelectorAll('ul[aria-label="Oğuz Atay: kitapları"] h3')).map((h) => h.textContent);

describe("Yazar sayfası", () => {
  it("adı, kitap sayısını, biyografiyi ve kitaplarını gösterir; sekme başlığı yazarın adı", async () => {
    const { el } = await render();
    expect(el.querySelector("h1")!.textContent).toBe("Oğuz Atay");
    expect(el.textContent).toContain("30 kitap");
    expect(el.textContent).toContain("Türk romancı.\nİkinci satır.");
    expect(titles(el)).toHaveLength(24);
    expect(calls.author).toEqual([["oguz-atay"]]);
    expect(calls.authorBooks[0]).toEqual(["oguz-atay", { limit: 24, offset: 0 }]);
    expect(document.title).toContain("Oğuz Atay");
  });

  it("biyografi metin olarak basılır: içindeki HTML çalışmaz, görünür", async () => {
    stub({ author: async (slug: string) => authorOf(slug, { bio: '<img src=x onerror="alert(1)"> <b>kalın</b>' }) });
    const { el } = await render();
    expect(el.querySelector("header img")).toBeNull();
    expect(el.querySelector("header b")).toBeNull();
    expect(el.querySelector("header")!.textContent).toContain("<b>kalın</b>");
  });

  it("biyografisi boş yazarda boş paragraf çizilmez", async () => {
    stub({ author: async (slug: string) => authorOf(slug, { bio: "" }) });
    const { el } = await render();
    expect(el.querySelectorAll("header p")).toHaveLength(1); // yalnız "30 kitap"
  });

  it("edebiyatı olan yazarda edebiyat sayfasına bağlantı; edebiyatsız yazarda (null ya da alan yok) bağlantı yok", async () => {
    stub({ author: async (slug: string) => authorOf(slug, { literature: { name: "Türk edebiyatı", slug: "turk-edebiyati" } }) });
    const { el } = await render();
    const link = el.querySelector<HTMLAnchorElement>("header a")!;
    expect([link.textContent, link.getAttribute("href")]).toEqual(["Türk edebiyatı", "/literatures/turk-edebiyati"]);
    expect(el.querySelector("header p")!.textContent).toBe("30 kitap · Türk edebiyatı");

    for (const literature of [null, undefined]) {
      stub({ author: async (slug: string) => authorOf(slug, { literature }) });
      const { el: plain } = await render();
      expect(plain.querySelector("header a")).toBeNull();
      expect(plain.querySelector("header p")!.textContent).toBe("30 kitap");
    }
  });

  it("sonraki sayfa kaldığı yerden devam eder", async () => {
    const { el } = await render();
    await act(async () => button(el, "Sonraki →")!.click());
    await flush();
    expect(calls.authorBooks.at(-1)).toEqual(["oguz-atay", { limit: 24, offset: 24 }]);
    expect(titles(el)).toEqual(["Kitap 25", "Kitap 26", "Kitap 27", "Kitap 28", "Kitap 29", "Kitap 30"]);
  });

  it("olmayan yazar (404): bulunamadı ekranı; kitaplar hiç istenmez", async () => {
    stub({ author: () => Promise.reject(new ApiError(404, "not_found", "yazar bulunamadı")) });
    const { el } = await render("/authors/yok");
    expect(el.querySelector("h1")!.textContent).toBe("Yazar bulunamadı");
    expect(calls.authorBooks).toBeUndefined();
  });

  it("başka hata: mesajı gösterir, bulunamadı demez", async () => {
    stub({ author: () => Promise.reject(new ApiError(500, "internal", "beklenmeyen bir hata oluştu")) });
    const { el } = await render();
    expect(el.querySelector("[role=alert]")!.textContent).toBe("beklenmeyen bir hata oluştu");
    expect(el.textContent).not.toContain("Yazar bulunamadı");
  });

  it("başka bir yazara geçince sayfa birinci sayfadan başlar", async () => {
    const { el, nav } = await render();
    await act(async () => button(el, "Sonraki →")!.click());
    await flush();
    await act(async () => nav.go!("/authors/yasar-kemal"));
    await flush();
    expect(calls.authorBooks.at(-1)).toEqual(["yasar-kemal", { limit: 24, offset: 0 }]);
  });
});
