import { act } from "react";
import { MemoryRouter } from "react-router-dom";
import { afterEach, describe, expect, it, vi } from "vitest";
import { render } from "../test/render";
import { About } from "./About";

const flush = async () => {
  for (let i = 0; i < 3; i++) await act(async () => {});
};

function stubVersion(body: string, ok = true) {
  const fetchMock = vi.fn(async () => ({ ok, text: async () => body }) as Response);
  vi.stubGlobal("fetch", fetchMock);
  return fetchMock;
}
afterEach(() => vi.unstubAllGlobals());

async function mount() {
  const el = render(<MemoryRouter><About /></MemoryRouter>);
  await flush();
  return el;
}
const versionLine = (el: HTMLElement) =>
  Array.from(el.querySelectorAll("p")).find((p) => p.textContent?.startsWith("Yayındaki sürüm"));

describe("About", () => {
  it("canlıda olanı anlatır; geri bildirim ve kaynak kod bağlantıları GitHub'a gider", async () => {
    stubVersion("");
    const el = await mount();
    expect(el.querySelector("h1")!.textContent).toBe("BookHub hakkında");
    const hrefs = Array.from(el.querySelectorAll("a")).map((a) => a.getAttribute("href"));
    expect(hrefs).toContain("https://github.com/mtgezgin/BookHub/issues/new/choose");
    expect(hrefs).toContain("https://github.com/mtgezgin/BookHub");
    expect(el.textContent).toContain("demo");
  });

  it("/version.txt'teki commit kısaltılarak gösterilir ve commit sayfasına bağlanır", async () => {
    const sha = "7e402db0c1d2e3f405162738495a6b7c8d9e0f12";
    const fetchMock = stubVersion(`${sha}\n`);
    const el = await mount();
    expect(fetchMock).toHaveBeenCalledWith("/version.txt", expect.objectContaining({ cache: "no-store" }));
    const link = versionLine(el)!.querySelector("a")!;
    expect(link.textContent).toBe("7e402db");
    expect(link.getAttribute("href")).toBe(`https://github.com/mtgezgin/BookHub/commit/${sha}`);
  });

  it.each([
    ["dosya yok (yerel geliştirme, 404)", "<!doctype html>", false],
    ["derlemede argüman verilmemiş", "bilinmiyor", true],
    ["beklenmeyen içerik", "<script>alert(1)</script>", true],
  ])("sürüm okunamazsa (%s) satır hiç görünmez", async (_name, body, ok) => {
    stubVersion(body, ok);
    const el = await mount();
    expect(versionLine(el)).toBeUndefined();
  });

  it("ağ hatasında sayfa yine açılır, hata kutusu çıkmaz", async () => {
    vi.stubGlobal("fetch", vi.fn(async () => { throw new TypeError("ağ yok"); }));
    const el = await mount();
    expect(el.querySelector("h1")!.textContent).toBe("BookHub hakkında");
    expect(el.querySelector("[role=alert]")).toBeNull();
    expect(versionLine(el)).toBeUndefined();
  });
});
