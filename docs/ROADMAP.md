# BookHub — Yol haritası (ROADMAP)

> Son güncelleme: **2026-12-13**. Bu dosya tek bir soruyu cevaplar: **hangi sırayla ve neden?**
> "Ne yapılabilir?" → [FEATURE_REQUESTS.md](FEATURE_REQUESTS.md) (ürün) ve
> [REVIEW_FEEDBACK.md](REVIEW_FEEDBACK.md) (teknik bulgular). "Neredeyiz?" → [STATUS.md](STATUS.md).

## Hedef

**Üretim kalitesinde demo** (kullanıcı kararı, 2026-10-17; repo public olduktan sonra 2026-11-09'da
yinelendi — kayıt ekranında ve README'de demo uyarısı var, [#64](https://github.com/mtgezgin/BookHub/issues/64)).
Site bugün gerçek kullanıcılara açık değil; amaç ürün döngüsünü uçtan uca, canlıda ve üretim
standartlarında göstermek:

**Keşfet → kitaplığına ekle → okumaya başla → bitir → değerlendir.**

**Sıradaki hedef: kapalı beta** (kullanıcı kararı, 2026-12-13; gerekçe ve ölçütler
[PRODUCT_REVIEW §8](PRODUCT_REVIEW.md#8-açılış-seçenekleri-ve-kapı-ölçütleri-öneri)). 10–30 davetli okur; site
duyurulmaz. Davet, "beta kapısı" karşılanınca gönderilir: Faz 18'in beta için gereken kısmı, F04'ün
çekirdeği, günlük yedek, ön yüz hata izleme ve katalogun ilk dalgası. Açık kayıt ayrı bir karardır.

## Neredeyiz

- **Platform hazır:** Faz 1–16d bitti — API, veritabanı, auth, moderasyon, puan, önbellek, Docker,
  React, CI/CD, NGINX, Kubernetes, oturum sertleştirme, arayüz, kişisel kitaplık, eser ve baskı, Türkçe
  arama, büyük katalog için sorgular, arayüz veri katmanı ([STATUS](STATUS.md)).
- **Faz 17'den önce (kullanıcı kararı, 2026-11-17/18):** ikinci incelemenin düzeltmeleri. Partiler
  A, B, index'ler, arayüz sağlamlığı ve yayın güveni canlıda (#90–#95); arayüz veri katmanı Faz 16d
  olarak canlıda ([#105](https://github.com/mtgezgin/BookHub/issues/105), 2026-11-22); şifreli yedek
  canlıda ([#100](https://github.com/mtgezgin/BookHub/issues/100), 2026-11-23).
- **Ürün döngüsünün ilk adımı canlıda (2026-10-25):** Faz 15 ile "kitaplığına ekle" tamam — LIB-01 ve
  LIB-02, SOC-02'nin varsayılan gizlilik yarısı. 17 Ekim'deki durum: 34 maddenin 7'si kısmen vardı, 27'si
  yoktu ([FEATURE_REQUESTS § Durum özeti](FEATURE_REQUESTS.md#durum-özeti-17-ekim-2026)).
- **Kubernetes öğrenimi ertelendi (kullanıcı kararı, 2026-11-09):** sıra önce özelliklerde (Faz 16).
  Manifest'ler ve kind kurulumu yerinde; dönüldüğünde ilk adım `make k8s-up` (Windows düzeltmesi
  [#67](https://github.com/mtgezgin/BookHub/issues/67)).

## Ürün hattı

| Sıra | Faz | Kapsam (backlog kimlikleri) | Neden bu sırada | Durum |
| --- | --- | --- | --- | --- |
| ✅ | 15 — Kişisel kitaplık | Paket A: LIB-01, LIB-02, CAT-01'in kitaplık bölümü, SOC-02'nin "varsayılan gizli" kuralı; UX-01/02 kabul koşulu | En büyük ürün boşluğu: kullanıcının geri döneceği alan. Baskılara bağımlı değil (kitaplık kaydı kullanıcı–eser ilişkisi). | [canlıda](phases/phase-15-personal-library.md) (2026-10-25; [#42](https://github.com/mtgezgin/BookHub/issues/42), PR [#43](https://github.com/mtgezgin/BookHub/pull/43)) |
| ✅ | 16 — Eser ve baskı | CAT-02 ([#36](https://github.com/mtgezgin/BookHub/issues/36)) | Okuma kaydının sayfa toplamı baskıdan gelecek (READ-01'in bağımlılığı). | [canlıda](phases/phase-16-works-editions.md) (2026-11-15; PR [#73](https://github.com/mtgezgin/BookHub/pull/73), [#74](https://github.com/mtgezgin/BookHub/pull/74)) |
| ✅ | 16b — Arama | [DISC-01](FEATURE_REQUESTS.md)'in arama yarısı: Türkçe duyarlı, index'li arama; yazarken arama kuralları | Canlıda arama Türkçe başlıkları bulamıyordu ("ince memed" sıfır sonuç) ve yazarken arama istek sayısını artırıyordu. | [canlıda](phases/phase-16b-search.md) (2026-11-18; [#82](https://github.com/mtgezgin/BookHub/issues/82), PR [#89](https://github.com/mtgezgin/BookHub/pull/89)) |
| ✅ | 16c — Katalog sorguları | REVIEW_FEEDBACK F24–F26: tür süzgeci, sayım, derin sayfa | "Yüksek trafik ve çok kayıt varmış gibi" (kullanıcı kararı, 2026-11-18); 500 bin kitapta ölçüldü. | [canlıda](phases/phase-16c-catalog-queries.md) (2026-11-19; [#98](https://github.com/mtgezgin/BookHub/issues/98), PR [#102](https://github.com/mtgezgin/BookHub/pull/102)) |
| ✅ | 16d — Arayüz veri katmanı | REVIEW_FEEDBACK F33: sunucu verisi TanStack Query ile | Faz 17 yeni yazma işlemleri getiriyor; yazmadan sonra hangi verinin tazeleneceği her sayfada elleydi. Kullanıcı her adımı okuyarak ilerledi. | [canlıda](phases/phase-16d-server-state.md) (2026-11-22; [#105](https://github.com/mtgezgin/BookHub/issues/105), PR [#112](https://github.com/mtgezgin/BookHub/pull/112)) |
| ✅ | 17 — Okuma takibi ve inceleme | Paket B: READ-01, READ-02, REV-01, REV-02 | Döngüyü kapatır. İnceleme geniş kullanıma açılmadan MOD-04 gerekir; demo hedefinde Faz 18'e kalır. | [#80](https://github.com/mtgezgin/BookHub/issues/80), [spec](phases/phase-17-reading-reviews.md) onaylandı, koda göre gözden geçirildi (2026-11-23); 17A canlıda (PR #121 ve #123, 2026-11-25); 17B canlıda (PR #126, 2026-11-26; canlı doğrulama 2026-11-27); #80 kapandı |
| ✅ | 17C — Zengin metinli inceleme ve seçici spoiler | REV-04 | Faz 17'nin devamı. Canlıda tek inceleme var: saklama biçimini değiştirmek veri azken ucuz. | [#128](https://github.com/mtgezgin/BookHub/issues/128), [canlıda](phases/phase-17c-rich-reviews.md) (2026-11-28; PR [#130](https://github.com/mtgezgin/BookHub/pull/130) backend, [#131](https://github.com/mtgezgin/BookHub/pull/131) arayüz); daraltma canlıda (2026-11-30, [#142](https://github.com/mtgezgin/BookHub/pull/142)) |
| ✅ | 19 — Yazarlar ve edebiyatlar | CAT-05, DISC-06; DISC-05 bunun içinde | Edebiyat sayfaları yazarın ayrı bir kayıt olmasını gerektirir; "yazarın diğer kitapları" da aynı temele dayanır, tek fazda birleşir. | [#144](https://github.com/mtgezgin/BookHub/issues/144), [spec](phases/phase-19-authors-literatures.md) (K1–K4 onayı 2026-12-01); **19A canlıda** (2026-12-02, PR [#149](https://github.com/mtgezgin/BookHub/pull/149)); **19B canlıda** (backend 2026-12-03, PR [#151](https://github.com/mtgezgin/BookHub/pull/151); arayüz 2026-12-07, PR [#168](https://github.com/mtgezgin/BookHub/pull/168)); **19C canlıda** (2026-12-08, PR [#170](https://github.com/mtgezgin/BookHub/pull/170)). [#144](https://github.com/mtgezgin/BookHub/issues/144) kapandı |
| ✅ Bitti (2026-12-09, PR #173) | Vitrin | Backlog maddesi değil: README (özellik listesi, ekran görüntüsü), `index.html` meta açıklaması, GitHub açıklaması ve konu etiketleri | Siteyi ve repoyu gören kişi ürünün bugünkü hâlini görmüyor: metinler okuma takibi, inceleme, yazar ve edebiyat sayfalarından önceki hâli anlatıyor. Yarım günlük, yalnız belge ve metin. Yapıldı: README (açılış, üç ekran görüntüsü, yeni özellik maddeleri), meta açıklaması canlıda, GitHub açıklaması ve 16 konu etiketi. | — |
| ✅ Canlıda (2026-12-10) | Faz 20 — Okuma özeti ve kişisel ana sayfa | STATS-01; SOC-01'in kişisel ana sayfa yarısı ("Şu an okuyorum", hızlı ilerleme) | Faz 17'nin `reading_log`'u tam bu iş için kuruldu; biriken veri kullanıcıya geri gösterilmezse kayıt tutmak angarya olur. Demo döngüsü "okudum → özetimi gördüm" diye kapanır. Yeni tablo gerekmez. 17D'nin önüne alındı (2026-12-08): canlıda tek inceleme varken döngüyü kapatmak yorum düzenleyicisini zenginleştirmekten değerli. | [#175](https://github.com/mtgezgin/BookHub/issues/175), [spec](phases/phase-20-reading-summary.md) (K1–K5 2026-12-09'da, spec 2026-12-10'da onaylandı); **canlıda** (2026-12-10; backend PR [#177](https://github.com/mtgezgin/BookHub/pull/177), arayüz PR [#178](https://github.com/mtgezgin/BookHub/pull/178)); #175 kapandı (2026-12-11; girişli akış Live check ile doğrulandı) |
| ✅ Canlıda (2026-12-14) | Küçük arayüz paketi | MOD-05, VIS-04, UX-04'ün alt bilgi yarısı; REVIEW_FEEDBACK F13 (320 px), F40 (sayfa geçişinde kaydırma); UX-02 (mobilde Kitaplığım) | Okurun takıldığı küçük yerler ([PRODUCT_REVIEW §6](PRODUCT_REVIEW.md#6-hissedilen-kullanılabilirlik-sorunları), K1–K6). Yalnız arayüz, tek PR; özel alan adı beklenirken yapılır, beta kararından bağımsız. | [#185](https://github.com/mtgezgin/BookHub/issues/185); **canlıda** (2026-12-14, PR [#189](https://github.com/mtgezgin/BookHub/pull/189)); yayındaki sürüm alt bilgide değil Hakkında sayfasında (kriter 3 düzeltildi). Okurun dar ekranı Live check'e eklendi |
| Sonra (1) | Beta kapısı: Faz 18'in beta için gereken kısmı | E-posta gönderimi ve ACC-02'nin kalan yarısı (parola sıfırlama), LEGAL-01, UX-04'ün kalanı (iletişim adresi), DATA-02 (betada iletişim adresinden elle silme), MOD-01'in ilk yarısı ("Önerilerim"), MEAS-01; kayıt ekranındaki demo uyarısının beta metniyle değişmesi. Teknik hat: F04'ün çekirdeği (gerçek istemci adresi), günlük yedek ve süresi ölçülmüş geri yükleme (F23), ön yüz hata izleme | Kapalı beta kararı (2026-12-13); kapının on bir maddesi [PRODUCT_REVIEW §8](PRODUCT_REVIEW.md#8-açılış-seçenekleri-ve-kapı-ölçütleri-öneri)'de. Okurun kaybolduğu yerler: parolasını unutan kitaplığını kaybeder; silme ve iletişim yolu yok; giriş sınırları site geneli. E-posta gönderimi özel alan adı ister. | özel alan adı bekleniyor (kullanıcıda) |
| Sonra (2) | Katalog büyütme: ilk dalga | CAT-06 (CAT-03 aynı kaynak araştırmasına dayanır) | Katalog 2026-10-04'ten beri 53 kitap; okurun kitabı yoksa döngü ilk adımda biter. Davetlilerin son okuduğu kitaplar ilk dalgaya girer. Demo incelemeleri yazılmaz: incelemeleri beta okurları yazar (2026-12-13). CAT-06'nın backlog'daki bağımlılığı MOD-02 (tam inceleme ekranı) açık kayıt satırında; ilk dalganın onayı için ondan ne gerektiği spec'te belirlenir. | — |
| Beta | Davet | — | Beta kapısı ve ilk dalga bitince. Beta, [FEATURE_REQUESTS §17](FEATURE_REQUESTS.md#17-başarı-ölçümü)'deki ölçülerin ilk değerlerini çıkarır; sayısal hedef uydurulmaz. | — |
| Beta geri bildirimine göre | 17D — Zengin metinli yorumlar; düzenleyicide başlık, kod ve bağlantı | REV-05; REV-06 (okurun kendi yorumunu silmesi) aynı faza alınabilir | Faz 17C'nin devamı: aynı şema, doğrulayıcı ve çizim. `main`'den açılan ayrı bir dalda. Kapsamına beta geri bildirimiyle yeniden bakılır (2026-12-13). | [#146](https://github.com/mtgezgin/BookHub/issues/146), [spec](phases/phase-17d-rich-comments.md) onaylandı (2026-12-01) |
| Beta geri bildirimine göre | Notlar ve alıntılar | READ-04 | Kişiye özel, moderasyon gerektirmez; kitaplığa bağlılığı artırır. Beta okurlarının isteğine göre. | — |
| Beta geri bildirimine göre | — | CAT-04 (seriler), DATA-03 (içe aktarma), UX-03 (kurulabilir site) | Gerçek kullanıcı kazanmaya dönük (içe aktarma bir numaralı yol); beta okurlarının isteğine göre. | — |
| Açık kayda yakın | Bağlantı önizlemesi ve arama motoru görünürlüğü | SOC-04, VIS-01 | İkisi aynı mekanizmaya dayanır (etiketleri sunucuda üretmek); birlikte tasarlanır. Kapalı betada paylaşım ve arama motoru öncelik değil; açık kayıttan önce yapılır (2026-12-13). Kanonik adres ve sitemap özel alan adıyla bir kez yazılır. NGINX'e dokunur, tam yol. | — |
| Açık kayıt kararıyla | 18'in kalanı ve açık kayıt kapısı | ACC-01, ACC-03, MOD-01'in kalanı, MOD-02, MOD-04, MOD-06; kullanıcının baskı önermesi ([#79](https://github.com/mtgezgin/BookHub/issues/79)). Teknik hat: F04'ün kalanı (yorum ve öneri için kişi başı sınır), kapasite (API planı ya da ölçülmüş yük testi), F20 | Herkese açık kayıtta moderasyon, kapasite ve sürekli işletme tam yükümlülük olur ([PRODUCT_REVIEW §8](PRODUCT_REVIEW.md#8-açılış-seçenekleri-ve-kapı-ölçütleri-öneri)). | — |
| Daha sonra | — | Paket D'nin kalanı (DISC-01–03, READ-03, REV-03) · Paket E (sosyal) · VIS-02 (slug'lı kitap adresi), VIS-03 (kayıt olmadan deneme), NOTIF-02 (e-posta) | Veri ve kullanım oluştukça. Üç maddenin sırası henüz belirlenmedi (2026-12-08); VIS-02 yapılacaksa SOC-04 + VIS-01'den önce olmalı (kanonik adres bir kez yazılsın). | — |

Faz 16, Paket A'nın "CAT-02 kimlik kararı" maddesini zaten karşılıyor: tasarım yapıldı, uygulaması
okuma takibinden hemen önceye kondu.

## Teknik hat

Ürün hedefini değiştirmez; küçük ve ayrı PR'lar.

| İş | Ne zaman | Not |
| --- | --- | --- |
| **Sağlamlaştırma partisi** ([#152](https://github.com/mtgezgin/BookHub/issues/152)) | **Bitti** (2026-12-09): asistanın maddeleri ve kullanıcının panel işleri tamam | Biten: #106, yayın doğrulaması (F22), geri alma provası (F39), #125, belge temizliği. Erişilebilirlik kontrolünü sıklaştırmaktan vazgeçildi (2026-12-06). Telemetri canlıda (#96) ve `api` loglarına bakıldı (2026-12-07). Northflank sağlık kontrolleri 2026-12-09'da panelden tanımlandı (iki serviste readiness ve liveness, dördü de geçiyor). Maddelerin durumu issue'daki listede. Ürün hattına dönüldü (19B arayüzü canlıda, 2026-12-07) |
| Node 26 LTS ([#71](https://github.com/mtgezgin/BookHub/issues/71); Dependabot #13, #46) | 2026-11-11 (LTS: 2026-10-28) | Derleme imajı, CI ve `@types/node` birlikte; derleme aşaması son imaja girmez |
| Canlı imajlara haftalık güvenlik taraması (Trivy; [#48](https://github.com/mtgezgin/BookHub/issues/48)) | 2026-11 | `scan.yml`: pazartesi 06:00 UTC ve elle, `release` üzerinde; iki imaj her zaman taranır (ci.yml'de de). #47'nin açıkları canlıda 6 gün fark edilmemişti; canlı izlemenin ilk parçası |
| Canlı izleme ve alarm (sağlık kontrolü, uptime, hata izleme) | Uptime 2026-11 ([#63](https://github.com/mtgezgin/BookHub/issues/63), kapandı 2026-12-02); Northflank sağlık kontrolleri tanımlı (2026-12-09, [#152](https://github.com/mtgezgin/BookHub/issues/152)); Grafana'da iki alarm kuralı (2026-12-09, 5xx ve veri kesildi, e-postayla); hata izleme beta kapısında (2026-12-13) | `uptime.yml`: günde bir üç uç (NGINX, API, Postgres); GitHub zamanlanmış koşuyu saatlerce geç başlatıyor (en uzun boşluk 31 saat); sıklaştırmaktan vazgeçildi (kullanıcı kararı, 2026-12-06). Yayından sonra Deploy'un Verify live işi ve kendiliğinden koşan Live check var (F22). [PROCESS §7](PROCESS.md) · [DEPLOYMENT §5](DEPLOYMENT.md) |
| Salt okunur MCP sunucusu ([#52](https://github.com/mtgezgin/BookHub/issues/52)) | 2026-11-11 (PR #53) | `backend/cmd/mcp`: kataloğu bir modele altı okuma aracıyla açar; API istemcisi, imaja girmez. Yazma araçları ayrı karar |
| Gözlemlenebilirlik: OpenTelemetry, Prometheus, Grafana ([#87](https://github.com/mtgezgin/BookHub/issues/87), [#96](https://github.com/mtgezgin/BookHub/issues/96)) | 1. adım canlıda kodda (2026-11-18, PR #94; telemetri adres verilmedikçe kapalı). **Canlıda açık** (#96; kullanıcı 2026-12-02'de kurdu, 2026-12-07'de panellerden doğrulandı; [#152](https://github.com/mtgezgin/BookHub/issues/152)'nin 2. maddesi). Alarm kuralları ve logların gönderimi ayrı karar | `make obs-up`: Grafana :3002, Prometheus :9090. İzler ve metrikler OTLP ile; adres boşsa kapalı. Canlıda collector çalıştırılamaz (iki servis sınırı): API doğrudan Grafana Cloud'a gönderir. Sıra: yerel → metrik/log → canlı → pano ve alarm |
| Girişli canlı doğrulama: okur ve yönetici senaryoları (F41; [#180](https://github.com/mtgezgin/BookHub/issues/180)) | **Bitti** (2026-12-11, kullanıcı kararı; PR #181 okur, #182 yönetici); canlıda yedi senaryo yeşil | Live check'in geçici iki hesabıyla; canlıda kalıcı kayıt bırakmaz. Kataloğa yazan yönetici işlemleri canlıda sınanmaz (yerel E2E; gerekirse kullanıcı elle). Fazların "canlıda elle bak" adımının yerini alır |
| Özel alan adı | Beta kapısından önce (e-posta gönderimi buna bağlı); kullanıcı kararı (alan adı seçimi ve satın alma) | Canlı adres bugün `code.run` alt alanı. ACC-05 (Google ile giriş) bunsuz kurulamıyor; e-posta gönderimi (ACC-01, ACC-02, NOTIF-02) gönderen alan adı ister; SOC-04 ve VIS-01'in kanonik adresleri buna göre yazılır. Çerez ve CSRF ayarları alan adıyla birlikte gözden geçirilir (tam yol) |
| `PROD_DATABASE_URL`'i bir GitHub Environment'a taşımak | Zamanı açık | Repo public olunca Environments ücretsiz: sır yalnız `main`'den koşan Deploy'a açılabilir ([DEPLOYMENT §2](DEPLOYMENT.md)) |
| NGINX erişim logunda sorgu dizesi ve referrer | Faz 16b ile (canlıda 2026-11-18) | `log_format bookhub` ([default.conf](../frontend/nginx/default.conf)); kural `scripts/checks.sh`'ta |
| REVIEW_FEEDBACK bulguları | İlgili fazın içinde | F10, F11 → Faz 15–17 (UX-01) · F13 → her fazın UX-02 kabulü · F12, F15 → Faz 18 (MOD-02) · F04'ün çekirdeği (gerçek istemci adresi) → beta kapısı, kalanı → açık kayıt kapısı · F03, F06–F09, F16, F17 → ihtiyaç oldukça ayrı iş. İkinci inceleme (2026-11-17): F20–F40; önerilen sıra [REVIEW_FEEDBACK](REVIEW_FEEDBACK.md#ikinci-incelemenin-önerdiği-sıra)'te |
| Canlı veritabanının şifreli yedeği ([#100](https://github.com/mtgezgin/BookHub/issues/100), F23) | Canlıda 2026-11-23 (PR #101) | Haftalık ve her migration'dan önce `age` ile şifreli döküm; CI her PR'da döküm → geri yükleme turunu sınar. İlk döküm ve yerelde geri yükleme provası 2026-11-23; migration öncesi döküm `0016` ile sınandı (2026-11-25); zamanlanmış ilk koşu 2026-11-30'da yeşil. #100 kapandı (2026-12-02). Günlük yedek ve süresi ölçülmüş geri yükleme (F23) beta kapısında (2026-12-13) |
| Fonksiyonlarda sabit `search_path` (Supabase Security Advisor, 7 WARN) | Zamanı açık | `search_fold`, `search_tsquery` ve beş tetikleyici fonksiyonu. Risk düşük (tek uygulama kullanıcısı, Data API kapalı). Tek satır değil: `search_fold` index ifadelerinde; SQL fonksiyonuna `SET search_path` eklemek inlining'i kapatır, Faz 16b'nin arama planları önce ve sonra ölçülmeli |
| CI: zorunlu kontroller, bağımlılık incelemesi, süre sınırları, action SHA kuralı ([#108](https://github.com/mtgezgin/BookHub/issues/108)) | 2026-11-19 (PR #99, #109) | `main`'de 8 zorunlu kontrol (Trivy ve SonarCloud dahil); Dependabot güvenlik uyarıları açık. Kalan öğrenme adımları: CodeQL, SonarCloud'da test kapsamı, "bir kez derle, aynısını yayınla" (F39) |
| Web imajındaki süreli Trivy istisnası ([#106](https://github.com/mtgezgin/BookHub/issues/106)) | Kaldırıldı (2026-12); [#152](https://github.com/mtgezgin/BookHub/issues/152)'nin 1. maddesi | İstisna uzatılmadı: web imajı resmi `nginx` imajına taşındı (düzeltilmiş 1.30.8 orada; `nginx-unprivileged` 1.30.6'da kalmıştı), root'suz çalışma [Dockerfile](../frontend/Dockerfile)'da kuruluyor. `.trivyignore`'da girdi yok |
| Dependabot, Sonar ve güvenlik bulguları | Geldikçe | Ürün fazını durdurmaz; güvenlik engelleyicisi hariç |

## Kurallar

Bu kurallar rastgeleliği önlemek için var:

1. **Yeni fikir önce backlog'a.** Ürün fikri FEATURE_REQUESTS'e ("Önerildi"), teknik bulgu
   REVIEW_FEEDBACK'e yazılır; doğrudan issue açılmaz.
2. **Issue yalnız "Şimdi" fazı için açılır** ve backlog kimliğini taşır (ör. "LIB-01: …"). Teknik hattaki
   işler de issue'yla başlar ve bu tabloda yeri vardır.
3. **Aynı anda tek ürün fazı.** Teknik işler araya girebilir ama küçük kalır.
4. **Faz bitince:** bu dosyada "Şimdi" ilerler; FEATURE_REQUESTS'te maddelerin durumu işaretlenir;
   STATUS güncellenir.
5. **Sıra değişikliği bilinçli bir karardır:** tarihiyle aşağıdaki "Kararlar"a yazılır.

## Kararlar

- **2026-10-17:**
  - Hedef "üretim kalitesinde demo" olarak belirlendi.
  - Sıra Paket A → baskılar → Paket B oldu (kullanıcı kararı).
  - #36'nın tasarımı yapıldı; uygulaması Faz 16'ya kaydı. Faz numaraları buna göre: 15 kişisel
    kitaplık, 16 eser ve baskı, 17 okuma takibi ve inceleme.
- **2026-11-17:**
  - Arama (DISC-01'in arama yarısı) Faz 17'den önce, **Faz 16b** olarak yapıldı (kullanıcı kararı). Neden: canlıda arama Türkçe başlıkları bulamıyor ve yazarken arama isteniyor.
    Faz numaraları değişmedi; Faz 17 "Şimdi" olarak kalıyor.
  - Migration `0014` aramaya verildi; Faz 17'nin migration'ları `0015`–`0017` oldu (goose sırasız
    migration'ı reddeder; [spec](phases/phase-17-reading-reviews.md) güncellendi).
  - İkinci kapsamlı inceleme yapıldı: bulgular [REVIEW_FEEDBACK](REVIEW_FEEDBACK.md) F20–F40.
  - Gözlemlenebilirlik (OpenTelemetry, Prometheus, Grafana) teknik hatta eklendi (kullanıcı kararı; öğrenme
    hedefi). Ücretsiz sınırlar resmi sayfalardan doğrulandı; ilk adım yalnız yerel ([#87](https://github.com/mtgezgin/BookHub/issues/87)).
  - İnceleme düzeltmeleri Faz 17'den önce, partiler hâlinde yapılıyor (kullanıcı kararı): A (#83), B (#84),
    index'ler (#85). Migration `0015` index düzeltmelerine verildi; Faz 17'nin migration'ları `0016`–`0018` oldu.
- **2026-11-18 (kullanıcı):**
  - Yedek: otomatik şifreli döküm, haftalık ve her migration öncesi ([#100](https://github.com/mtgezgin/BookHub/issues/100)).
  - Veritabanı ve Redis Frankfurt'ta kalır; bölge taşıması (ve ücretli plana geçiş) gerçek kullanıcılar
    gelince (F20).
  - Faz 16c'nin okuma yolu da yapılır: "yüksek trafik ve çok kayıt varmış gibi" ilerlenir
    ([#98](https://github.com/mtgezgin/BookHub/issues/98)). Saklanan puan skoru ertelendi (F26).
  - "En sevilenler" önbelleği puan yazımında silinmez, 60 sn'de bir yenilenir; moderasyon silmeye devam eder.
  - SonarCloud zorunlu kontrol olur; birleşen dallar otomatik silinir.
- **2026-11-19 (kullanıcı):**
  - Arayüz veri katmanı (F33) Faz 17'den önce, **TanStack Query** ile (Faz 16d). Kod asistandan; kullanıcı
    her adımı commit'ten önce editörde okur.
  - Kapak (F37) için A: önerilerde kapak adresi kabul edilmez (#104). İzin listesi ve CSP daraltması açık.
  - Trivy de zorunlu kontrol olur. Aynı gün nginx açıkları için süreli istisna kabul edildi (#106, #107).
  - CI iyileştirmeleri (bağımlılık incelemesi, süre sınırları, eski koşu iptali, SHA kuralı) yapıldı (#108).
- **2026-11-23 (kullanıcı):**
  - Faz 17 spec'i koda göre gözden geçirildi. 409 cevabı standart hata zarfında kalır (istemci rafı
    yeniden okur); Kitaplığım kartlarında 17A-1'de yalnız ilerleme, kart menüsü sonra. Kullanıcı
    "projeye en uygun olan" dedi; öneriler asistandan ([spec](phases/phase-17-reading-reviews.md) § Kararlar).
  - Altı yeni backlog maddesi (READ-04, CAT-04, DISC-05, SOC-04, DATA-03, UX-03) ve Faz 17'den sonraki
    sıra: okuma özeti ve kişisel ana sayfa → DISC-05 → SOC-04 → READ-04; Paket C ile CAT-04, DATA-03,
    UX-03 gerçek kullanıcı kararıyla. Öneri asistandan, kullanıcı "hepsini istiyorum" dedi.
  - Faz numarası iş "Şimdi" olunca verilir; Faz 18 adı Paket C'de kalır (dokümanlardaki "MOD-04 Faz
    18'de" gibi atıflar değişmesin). Araya girenler numarasını başlarken alır.
- **2026-11-27 (kullanıcı):**
  - Faz 17 canlıda ve doğrulandı; #80 kapandı.
  - İki yeni iş öne alındı: zengin metinli inceleme ve seçici spoiler (REV-04), ardından yazarlar ve
    edebiyatlar (CAT-05, DISC-06; DISC-05 içinde). Okuma özeti, bağlantı önizlemesi ve notlar arkaya
    kaydı. Gerekçe (kullanıcı): proje demodan çıkabilir, her şey en basit hâliyle yapılmasın.
  - Editör sıfırdan yazılmaz; hazır bir çekirdek üstüne kısıtlı şema kurulur (öneri asistandan,
    kullanıcı onayladı).
  - Ayrı bir yönetim projesi şimdilik açılmaz: ayrı alt alan adı oturum çerezini ve CSRF korumasını
    kırar. Yönetim işleri aynı uygulamada, Faz 18'in MOD-02/MOD-04 kapsamında toplanır (öneri
    asistandan).
- **2026-12-02 (kullanıcı):**
  - **Sağlamlaştırma partisi** ([#152](https://github.com/mtgezgin/BookHub/issues/152)): öncelik birikmiş
    operasyon açıklarında. Ürün hattı PR #151 (Faz 19B backend) birleşip canlıda doğrulanınca durur; 19B'nin
    arayüzü, 19C ve 17D parti bitince sürer. Kural 3'ün ("teknik işler küçük kalır") bilinçli istisnası:
    parti sınırlıdır, kapsamı ve bitişi issue'da yazılı.
  - Dayanak: aynı günkü genel değerlendirme (öneri asistandan; olgular repodan, GitHub'dan ve Docker Hub'dan
    doğrulandı). Sıra: #106 → canlı görünürlük (Northflank sağlık kontrolleri, #96 ve `api` logları
    kullanıcıda; F22 ve erişilebilirlik kontrolünün sıklığı kodda) → yayını geri alma provası (F39) → belge
    temizliği → #125 (süre sınırlı).
  - #106: süreli istisna uzatılmaz; web imajı resmi `nginx` imajına taşınır, root'suz çalışma kendi
    Dockerfile'ımızda kurulur. Neden: düzeltilmiş 1.30.8 resmi imajda var (2026-11-25), kullandığımız
    `nginx-unprivileged` 2026-10-19'dan beri 1.30.6'da.
  - Titizlik riske göre ayarlanır ([PROCESS §3](PROCESS.md#titizlik-riske-göre)): şema ya da veri taşıyan
    işte bugünkü tam yol; yalnız arayüz ya da yalnız belge değişen işte ölçüm ve bozma turu yok, tek onay.
  - #100 (yedek) ve #63 (erişilebilirlik kontrolü) kabul kriterleri dolduğu için kapatıldı.
  - Gerçek kullanıcıya bağlı bulgular (F04, F12, F15) partiye alınmadı; Faz 18'de kalır.
- **2026-12-08 (kullanıcı):**
  - Faz 19B canlıda (arayüz 2026-12-07, PR [#168](https://github.com/mtgezgin/BookHub/pull/168)); sağlamlaştırma
    partisinde asistanın maddeleri bitti, ürün hattı sürüyor.
  - Ürün incelemesi (2026-12-07; öneri asistandan, bulgular repoda ve canlıda doğrulandı) sonucunda yedi
    backlog maddesi eklendi: VIS-01, VIS-02, VIS-03, CAT-06, MEAS-01, LEGAL-01, NOTIF-02
    ([FEATURE_REQUESTS](FEATURE_REQUESTS.md)).
  - **Yeni sıra:** 19C daraltma → vitrin (README, meta açıklama, GitHub) → okuma özeti ve kişisel ana sayfa →
    özel alan adı kararı, ardından SOC-04 ile VIS-01 birlikte → katalog büyütme (CAT-06) ve demo incelemeleri →
    17D → READ-04. 2026-11-27 kararındaki sıra (17D, sonra okuma özeti) değişti. Gerekçe: döngü kullanıcıya
    geri gösterilmeden kapanmıyor; site ve repo dışarıdan bugünkü hâliyle görünmüyor; katalog ve inceleme
    verisi yeni özellikleri gösteremeyecek kadar az.
  - Özel alan adı teknik hatta satır aldı; alan adı seçimi ve satın alma kullanıcıda.
  - **Açık soru (karar verilmedi):** gerçek kullanıcıya açılmanın ölçütü ya da tarihi. "Hedef" bölümü "site
    gerçek kullanıcılara açılmıyor" diyor, 2026-11-27 kararı "proje demodan çıkabilir" diyor. Paket C, LEGAL-01,
    MEAS-01 ve hata izlemenin zamanı bu karara bağlı. → **2026-12-13'te karar verildi** (aşağıda).
- **2026-12-13 (kullanıcı):**
  - Ürün incelemesi yapıldı ([PRODUCT_REVIEW](PRODUCT_REVIEW.md); öneri asistandan): ziyaretçi akışı canlıda,
    okur ve yönetici akışı yerelde tarayıcıyla denendi. Hüküm: okuma döngüsü hazır; katalog, hesap kurtarma,
    kapasite ve işletme gerçek okur için eksik.
  - **2026-12-08'deki açık soru kapandı: kapalı beta.** Kullanıcı incelemenin önerisine "Öyle yapalım" dedi.
    10–30 davetli okur, site duyurulmaz; davet, beta kapısı karşılanınca. Açık kayıt ayrı bir karar.
  - **Yeni sıra:** küçük arayüz paketi ("Şimdi", [#185](https://github.com/mtgezgin/BookHub/issues/185); özel alan adı aynı anda, kullanıcıda) →
    beta kapısı → katalogun ilk dalgası (CAT-06) → davet. Beta sırasında 17D ve READ-04 geri bildirime göre;
    SOC-04 + VIS-01 açık kayda yakın. 2026-12-08 sırası değişti: SOC-04 + VIS-01 "Şimdi"den açık kayda yakın
    bir yere kaydı; demo incelemeleri yazılmayacak.
    Gerekçe: kapalı betada paylaşım ve arama motoru öncelik değil; okurun kaybolduğu yerler (katalog, hesap
    kurtarma, iletişim) önce.
  - Beş yeni backlog maddesi: MOD-05, MOD-06, REV-06, UX-04, VIS-04 ([FEATURE_REQUESTS](FEATURE_REQUESTS.md)).
- **2026-12-14:** küçük arayüz paketi canlıda ([#185](https://github.com/mtgezgin/BookHub/issues/185), PR #189).
  Sıradaki iş beta kapısı; e-posta gönderimi özel alan adını bekliyor (kullanıcıda).
