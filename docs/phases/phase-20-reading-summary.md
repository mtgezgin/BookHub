# Faz 20 — Okuma özeti ve kişisel ana sayfa

> Durum: ✅ **Canlıda (2026-12-10).** Backend PR [#177](https://github.com/mtgezgin/BookHub/pull/177), arayüz PR
> [#178](https://github.com/mtgezgin/BookHub/pull/178). Issue kapandı (2026-12-11): girişli akış ve
> klavye adımı canlıda Live check'in okur senaryosuyla doğrulandı (PR [#181](https://github.com/mtgezgin/BookHub/pull/181)).
> [ROADMAP](../ROADMAP.md) · Backlog: [FEATURE_REQUESTS](../FEATURE_REQUESTS.md) STATS-01, SOC-01'in kişisel ana
> sayfa yarısı · Issue: [#175](https://github.com/mtgezgin/BookHub/issues/175) · İlgili:
> [phase-17](phase-17-reading-reviews.md) (okuma takibi, `reading_log`, sürüm numarası),
> [phase-15](phase-15-personal-library.md) (Kitaplığım), [phase-16c](phase-16c-catalog-queries.md) (ölçüm yöntemi)

## 🎯 Amaç

Okur biriken okuma kaydını geri görür: ana sayfayı açınca kaldığı kitap karşısındadır ve ilerlemesini
oradan girer; Kitaplığım'daki "Özet" sekmesinde bir yılda kaç okuma bitirdiğini ay ay görür. Döngü
"okudum → özetimi gördüm" diye kapanır.

## 🔍 Başlangıç durumu (2026-12-09'da bakıldı)

- **Veri hazır, yeni tablo gerekmez.** Süren okuma `library_entries`'te (`status = 'READING'`; `unit`,
  `progress`, `total_pages`, `started_on`, `version`; migration `0016`). Kapanan okuma `reading_log`'da
  (`outcome` FINISHED ya da ABANDONED, `started_on`, `ended_on`; `ended_on` NULL = "zaten okudum", tarih
  bilinmiyor).
- **Tarihler `date`.** "Bugün"ü sunucu değil istemci söyler (phase-17, kavram 6). Bu yüzden yıl ve ay sınırı
  zaten okurun kendi gününe göredir; sunucuda saat dilimi hesabı yoktur.
- **Yazma uçları var.** İlerleme: `PATCH /api/me/books/{id}/shelf/reading` (`version` zorunlu, eskiyse 409
  `version_conflict`). Bitirme: `POST /api/me/books/{id}/shelf/finish`.
- **Liste ucu eksik bir alan taşıyor.** `GET /api/me/library?status=READING` süren okumalarda `unit`,
  `progress`, `total_pages` döner ama `version` dönmez; hızlı ilerleme için gerekir.
- **Okuma ucu yok.** `reading_log`'u yalnız kitap başına okuyan sorgular var
  (`backend/sql/queries/reading_log.sql`); yıl bazlı toplam yok.
- **Index.** `reading_log_user_book_idx (user_id, book_id, created_at DESC)`. Özet sorgusu `user_id` önekiyle
  bir okurun bütün satırlarını okur; okur başına satır sayısı küçüktür (yüzler).
- **Arayüz.** Ana sayfa (`frontend/src/pages/Home.tsx`) herkese aynı. Kitaplığım
  (`frontend/src/pages/Library.tsx`) tek görünüm, sekmesi yok.

## 🧠 Yeni kavramlar

1. **Türetilmiş veri (*derived data*) ve tek kaynak.** Özet hiçbir yerde saklanmaz; her istekte
   `reading_log`'dan hesaplanır. Bir bitiş tarihi düzeltilince toplam kendiliğinden değişir; ayrı bir
   sayaç tablosu olsaydı iki yerin birbirinden kayması bir hata sınıfı olurdu.
2. **Yoğun seri (*dense series*): olmayan ayın sıfırı.** `GROUP BY ay` yalnız kaydı olan ayları döner. Grafik
   12 ay ister; boş ayları sıfırla doldurmak sunucunun işidir (sözleşme: `by_month` her zaman 12 eleman).
3. **Sayma kuralı bir ürün kararıdır.** "Kaç kitap okudum" iki ayrı sayıdır: biten okuma sayısı (tekrar
   okumalar dahil) ve farklı kitap sayısı. İkisi ayrı adlarla döner, arayüz ikisini de etiketiyle gösterir.
4. **Erişilebilir grafik.** Çubuk grafik görsel bir özet; aynı sayılar ekran okuyucuya metin olarak
   verilir (her çubuğun erişilebilir adı "Mart: 3 okuma"). Renk tek başına bilgi taşımaz.

## 🎨 Kararlar (K1–K5; kullanıcı onayı 2026-12-09, önerildiği gibi)

| # | Karar | Seçim | Gerekçe |
|---|---|---|---|
| K1 | Kişisel ana sayfa nerede | Giriş yapmış okur için `/` sayfasının en üstünde "Şu an okuyorum" şeridi | Okur siteyi açtığı anda kaldığı kitabı görür. Ayrı `/home` sayfası iki ana sayfa demek olurdu. |
| K2 | Özet nerede | Kitaplığım içinde ikinci sekme, adres `/library/stats` | Özet kitaplığın verisinden çıkar; menü değişmez. |
| K3 | Özet ne gösterir | Seçilen yıl: biten okuma sayısı, farklı kitap sayısı, 12 aylık dağılım, o yıl bitenlerin listesi. Tarihi bilinmeyen biten okumalar ayrı satırda sayıyla | STATS-01'in ilk kapsamı. "Okunan sayfa" toplamı ve okuma süresi yok: eksik veriyle kesin sayı iddia edilmez. |
| K4 | Hızlı ilerleme | Şeritte kitap başına tek sayı alanı (kaydın birimiyle: sayfa ya da yüzde), "Kaydet" ve "Bitirdim" | Günlük kullanımın tamamı bu iki hareket; yeni yazma ucu gerekmez. Baskı, birim, tarih kitap sayfasında kalır. |
| K5 | Yıllık hedef (STATS-02) | Kapsam dışı | Yeni tablo ve yeni kararlar ister; özet canlıya çıkınca ayrı küçük iş. |

Spec yazılırken verilen ayrıntı kararları (itiraz edilirse değişir):

- **Yıl seçimi.** Sekme içinde bulunulan yılla açılır (yılı tarayıcı söyler). Seçilebilen yıllar: biten ve
  tarihi bilinen okuması olan yıllar ile içinde bulunulan yıl. Adreste durur: `/library/stats?year=2026`.
- **Şeritte kaç kitap.** En çok 5; kitaplığa en son eklenen önce (liste ucunun var olan `added`
  sıralaması; yeni sıralama eklenmez). Fazlası varsa "Hepsini gör" Kitaplığım'ın
  "Şu an okuyorum" süzgecine götürür.
- **Birimi olmayan okuma** (Faz 15'ten kalan, ilerleme hiç girilmemiş): şeritte sayı alanı yerine "İlerleme
  gir" bağlantısı kitap sayfasına götürür. Birim seçimi şeride taşınmaz (K4).
- **"Bitirdim" onay istemez.** Geri alınabilir bir işlemdir (kitap sayfasından kayıt silinir ya da tarih
  düzeltilir); bitirince çıkan bildirim kitap sayfasına bağlantı verir.
- **Arşivlenmiş kitap** (katalogdan kalkmış) özette sayılır ve listede adıyla görünür, bağlantısız
  (Kitaplığım'daki `in_catalog` davranışıyla aynı).

## 🚫 Kapsam dışı

- Yıllık hedef (STATS-02); okunan sayfa toplamı, okuma süresi, okuma hızı.
- Herkese açık profil, kitaplık görünürlüğü (SOC-01'in öbür yarısı, SOC-02). Özet ve şerit gizlidir.
- Türlere ya da yazarlara göre dağılım; yıllar arası karşılaştırma.
- Demo verisine okuma kaydı eklemek (ayrı karar).
- Yeni tablo, yeni index, migration.
- Özetin önbelleğe alınması (Redis): kişisel ve küçük bir sorgu; ölçüm aksini gösterirse ayrı karar.

## 📐 Sözleşme

### `GET /api/me/reading-stats?year=2026` (giriş gerekli)

`year` zorunlu, 1000–9999 arası tam sayı; eksik ya da geçersizse 400. Kimliksiz istek 401. Adreste kullanıcı
kimliği yoktur ("me" = token'daki kullanıcı).

```json
{
  "year": 2026,
  "finished_count": 7,
  "distinct_books": 6,
  "by_month": [0, 1, 0, 2, 0, 0, 1, 0, 0, 0, 2, 1],
  "undated_finished_count": 3,
  "years": [2026, 2025],
  "items": [
    {
      "log_id": 41,
      "ended_on": "2026-11-20",
      "started_on": "2026-11-02",
      "in_catalog": true,
      "book": { "id": 5, "title": "1984", "slug": "1984", "author": "George Orwell", "cover_url": "…" }
    }
  ]
}
```

- `finished_count`: `outcome = 'FINISHED'` ve `ended_on` o yılda olan satır sayısı (tekrar okumalar dahil).
- `distinct_books`: aynı satırlardaki farklı `book_id` sayısı.
- `by_month`: her zaman 12 eleman, Ocak → Aralık; toplamı `finished_count`'a eşittir.
- `undated_finished_count`: `outcome = 'FINISHED'` ve `ended_on IS NULL` olan satırlar; **bütün zamanlar**
  için tek sayı (yıla bağlanamaz).
- `years`: biten ve tarihi bilinen okuması olan yıllar, yeniden eskiye. İçinde bulunulan yılı arayüz ekler.
- `items`: o yıl bitenler, `ended_on DESC, id DESC`; en çok 200 (emniyet sınırı; aşılırsa sayılar yine
  doğrudur, liste kesilir ve `items_truncated: true` döner).
- Yarım bırakılan okumalar hiçbir alana girmez.

### `GET /api/me/library` — ek alan

`status = READING` olan öğelere `version` (tam sayı) eklenir; öbür durumlarda `null`. Ek alan, geriye uyumlu.

## 🗺️ Bölümler

İki PR; ikincisi birincisi canlıda doğrulandıktan sonra.

- **PR 1 — backend:** özet ucu, liste ucuna `version`, testler, ölçüm.
- **PR 2 — arayüz:** "Şu an okuyorum" şeridi, "Özet" sekmesi, E2E, canlı senaryo.

## 🪜 PR 1 — adımlar (backend)

### 1. Sorgular (`backend/sql/queries/reading_log.sql`, sqlc)

- `ReadingStatsByMonth(user_id, yıl başı, sonraki yıl başı)`: ay numarası ve sayı; aralık `ended_on >= $2 AND
  ended_on < $3` biçiminde yazılır (kolona fonksiyon uygulanmaz).
- `ReadingStatsTotals`: `finished_count`, `distinct_books`, `undated_finished_count` (tek sorguda, `FILTER` ile).
- `ReadingStatsYears`: tarihi bilinen biten okumaların yılları.
- `ListFinishedInYear`: o yıl bitenler, kitap görünümüyle birleşik; `LIMIT 201` (kesilmeyi anlamak için).
- Her sorgu `user_id` ile başlar (IDOR yok; phase-17 kuralı).
- sqlc yerelde kurulu değil; üretilen kod CI'daki Kurallar işinde denetlenir. Adımın başında sqlc kurulur
  (winget ya da `go install`), kurulamazsa durulur ve kullanıcıya sorulur.

### 2. Servis ve uç

- `internal/library`'de `Stats(ctx, userID, year)`; 12 elemanlı diziyi sunucu doldurur (kavram 2).
- `backend/cmd/api`: `handleReadingStats`, yönlendiricide kimlik gerektiren grupta
  `GET /api/me/reading-stats`. Hata zarfı ve doğrulama var olan yardımcılarla (`validator`).
- Liste ucuna `version` alanı.

### 3. Testler

- Birim: `year` doğrulaması (eksik, harf, sınır dışı), 401, yanıt biçimi (sahte servisle).
- Entegrasyon (gerçek Postgres, `testdb`): tekrar okuma iki okuma ve bir kitap sayılır; yarım bırakılan ve
  tarihsiz okuma yıla girmez; tarihsizler ayrı sayılır; yıl sınırı (31 Aralık ve 1 Ocak ayrı yıllara
  düşer); bitiş tarihi düzeltilince toplam değişir; başka okurun kaydı görünmez; arşivlenmiş kitap sayılır.
- Fixture'lar değiştiği için takım **sıfırdan kurulmuş** test veritabanında da koşulur (19C dersi).
- `make smoke`'a uç eklenir: kimliksiz 401, girişli 200 ve `by_month` 12 eleman.

### 4. Ölçüm

`bookhub_authors_lab` üzerinde tek bir okura 500 kapanmış okuma basılır; dört sorgunun `EXPLAIN (ANALYZE,
BUFFERS)` çıktısı spec'e yazılır. Beklenti: `reading_log_user_book_idx` üzerinden index taraması, toplam
birkaç milisaniyenin altında. Değilse durulur ve index kararı kullanıcıya getirilir (bu spec index eklemez).

### 5. Doğrulama ve yayın

Yerelde: `go test -race ./...` (yeni veritabanında), golangci-lint, `make e2e`, `make smoke`. PR `Refs #175`.
Yayından sonra: canlıda uç kimliksiz 401; Live check yeşil.

#### PR 1 — kayıt (2026-12-10)

- **Sorgular:** dördü de `reading_log.sql`'de; yıl aralığı `make_date(yıl, 1, 1)` ile kurulur (tarih
  parametresi yerine tam sayı yıl: sqlc'de boş olamayan `date` parametresi `pgtype.Date` üretirdi).
- **Yer:** özet `library.Repository.Stats`'ta (okuma tarafı; `Service` yalnız yazımların kapısı). Uç
  `cmd/api/reading_stats.go`, var olan `libraryStore` sözleşmesine bir yöntem eklendi.
- **Dört sorgu tek anlık görüntüden okunmaz:** arada bir okuma biterse sayılarla liste bir kayıt farklı
  olabilir, sonraki istekte düzelir. Kişisel, salt okunur bir özet için kabul edildi (kodda not).
- **Sözleşme testi korudu:** listeye `version` eklenince `TestLibraryItemContract` "izin listesinde
  olmayan alan" diye düştü; alan bilerek listeye eklendi. Yeni ucun cevabı, liste satırı ve içindeki
  kitap için de aynı kontrol yazıldı.
- **sqlc:** yerelde kurulu değil; CI'daki sürümün resmi imajıyla çalıştırıldı
  (`docker run … sqlc/sqlc:1.31.1 generate`).
- **Yerelde:** `go test -race ./...` sıfırdan kurulmuş test veritabanında yeşil, golangci-lint 0,
  `make smoke` 41/41 (özet için 8 adım), `make e2e` 24/24.
- **Ölçüm** (`bookhub_authors_lab`, 500 bin kitap; ölçülen okurda 500 kapanmış okuma, 200 başka okurda
  100'er; geri alınan transaction içinde, `EXPLAIN (ANALYZE, BUFFERS)`):

  | Sorgu | Süre | Tampon | Plan |
  |---|---|---|---|
  | Toplamlar | 0,22 ms | 12 | `reading_log_user_book_idx` üzerinden bitmap tarama, 500 satır |
  | Aylar | 0,13 ms | 12 | aynı |
  | Yıllar | 0,18 ms | 12 | aynı |
  | O yıl bitenler (160 satır) | 1,89 ms | 1292 | aynı + kitap başına `books_pkey` ve `editions_one_primary_idx` |

  Hepsi `user_id` önekiyle okurun kendi satırlarını okur; yeni index gerekmedi. Liste sorgusunun maliyeti
  satır başına kitap ve varsayılan baskı aramasıdır; 200 satır tavanı bunu sınırlar.

## 🪜 PR 2 — adımlar (arayüz)

### 6. "Şu an okuyorum" şeridi (`Home.tsx`)

- Yalnız giriş yapmış okurda çizilir; veri `GET /api/me/library?status=READING&limit=5` (var olan sorgu
  katmanı, Faz 16d). Ziyaretçide istek atılmaz.
- Kart: kapak, başlık, yazar, ilerleme (`42 / 310 sayfa` ya da `%35`), sayı alanı, "Kaydet", "Bitirdim".
- Kaydet: `PATCH …/shelf/reading` (`version` ile). 409'da uyarı gösterilir, liste yeniden okunur, yazılan
  değer alanda kalır. Sayfa biriminde toplamı aşan değer istemcide reddedilir (sunucu da reddeder).
- Başarıda ilgili önbellek anahtarları geçersiz kılınır: kitaplık listesi, kitabın rafı, özet.
- Boş durum: "Şu an okuduğun kitap yok" ve kataloğa ya da "okumak istiyorum" listesine bağlantı.
- Yükleme sırasında şerit yer tutucuyla çizilir; sayfanın geri kalanı beklemez. Şerit hata verirse yalnız
  şerit hata gösterir.

### 7. "Özet" sekmesi (`/library/stats`)

- Kitaplığım'a iki sekme: "Kitaplar" (`/library`, bugünkü görünüm) ve "Özet". Sekmeler gerçek bağlantıdır
  (yenilemede ve paylaşılan adreste aynı sekme açılır).
- İçerik: yıl seçici, iki sayı (biten okuma, farklı kitap), 12 çubuklu grafik (kütüphanesiz, CSS; kavram 4),
  o yıl bitenlerin listesi, "Tarihi bilinmeyen N okuma" satırı (kitap sayfasından tarih eklenebileceğini
  söyler).
- Boş durum: o yıl hiç biten okuma yoksa grafik yerine açıklama ve kataloğa bağlantı.
- Sayfa tembel yüklenir (Kitaplığım gibi); giriş paketinin boyutu ölçülür ve spec'e yazılır.

### 8. Testler

- vitest: şerit (ziyaretçide yok, boş durum, kaydet, 409, bitir), özet (sayılar, 12 çubuk, boş durum, yıl
  değişimi, kesilmiş liste).
- Playwright (`e2e/`): okur bir kitaba başlar → ana sayfada şeritte görür → ilerleme girer → bitirir →
  özet sekmesinde o ay 1 gösterir. Axe taraması iki görünümde temiz.
- `e2e-live/`: giriş yapmadan özet adresi girişe yönlendirir (canlıda hesap açmayan, salt okuma senaryosu).

### 9. Doğrulama ve yayın

Yerelde: typecheck, vitest, tam E2E takımı. PR `Refs #175`. Yayından sonra Live check; issue, kabul
kriterleri canlıda doğrulanınca elle kapatılır.

#### PR 2 — kayıt (2026-12-10)

- **Şerit ayrı parça:** `components/ReadingNow.tsx`, `Home` onu `lazy` ile yükler; ziyaretçi indirmez.
  Arama, tür süzgeci ya da sonraki sayfa varken çizilmez (okur o anda katalogda arıyor).
- **Özet ayrı parça:** `pages/LibraryStats.tsx`; sekmeler `components/LibraryTabs.tsx` (gerçek bağlantı,
  `aria-current`). Yıl seçenekleri `years` ∪ içinde bulunulan yıl ∪ adresteki yıl; dört haneli olmayan
  `?year=` sunucuya gitmez.
- **Özeti eskiten değişiklikler:** raf komutları (bitirme, "zaten okudum", çıkarma) ve geçmişte gün
  düzeltme/silme `["me", kullanıcı, "library", "stats", …]` kayıtlarını eskitir; ilerleme düzeltmesi
  eskitmez (süren okuma özete girmez).
- **409 şeritte:** kitap sayfasındaki formla aynı karar; liste yeniden okunur, yazılan değer kalır,
  düğme "Benimkini kaydet" olur. Kayıttan sonra liste yeniden okunurken düğmeler kapalıdır; yoksa art
  arda iki kayıtta ikincisi eski sürümle gider.
- **Bildirime bağlantı:** `toast(mesaj, tür, { label, to })`; "Bitirdim" bildirimi "Kitaba git" der.
  Bitirme `mutateAsync` ile: kart listeden düşünce `mutate` geri çağrıları çalışmaz, bildirim çıkmazdı
  (testte yakalandı).
- **Erişilebilirlik (yan bulgu):** şeritli ana sayfa ilk kez giriş yapmış hâlde axe ile tarandı ve üst
  çubuktaki hesap düğmesi `label-content-name-mismatch` verdi (görünen metin baş harfi de içeriyordu:
  "E E2E Okur"). Baş harf artık CSS içeriği (`before:content-[attr(data-initial)]`), DOM metni değil.
  Şeritteki alan ve düğmelerin adı görünen metinle başlar ve kitabı söyler ("Kaydet: Dune").
- **Giriş paketi (gzip):** ziyaretçinin ilk yüklediği JS 125,06 kB → 126,83 kB (+1,77 kB). Önce
  `index` 112,00 + `utils` 13,06; sonra `index` 85,13 + `queries` 29,71 + `utils` 11,99 (Rollup, şeridin
  de kullandığı sorgu katmanını ortak parçaya ayırdı). Şerit 2,42 kB, özet 2,09 kB; yalnız gerektiğinde iner.
- **Testler:** vitest 614 (şerit 13, özet 12, eskitme kuralları, bağlantılı bildirim, Home'da şerit 4);
  Playwright 25 (`library.spec.ts`'e üçüncü senaryo, giriş bütçesi değişmedi: 10); `e2e-live`'a salt
  okunur `reading-summary.spec.ts` (yerel yığına karşı koşuldu).
- **Yayın (2026-12-10):** PR [#178](https://github.com/mtgezgin/BookHub/pull/178), merge `475cd4d`. Sonar'ın
  yeni koddaki dört bulgusu merge'den önce giderildi (`<output>`, `<fieldset>`, `toast` varsayılanı). Deploy
  ve Live check yeşil (yeni salt okunur senaryo dahil); canlıda `/library/stats` 200, sürüm `475cd4d`.
  Canlıda girişli akış o gün otomatik sınanmıyordu. 2026-12-11'den beri sınanıyor: Live check'in geçici
  okuru şeritte klavyeyle ilerler ve bitirir, özette sayı bir artar (`frontend/e2e-live/reader.spec.ts`,
  PR #181; satırlar hesapla birlikte silinir). İlk canlı koşu yeşil (sürüm `d1e70ac`).

## ✅ Kabul kriterleri

Issue [#175](https://github.com/mtgezgin/BookHub/issues/175)'teki 12 kriter. Eşleme:

| Kriter | Nerede doğrulanır |
|---|---|
| 1, 2, 6 (şeridin görünürlüğü, boş durum) | vitest, Playwright |
| 3, 4, 5 (kaydet, sürüm çakışması, bitir) | vitest (409), Playwright (uçtan uca) |
| 7, 8, 9 (sayma kuralları) | Go entegrasyon testleri |
| 10 (gizlilik) | Go birim ve entegrasyon testleri, `make smoke`, canlıda 401 |
| 11 (boş durum) | vitest |
| 12 (erişilebilirlik) | Playwright + axe; klavye adımı canlıda `e2e-live/reader.spec.ts` (2026-12-11) |

## ⚠️ Riskler

- **Canlıda veri az.** Özet çoğu hesapta boş görünecek; boş durum metni bu yüzden kriter (11).
- **Migration yok**, geri alma revert'tir. Liste ucundaki ek alan eski arayüzle uyumludur; PR 1 tek başına
  yayınlanabilir.
- **Çift gönderim.** "Kaydet"e art arda basılırsa ikinci istek eski `version` ile 409 alır; düğme istek
  sürerken kapalıdır.
