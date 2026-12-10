import { act } from "react";
import { MemoryRouter, Route, Routes, useLocation } from "react-router-dom";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { render, withQuery } from "../test/render";
import type { FinishedReading, ReadingStats, User } from "../api/types";

vi.mock("../api/client", async (importOriginal) => ({
  ...(await importOriginal<typeof import("../api/client")>()),
  api: {},
}));
const h = vi.hoisted(() => ({ user: null as unknown }));
vi.mock("../auth/AuthContext", () => ({ useAuth: () => ({ user: h.user, ready: true }) }));

import { api, ApiError } from "../api/client";
import { today } from "../lib/day";
import { LibraryStats } from "./LibraryStats";

/* Okuma özeti (Faz 20 adım 8): sayılar, 12 çubuk, boş durum, yıl değişimi, kesilmiş liste. */

const NOW = Number(today().slice(0, 4));
const USER: User = { id: 7, email: "ali@example.com", display_name: "Ali", role: "USER", created_at: "" };

const finished = (logId: number, extra: Partial<FinishedReading> = {}): FinishedReading => ({
  log_id: logId, ended_on: `${NOW}-03-14`, started_on: null, in_catalog: true,
  book: { id: logId + 100, title: `Kitap ${logId}`, slug: `kitap-${logId}`, author: "Yazar", cover_url: "" },
  ...extra,
});
const statsOf = (year: number, extra: Partial<ReadingStats> = {}): ReadingStats => ({
  year, finished_count: 0, distinct_books: 0, by_month: new Array<number>(12).fill(0), undated_finished_count: 0,
  years: [], items: [], items_truncated: false, ...extra,
});
const FULL = (year: number) => statsOf(year, {
  finished_count: 3, distinct_books: 2, by_month: [0, 0, 2, 0, 0, 0, 0, 0, 0, 0, 1, 0], years: [NOW, NOW - 2],
  items: [finished(1), finished(2, { in_catalog: false })],
});

const years: number[] = [];
let reply: (year: number) => ReadingStats | Promise<ReadingStats>;
beforeEach(() => {
  years.length = 0;
  h.user = USER;
  reply = FULL;
  (api as unknown as Record<string, unknown>).readingStats = async (year: number) => {
    years.push(year);
    return reply(year);
  };
});

const flush = async () => {
  for (let i = 0; i < 5; i++) await act(async () => {});
};
async function mount(path = "/library/stats") {
  const loc = { search: "" };
  function Probe() {
    loc.search = useLocation().search;
    return null;
  }
  const el = render(withQuery(
    <MemoryRouter initialEntries={[path]}>
      <Routes><Route path="/library/stats" element={<><LibraryStats /><Probe /></>} /></Routes>
    </MemoryRouter>,
  ));
  await flush();
  return { el, search: () => loc.search };
}
const yearChip = (el: HTMLElement, year: number) =>
  Array.from(el.querySelectorAll<HTMLButtonElement>('[role=group][aria-label="Yıl"] button')).find((b) => b.textContent === String(year))!;
const figures = (el: HTMLElement) =>
  Object.fromEntries(Array.from(el.querySelectorAll("dl > div")).map((d) => [d.querySelector("dt")!.textContent, d.querySelector("dd")!.textContent]));

