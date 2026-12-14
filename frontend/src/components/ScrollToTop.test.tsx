import { act } from "react";
import { MemoryRouter, Route, Routes, useNavigate, type NavigateFunction } from "react-router-dom";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { render } from "../test/render";
import { ScrollToTop } from "./ScrollToTop";

// jsdom scrollTo'yu uygulamıyor; çağrıldığını görmek için yerine casus.
const scrollTo = vi.fn();
const original = window.scrollTo;
beforeEach(() => {
  window.scrollTo = scrollTo as unknown as typeof window.scrollTo;
  scrollTo.mockReset();
});
afterEach(() => {
  window.scrollTo = original;
});

function setup(path = "/") {
  const nav: { go?: NavigateFunction } = {};
  function Grab() {
    nav.go = useNavigate();
    return null;
  }
  const el = render(
    <MemoryRouter initialEntries={[path]}>
      <ScrollToTop />
      <Grab />
      <Routes>
        <Route path="/" element={<p>ana</p>} />
        <Route path="/books/:id" element={<p>kitap</p>} />
      </Routes>
    </MemoryRouter>,
  );
  return { el, go: (to: string | number) => act(() => void (typeof to === "number" ? nav.go!(to) : nav.go!(to))) };
}

describe("ScrollToTop", () => {
  it("ilk açılışta görünüme dokunmaz (yenilemede tarayıcının kendi davranışı geçerli)", () => {
    setup();
    expect(scrollTo).not.toHaveBeenCalled();
  });

  it("bağlantıyla başka sayfaya geçince görünüm en üste alınır", () => {
    const { go } = setup();
    go("/books/1");
    expect(scrollTo).toHaveBeenCalledWith(0, 0);
    scrollTo.mockClear();
    go("/books/2");
    expect(scrollTo).toHaveBeenCalledTimes(1);
  });

  it("geri tuşunda (POP) konuma dokunmaz: tarayıcı eski konumu kendisi geri getirir", () => {
    const { go } = setup();
    go("/books/1");
    scrollTo.mockClear();
    go(-1);
    expect(scrollTo).not.toHaveBeenCalled();
  });

  it("aynı sayfada yalnız arama ya da süzgeç değişince (adresin ? kısmı) okur olduğu yerde kalır", () => {
    const { go } = setup();
    go("/?q=dune");
    go("/?q=dune&genre=bilim-kurgu");
    expect(scrollTo).not.toHaveBeenCalled();
  });

  it("geri tuşundan sonraki ilk süzgeç değişikliği de görünümü başa atmaz", () => {
    const { go } = setup();
    go("/books/1");
    go(-1);
    scrollTo.mockClear();
    go("/?genre=roman");
    expect(scrollTo).not.toHaveBeenCalled();
  });

  // Chromium 156'da window.scrollTo() bir Promise döndürüyor. Etki onu döndürseydi React
  // ayrılırken Promise'i temizlik fonksiyonu sanıp çağırır, uygulama boş ekranla çökerdi.
  it("scrollTo Promise döndüren tarayıcıda sayfalar arası geçiş çökmez", () => {
    scrollTo.mockReturnValue(Promise.resolve());
    const { el, go } = setup();
    go("/books/1");
    go("/books/2");
    go("/");
    expect(el.textContent).toBe("ana");
  });
});