describe("LibraryStats", () => {
  it("içinde bulunulan yılla açılır; iki sayıyı gösterir", async () => {
    const { el } = await mount();
    expect(years).toEqual([NOW]);
    expect(figures(el)).toEqual({ "Biten okuma": "3", "Farklı kitap": "2" });
    expect(yearChip(el, NOW).getAttribute("aria-pressed")).toBe("true");
  });

  it("sekmeler gerçek bağlantıdır ve 'Özet' seçilidir", async () => {
    const { el } = await mount();
    const tabs = Array.from(el.querySelectorAll('nav[aria-label="Kitaplığım görünümleri"] a'));
    expect(tabs.map((a) => [a.textContent, a.getAttribute("href"), a.getAttribute("aria-current")])).toEqual([
      ["Kitaplar", "/library", null],
      ["Özet", "/library/stats", "page"],
    ]);
  });

  it("12 ay çubuğu: her ay sayısıyla okunur, boş ayın çubuğu sıfır yüksekliktedir", async () => {
    const { el } = await mount();
    const bars = Array.from(el.querySelectorAll("ol > li"));
    expect(bars).toHaveLength(12);
    expect(bars.map((b) => b.querySelector(".sr-only")!.textContent)).toEqual([
      "Ocak: 0 okuma", "Şubat: 0 okuma", "Mart: 2 okuma", "Nisan: 0 okuma", "Mayıs: 0 okuma", "Haziran: 0 okuma",
      "Temmuz: 0 okuma", "Ağustos: 0 okuma", "Eylül: 0 okuma", "Ekim: 0 okuma", "Kasım: 1 okuma", "Aralık: 0 okuma",
    ]);
    const height = (i: number) => bars[i]!.querySelector<HTMLElement>("span[style]")!.style.height;
    // En yüksek ay tam boy, ötekiler ona oranla.
    expect([height(0), height(2), height(10)]).toEqual(["0%", "100%", "50%"]);
  });

  it("bitenler listesi: katalogdaki kitap bağlantılı, kalkmış kitap yalnız adıyla", async () => {
    const { el } = await mount();
    const rows = Array.from(el.querySelectorAll("section[aria-labelledby=finished-heading] li"));
    expect(rows).toHaveLength(2);
    expect(rows[0]!.querySelector("a")!.getAttribute("href")).toBe("/books/101");
    expect(rows[0]!.textContent).toContain(`14 Mart ${NOW}`);
    expect(rows[1]!.querySelector("a")).toBeNull();
    expect(rows[1]!.textContent).toContain("Kitap 2 (katalogdan kaldırıldı)");
  });

  it("biten okuma yoksa boş durum; sayılar ve grafik çizilmez", async () => {
    reply = (y) => statsOf(y);
    const { el } = await mount();
    expect(el.querySelector("h2")!.textContent).toBe(`${NOW}: biten okuma yok`);
    expect(el.querySelector("dl")).toBeNull();
    expect(el.querySelector("ol")).toBeNull();
    // Hiç okuması olmayan okurda da içinde bulunulan yıl seçenek olarak durur.
    expect(yearChip(el, NOW)).toBeTruthy();
  });

  it("tarihi bilinmeyen okumalar ayrı bir satırda söylenir (boş yılda da)", async () => {
    reply = (y) => statsOf(y, { undated_finished_count: 4 });
    const { el } = await mount();
    expect(el.textContent).toContain("Bitiş günü bilinmeyen 4 okuma");
  });

  it("yıl seçilince adres değişir ve o yıl istenir; içinde bulunulan yıla dönünce parametre kalkar", async () => {
    const { el, search } = await mount();
    await act(async () => yearChip(el, NOW - 2).click());
    await flush();
    expect(search()).toBe(`?year=${NOW - 2}`);
    expect(years).toEqual([NOW, NOW - 2]);
    expect(yearChip(el, NOW - 2).getAttribute("aria-pressed")).toBe("true");

    await act(async () => yearChip(el, NOW).click());
    await flush();
    expect(search()).toBe("");
  });

  it("yıl değişirken önceki yılın özeti soluk kalır, sayfa iskelete dönmez", async () => {
    const { el } = await mount();
    let release!: (s: ReadingStats) => void;
    reply = () => new Promise<ReadingStats>((r) => { release = r; });
    await act(async () => yearChip(el, NOW - 2).click());
    await flush();
    expect(el.querySelector("[aria-busy=true]")).not.toBeNull();
    expect(figures(el)["Biten okuma"]).toBe("3");
    await act(async () => release(statsOf(NOW - 2, { finished_count: 1, distinct_books: 1, by_month: [1, ...new Array<number>(11).fill(0)], items: [finished(9)] })));
    await flush();
    expect(el.querySelector("[aria-busy=true]")).toBeNull();
    expect(figures(el)["Biten okuma"]).toBe("1");
  });

  it("adresteki yıl açılışta kullanılır ve seçeneklerde görünür", async () => {
    const { el } = await mount("/library/stats?year=1999");
    expect(years).toEqual([1999]);
    expect(yearChip(el, 1999).getAttribute("aria-pressed")).toBe("true");
  });

  it("elle bozulmuş yıl sunucuya gitmez, içinde bulunulan yıl istenir", async () => {
    for (const bad of ["abc", "20266", "0999", "-2026", "2026.5", ""]) {
      years.length = 0;
      await mount(`/library/stats?year=${bad}`);
      expect(years, bad).toEqual([NOW]);
    }
  });

  it("liste kesildiyse söylenir", async () => {
    reply = (y) => ({ ...FULL(y), finished_count: 250, items_truncated: true });
    const { el } = await mount();
    expect(el.textContent).toContain("Liste ilk 2 okumayı gösteriyor; sayılar hepsini içerir.");
  });

  it("yüklenemezse hata gösterir", async () => {
    reply = () => { throw new ApiError(500, "internal", "Sunucu hatası"); };
    const { el } = await mount();
    expect(el.querySelector("[role=alert]")!.textContent).toContain("Sunucu hatası");
    expect(el.querySelector("dl")).toBeNull();
  });
});
