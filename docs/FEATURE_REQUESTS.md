# BookHub — Özellik talepleri ve ürün geliştirme planı

Tarih: **20 Eylül 2026** · Son güncelleme: **13 Aralık 2026** (beş yeni madde ve kapalı beta kararı; aşağıdaki tablo 17 Ekim'deki hâli gösterir; sıra [ROADMAP.md](ROADMAP.md)'de)  
Durum: **Ürün önerisi / önceliklendirilecek backlog**

Bu belge, mevcut kitap kataloğunu kişisel kitaplık, okuma takibi ve topluluk üzerinden keşif ürününe dönüştürmek için önerilen özellikleri somutlaştırır. Özelliklerin uygulanmış olduğunu veya bütün iş kurallarının kesinleştiğini ifade etmez. Kapsam, önceki kod incelemesi ve ürün görüşmesine dayanır; güncel uygulama durumunun yeniden denetimi değildir.

Teknik hata ve güvenlik bulguları ayrı tutulur: [REVIEW_FEEDBACK.md](REVIEW_FEEDBACK.md). Mevcut proje vizyonu: [PROJECT_BRIEF.md](PROJECT_BRIEF.md). Bu doküman, önceki brief'i değiştirmez; çelişen yeni ürün kuralları aşağıda açıkça işaretlenmiştir.

## Durum özeti (17 Ekim 2026)

Kodla karşılaştırma (origin/main, Faz 14 sonrası). O günkü 34 maddenin hiçbiri tam değil: **7'si kısmen var,
27'si yok**. Hangi sırayla ele alınacakları: [ROADMAP.md](ROADMAP.md) (Faz 15 = Paket A).

| ID | Durum | Var olan | Eksik |
| --- | --- | --- | --- |
| CAT-01 | kısmen | Detayda kapak (yüklenemezse üretilmiş kapak), yazar, yıl, sayfa, dil, türler, açıklama; kendi puanı topluluk ortalamasından ayrı; benzer kitaplar | Detaydan kitaplığa ekleme (LIB-01), kendi incelemesi (REV-01), yayınevi |
| CAT-02 | tamamlandı (Faz 16) | Eser/baskı ayrımı, admin baskı uçları, "Diğer baskılar" şeridi ([phase-16](phases/phase-16-works-editions.md), [#36](https://github.com/mtgezgin/BookHub/issues/36)) | Kullanıcının baskı önermesi ([#79](https://github.com/mtgezgin/BookHub/issues/79)); okuma kaydının baskıya bağlanması (Faz 17) |
| MOD-02 | kısmen | Backend: tekil kayıt, düzenleme (PATCH), onay/red/arşiv/geri yayın, denetim geçmişi. Arayüz: durum sekmeleri, red diyaloğu | Arayüzde bütün alanlar, öneren ve geçmiş; onay öncesi düzeltme; zorunlu red gerekçesi; eşzamanlı düzenleme uyarısı |
| DISC-01 | kısmen | Türkçe duyarlı başlık/yazar araması ve yazarken arama (Faz 16b), tür filtresi, "En yeni" ve "En yüksek puan" sıralaması; filtre URL'de, bayat yanıt koruması, boş sonuçta "filtreleri temizle" | Dil ve sayfa aralığı filtresi, başlığa göre sıralama, aktif filtre etiketleri |
| DISC-02 | kısmen | Detayda ilk türe göre benzer kitaplar, gerekçe başlıkta | Ortak türlerin birlikte değerlendirilmesi, ağırlıklı puanla sıralama |
| ACC-02 | kısmen | Mevcut parolayla değiştirme; değişince diğer bütün oturumlar kapanır (Faz 13) | "Parolamı unuttum" ve e-postayla sıfırlama |
| UX-01 | kısmen | İskelet yükleme, boş ve hata durumları, bildirimler, çift gönderim koruması, girişten güvenli dönüş | "Yeniden dene", girişten sonra yarım kalan işlemi sürdürme, F10/F11'in kalanları |
| UX-02 | kısmen | "İçeriğe atla", anlamlı etiketler, diyaloglarda odak yönetimi, mobil menü | 320/360/390 px doğrulaması (F13) |

**Yok:** LIB-01–03, READ-01–03, STATS-01–02, CAT-03, REV-01–03, MOD-01, MOD-03, MOD-04, DISC-03,
DISC-04, SOC-01–03, ACC-01, ACC-03, ACC-04 (altyapısı var: Faz 13'ün oturum aileleri), DATA-01,
DATA-02, NOTIF-01.

**Güncelleme (25 Ekim 2026, Faz 15 — [#42](https://github.com/mtgezgin/BookHub/issues/42)):** LIB-01 ve LIB-02 canlıda
(PR [#43](https://github.com/mtgezgin/BookHub/pull/43), canlı doğrulama 25 Ekim). Aynı fazda SOC-02'nin "varsayılan gizli" yarısı (kitaplığı yalnız sahibi
görür; herkese açık uç yok) ve CAT-01'in "detaydan kitaplığa ekleme" eksiği de kapandı. Arama
Kitaplığım'da Enter ile çalışır (katalogdaki gibi yazarken değil).

**Güncelleme (16 Kasım 2026, Faz 16 — [#36](https://github.com/mtgezgin/BookHub/issues/36)):** CAT-02 canlıda
(PR [#73](https://github.com/mtgezgin/BookHub/pull/73) ve [#74](https://github.com/mtgezgin/BookHub/pull/74), canlı doğrulama 15 Kasım).
Baskıları yalnız admin ekler; kullanıcının baskı önermesi [#79](https://github.com/mtgezgin/BookHub/issues/79)'da, Faz 18'le birlikte.

**Güncelleme (17 Kasım 2026):** ACC-05 (Google ile giriş) backlog'a eklendi (kullanıcı talebi). Ön koşulu
özel alan adı: canlı `code.run` adresiyle Google girişi kurulamıyor (gerekçe ve adımlar
[ACC-05](#acc-05--google-ile-giriş)'te). Sırası [ROADMAP](ROADMAP.md)'te henüz belirlenmedi.

**Güncelleme (19 Kasım 2026, Faz 16b — [#82](https://github.com/mtgezgin/BookHub/issues/82)):** DISC-01'in arama yarısı
canlıda (PR [#89](https://github.com/mtgezgin/BookHub/pull/89), 18 Kasım): Türkçe duyarlı, index'li arama ("ince memed"
"İnce Memed"i bulur) ve yazarken arama (en az 3 harf, 300 ms). Madde "kısmen" kalıyor: dil ve sayfa
aralığı süzgeci, başlığa göre sıralama ve aktif süzgeç etiketleri yok.

**Güncelleme (25 Kasım 2026, Faz 17A-1 — [#80](https://github.com/mtgezgin/BookHub/issues/80)):** READ-01 ve READ-02
canlıda (PR [#121](https://github.com/mtgezgin/BookHub/pull/121), canlı doğrulama 25 Kasım):
- okumaya başlama, sayfa ya da yüzde ilerleme;
- bitirme, yarım bırakma, devam etme;
- tarihleri düzeltilebilen okuma geçmişi;
- eski ekrandan yazım 409 alıyor (sessizce ezilmiyor).

Kurallar 17A-2'den beri veritabanında da zorlanıyor (CHECK kısıtları, PR [#123](https://github.com/mtgezgin/BookHub/pull/123)). Aynı kitabı yeniden okumanın temeli
(her okuma ayrı geçmiş satırı) bu fazda geldi; READ-03'ün geçmiş okumaları listeleme ekranı ayrıca
değerlendirilecek.

**Güncelleme (23 Kasım 2026):** altı yeni madde "Önerildi" olarak eklendi (kullanıcı kararı; öneri
asistandan): [READ-04](#read-04--kişisel-notlar-ve-alıntılar) notlar ve alıntılar,
[CAT-04](#cat-04--kitap-serileri) seriler, [DISC-05](#disc-05--yazarın-diğer-kitapları) yazarın diğer
kitapları, [SOC-04](#soc-04--kitap-bağlantısı-önizlemesi) bağlantı önizlemesi,
[DATA-03](#data-03--başka-sitelerden-içe-aktarma) içe aktarma, [UX-03](#ux-03--telefona-kurulabilir-site-pwa-ilk-adım)
kurulabilir site. READ-04 ve DATA-03 önce § 18'de ertelenmişti. Sıraları [ROADMAP](ROADMAP.md)'te.

**Güncelleme (7 Aralık 2026, durum düzeltmesi):** canlıya çıkmış dört madde hâlâ "Önerildi" görünüyordu; işaretlendi.
- REV-01 ve REV-02: Faz 17B, canlıda 26 Kasım ([#80](https://github.com/mtgezgin/BookHub/issues/80)).
- REV-04: Faz 17C, canlıda 28 Kasım ([#128](https://github.com/mtgezgin/BookHub/issues/128)).
- CAT-05: Faz 19A, canlıda 2 Aralık ([#144](https://github.com/mtgezgin/BookHub/issues/144)); daraltma (19C: veritabanı kuralı, `author_ids`) canlıda 8 Aralık.
- DISC-05: yazar sayfası "yazarın kitapları" ihtiyacını karşılıyor; katalogdaki yazar süzgeci ve detaydaki şerit yapılmadı. "Kısmen".
- DISC-06: Faz 19B, canlıda 7 Aralık (backend PR [#151](https://github.com/mtgezgin/BookHub/pull/151), arayüz PR [#168](https://github.com/mtgezgin/BookHub/pull/168)). Katalogda edebiyat süzgeci yapılmadı.

**Güncelleme (8 Aralık 2026, ürün incelemesi):** 7 Aralık'taki ürün incelemesinin (belgeler, GitHub, canlı siteye
HTTP istekleri; bulgular repoda ve canlıda doğrulandı) ardından yedi madde "Önerildi" olarak eklendi (kullanıcı
onayı; kimlik ve öncelik önerisi asistandan): [VIS-01](#vis-01--arama-motoru-görünürlüğü),
[VIS-02](#vis-02--kalıcı-kitap-adresi), [VIS-03](#vis-03--kayıt-olmadan-deneme),
[CAT-06](#cat-06--kataloğu-toplu-büyütme), [MEAS-01](#meas-01--ürün-ölçümü),
[LEGAL-01](#legal-01--gizlilik-ve-kullanım-koşulları-sayfaları), [NOTIF-02](#notif-02--e-postayla-bildirim).
Sıraları [ROADMAP](ROADMAP.md)'te. İncelemenin backlog maddesi olmayan bulguları (README, meta açıklama, GitHub
vitrini, özel alan adı, hata izleme, demo incelemeleri) ROADMAP'te iş olarak duruyor.

**Güncelleme (13 Aralık 2026, ürün incelemesi):** gerçek kullanıcıya hazırlık denetiminin
([PRODUCT_REVIEW](PRODUCT_REVIEW.md); ziyaretçi akışı canlıda, okur ve yönetici akışı yerelde tarayıcıyla denendi)
ardından beş madde "Önerildi" olarak eklendi (kullanıcı onayı: "Öyle yapalım"; kimlik ve öncelik önerisi
asistandan): [MOD-05](#mod-05--sonuçsuz-aramadan-kitap-önermeye-geçiş),
[MOD-06](#mod-06--hesabı-askıya-alma-ve-içeriklerini-topluca-gizleme),
[REV-06](#rev-06--okurun-kendi-yorumunu-silmesi), [UX-04](#ux-04--hakkında-iletişim-ve-geri-bildirim),
[VIS-04](#vis-04--ziyaretçiye-ürünün-değerini-anlatan-karşılama). Aynı gün kapalı beta kararı verildi; sıra
[ROADMAP](ROADMAP.md)'te.

Üstteki tablo 17 Ekim'in fotoğrafıdır ve güncellenmez; bir maddenin bugünkü durumu kendi başlığının altındaki satırdadır.

## 1. Ürün yönü ve temel ihtiyaç

**Ürün sözü:** Okumak istediğin kitapları bul, okumalarını takip et ve düşüncelerini paylaş.

Katalog, puan ve yorum temel etkileşimi sağlar. En büyük ürün boşluğu, kullanıcının zaman içinde değer biriktirdiği ve tekrar ziyaret ettiği kişisel alanın eksikliğidir. İlk hedef yeni ekran sayısını artırmak değil, şu döngüyü tamamlamaktır:

**Keşfet → kitaplığına ekle → okumaya başla → ilerlemeyi kaydet → bitir → değerlendir → yeni kitap keşfet.**

İkinci döngü katkı üzerinedir:

**Kitap öner → durumunu izle → geri bildirim al → düzelt → yayınlandığını gör.**

## 2. Öncelik ve takip kuralları

- **P0 — Temel:** İlk ürün paketinin parçası veya gerçek kullanıcılara açılmadan önce gerekli hesap işlevi.
- **P1 — Sonraki:** Temel kullanımın değerini artırır; P0 akışları tamamlandıktan sonra uygulanır.
- **P2 — Daha sonra:** Kullanım ve veri oluşunca değerlendirilir.
- Her özellik başlangıçta **önerildi** durumundadır. İşaretlenmeyen kutu, mevcut kodda kesinlikle hiç karşılığı olmadığı anlamına gelmez; uygulama öncesinde kapsam farkı kontrol edilir.
- Öncelik, tek başına geliştirme sırası değildir. Bağımlılıklar ve bölüm 15'teki paketler birlikte değerlendirilir.
- Sayısal aralıklar, varsayılanlar ve silme davranışları bu belgede **önerilen ürün kararlarıdır**; implementation öncesinde karara bağlanır.

## 3. Kategori haritası

| Kategori | Özellik ID'leri | Cevaplanan kullanıcı sorusu |
|---|---|---|
| Kişisel kitaplık ve raflar | LIB-01–03 | Kitaplarımı nerede düzenleyeceğim? |
| Okuma oturumları ve ilerleme | READ-01–04 | Ne okuyorum, ne kadar ilerledim? |
| Okuma hedefi ve kişisel özet | STATS-01–02 | Okuma alışkanlığım nasıl değişiyor? |
| Kitap detayı ve katalog kimliği | CAT-01–06 | Bu kitap bana uygun mu, doğru baskı mı? |
| İncelemeler ve değerlendirmeler | REV-01–06 | Okuyanlar ne düşünüyor? |
| Kullanıcı katkısı ve moderasyon | MOD-01–06 | Katkıma ne oldu, hatayı nasıl düzeltebilirim? |
| Arama, keşif ve öneriler | DISC-01–06 | Sırada ne okuyabilirim? |
| Profil, görünürlük ve sosyal akış | SOC-01–04 | Kimlerle neyi paylaşacağım? |
| Hesap erişimi ve oturum kontrolü | ACC-01–05 | Hesabımı nasıl korur ve yönetirim? |
| Veri sahipliği ve taşınabilirlik | DATA-01–03 | Verimi alabilir veya hesabımı silebilir miyim? |
| Bildirimler | NOTIF-01–02 | Katkımın sonucunu nasıl öğrenirim? |
| Ortak kullanıcı deneyimi | UX-01–04 | İşlemler anlaşılır ve erişilebilir mi? |
| Görünürlük | VIS-01–04 | Siteyi nasıl bulurum, kayıt olmadan ne görürüm? |
| Ölçüm | MEAS-01 | Ürün işe yarıyor mu, nereden bileceğiz? |
| Yasal sayfalar | LEGAL-01 | Verime ne oluyor, kurallar ne? |

## 4. Kişisel kitaplık ve raflar

### LIB-01 — Kitabı kişisel kitaplığa ekleme ve durum seçme

- [x] **P0 · Tamamlandı** (Faz 15, [#42](https://github.com/mtgezgin/BookHub/issues/42); canlıda doğrulandı 2026-10-25)
- **Kullanıcı ihtiyacı:** Okumak istediğim, okuduğum ve bıraktığım kitapları tek yerde tutmak.
- **Ekran/akış:** Kitap kartı veya detay → Kitaplığıma ekle → durum seç → aynı yerde seçili durumu gör.
- **İlk kapsam:** Okumak istiyorum, Şu an okuyorum, Okudum, Yarım bıraktım. Kitaplığımdan çıkar işlemi.
- **İş kuralları:** Kullanıcı-kitap çifti tek kitaplık kaydıdır. Aynı kitap tek ana okuma durumunda bulunur. Kaydın sahibi oturumdan belirlenir. Tekrarlanan ekleme ikinci kayıt oluşturmaz. Kitaplıktan çıkarma puan ve herkese açık incelemeyi sessizce silmez.
- **Kabul kriterleri:** Durum kart, detay ve kitaplıkta tutarlıdır; sayfa yenilemede korunur. Başkasının kaydı değiştirilemez. Çıkarma öncesinde okuma geçmişine etkisi açıkça gösterilir.
- **Bağımlılıklar:** Mevcut kimlik ve katalog. F10–F11 veri doğruluğu sorunlarıyla birlikte değerlendirilir.
- **İlk sürüm dışında:** Özel raflar, sürükle-bırak, toplu düzenleme.

### LIB-02 — Kitaplığım ekranı ve kişisel filtreleme

- [x] **P0 · Tamamlandı** (Faz 15, [#42](https://github.com/mtgezgin/BookHub/issues/42); canlıda doğrulandı 2026-10-25)
- **Kullanıcı ihtiyacı:** Biriktirdiğim kitaplar arasında hızlıca doğru kitaba ulaşmak.
- **Ekran/akış:** Ana navigasyon → Kitaplığım → durum sekmesi/filtre → kitap detayı.
- **İlk kapsam:** Başlık/yazar araması; durum, tür ve kendi puanına göre filtreleme; eklenme tarihi ve başlığa göre sıralama; sayfalama. Kendi puanı olmayanlar için ayrı filtre.
- **İş kuralları:** Filtreler yalnız kullanıcının kitaplığını arar. Topluluk puanı ile kişisel puan etiketleri ayrıdır. Filtre ve sayfa URL'de tutulur; filtre değişince ilk sayfaya dönülür.
- **Kabul kriterleri:** Geri/ileri gezinmede filtreler korunur. Boş kitaplıkta keşfe yönlendirme, boş filtre sonucunda filtreyi temizleme eylemi bulunur. Sonuç sayısı geçerli filtreyle eşleşir.
- **Bağımlılık:** LIB-01.

### LIB-03 — Favoriler ve özel raflar

- [ ] **P2 · Önerildi**
- **Kullanıcı ihtiyacı:** Kitapları okuma durumundan bağımsız temalarla düzenlemek.
- **İlk kapsam:** Favori işareti; isimli özel raf oluşturma, yeniden adlandırma, silme; bir kitabı birden fazla özel rafa ekleme.
- **İş kuralları:** Özel raflar ana okuma durumunu değiştirmez. Raf silmek kitaplık kaydını silmez. Başlangıçta raflar özeldir; paylaşım SOC-02'ye bağlıdır.
- **Kabul kriterleri:** Bir kitap hem Okudum hem Favoriler hem de bir özel rafta bulunabilir; birinden çıkarılması diğerlerini etkilemez.
- **Bağımlılıklar:** LIB-01–02. İlk ürün paketine dahil değildir.

## 5. Okuma oturumları ve ilerleme

### READ-01 — Okuma başlatma ve ilerleme güncelleme

- [x] **P0 · Tamamlandı** (Faz 17A-1, [#80](https://github.com/mtgezgin/BookHub/issues/80); canlıda doğrulandı 2026-11-25; veritabanı kısıtları 17A-2'de, canlıda)
- **Kullanıcı ihtiyacı:** Kitapta nerede kaldığımı kaydetmek.
- **Ekran/akış:** Kitap detayı/Kitaplığım → Okumaya başla → sayfa veya yüzde gir → ilerlemeyi güncelle.
- **İlk kapsam:** Aktif okuma kaydı, başlama tarihi, ilerleme birimi ve değeri. Toplam sayfa bilinmiyorsa yüzde kullanılabilir.
- **İş kuralları:** Kullanıcı-kitap başına en fazla bir aktif okuma kaydı. Sayfa negatif olamaz; bilinen toplamı aşamaz. Yüzde 0–100 aralığındadır. Yanlış giriş düzeltilebilmeli; ilerlemenin geriye alınması yasaklanmamalı. Başlangıçta tek birim tutulur; dönüşüm için yeterli bilgi yoksa tahmin yapılmaz.
- **Kabul kriterleri:** İlerleme yenilemede korunur; iki aktif kayıt oluşmaz. Aynı kayda eski ekran üzerinden yazım yeni değeri sessizce ezmez. Bilinmeyen toplam, 0 sayfa gibi gösterilmez.
- **Bağımlılıklar:** LIB-01; sayfa sayısı için CAT-02 kararı.

### READ-02 — Bitirme, yarım bırakma ve okuma geçmişi

- [x] **P0 · Tamamlandı** (Faz 17A-1, [#80](https://github.com/mtgezgin/BookHub/issues/80); canlıda doğrulandı 2026-11-25; veritabanı kısıtları 17A-2'de, canlıda)
- **Kullanıcı ihtiyacı:** Ne zaman başlayıp bitirdiğimi ve yarım bıraktığımı hatırlamak.
- **İlk kapsam:** Bitirdim/Yarım bıraktım eylemleri; başlangıç/bitiş tarihini düzeltme; kitap bazında geçmiş kaydı. Önceden okunmuş kitap, tarih bilinmeden Okudum olarak eklenebilir.
- **İş kuralları:** Kitaplık durumu ve aktif okuma kaydı tutarlı güncellenir. Bilinen bitiş başlangıçtan önce olamaz. Bilinmeyen tarihler uydurulmaz. Bitirme sonrası puan/inceleme daveti isteğe bağlıdır.
- **Kabul kriterleri:** Kitabı bitirmek aktif kaydı kapatır ve kitaplık durumunu günceller. İşlem kısmen uygulanamaz. Tarihsiz tamamlanmış kitap yıllık istatistiğe rastgele bir tarihle eklenmez.
- **Bağımlılıklar:** READ-01, LIB-01.

### READ-03 — Aynı kitabı yeniden okuma

- [ ] **P1 · Önerildi**
- **Kullanıcı ihtiyacı:** İkinci okumam ilk okuma tarihlerimi silmesin.
- **İlk kapsam:** Tek kitaplık kaydına bağlı birden çok okuma kaydı; geçmiş okumaların listesi ve yeni okuma başlatma.
- **İş kuralları:** Yeni okuma önceki kaydı değiştirmez. Aynı anda en fazla bir aktif kayıt vardır. Kitaba verilen kişisel puan, her okuma için çoğaltılmaz.
- **Kabul kriterleri:** İki tamamlanmış okuma ayrı tarihlerle görünür; kişisel kitaplıkta kitap tek görünür. İstatistiklerde tekrar okuma kuralı açıkça uygulanır.
- **Bağımlılık:** READ-02. Veri modeli ilk sürümde bu genişlemeyi engellememeli.

### READ-04 — Kişisel notlar ve alıntılar

- [ ] **P1 · Önerildi** (2026-11-23; önce § 18'de ertelenmişti)
- **Kullanıcı ihtiyacı:** Okurken beğendiğim cümleyi ve aklıma geleni kitabın yanında saklamak.
- **Ekran/akış:** Kitap detayı → Notlarım → not ya da alıntı ekle (isteğe bağlı sayfa numarası) → listede düzenle / sil.
- **İlk kapsam:** Kitap başına birden çok kısa not ve alıntı; tür (not / alıntı), metin, sayfa; en yeni önce liste. Yalnız sahibi görür.
- **İş kuralları:** Özeldir: herkese açık uç, sayaç ya da önizleme yok (SOC-02 kuralı); bu yüzden moderasyon gerektirmez. Kitaplıktan çıkarmak notları silmez (Faz 15 ve 17'deki "çıkarmak silmez" ile aynı). Hesap silinince silinir. Metin sınırı ve yazma hız sınırı vardır.
- **Kabul kriterleri:** Başkasının notu hiçbir uçtan okunamaz (404). Türkçe karakter ve satır sonu korunur. DATA-01 dışa aktarımı notları kapsar.
- **Bağımlılıklar:** LIB-01. İlk sürüm dışında: notların paylaşılması, alıntı kartı görseli, notlarda arama.

## 6. Okuma hedefi ve kişisel özet

### STATS-01 — Aylık ve yıllık okuma özeti

- [ ] **P1 · Önerildi**
- **İlk kapsam:** Tamamlanan okuma sayısı, farklı kitap sayısı, aylara göre dağılım. Tarih veya sayfa bilgisi eksik kayıtlar için açıklama.
- **İş kuralları:** Kaynak veri okuma kayıtlarıdır. Tekrar okumalar tamamlanan okuma sayısına dahil edilir; farklı kitap sayısında tek sayılır. İlk sürümde kısmi ilerlemeleri toplayıp kesin bir “okunan sayfa” iddiası üretilmez.
- **Kabul kriterleri:** Bir bitiş tarihi değişince ilgili ay/yıl toplamları değişir. Yarım bırakılan ve tarihi bilinmeyen kayıtlar tamamlanan yıllık okuma sayısına dahil edilmez. Yıl sınırı kullanıcının belirlenen saat dilimine göre hesaplanır.
- **Bağımlılık:** READ-02; tekrar okuma için READ-03.

### STATS-02 — Yıllık kitap hedefi

- [ ] **P2 · Önerildi**
- **İlk kapsam:** Yıla özel pozitif tam sayı hedefi; güncelleme, kaldırma ve gerçekleşme göstergesi.
- **İş kuralları:** Önerilen ölçü tamamlanan okuma sayısıdır; tekrar okumaların dahil olduğu kullanıcıya açıklanır. Hedef değiştirmek geçmiş kayıtları değiştirmez.
- **Kabul kriterleri:** Hedef ve STATS-01 aynı sayıyı kullanır. Hedefe ulaşma yalnız doğru yılın kayıtlarına dayanır. Hedef belirlemeyen kullanıcı eksik profil olarak işaretlenmez.
- **Bağımlılık:** STATS-01. İlk sürüm dışında: seri koruma, rozet ve yarışma.

## 7. Kitap detayı ve katalog kimliği

### CAT-01 — Karar vermeyi destekleyen kitap detayı

- [ ] **P0 · Önerildi**
- **İlk kapsam:** Kapak, başlık, yazar, açıklama, türler, dil, yayın ve sayfa bilgisi; kitaplığa ekleme; kendi puanı/incelemesi; topluluk değerlendirmeleri. Benzer kitaplar DISC-02 hazır olduğunda eklenir.
- **İş kuralları:** Bilinmeyen alanlar yanlış varsayılanlarla doldurulmaz. Kapak yüklenemezse yer tutucu gösterilir. Kullanıcının puanı topluluk ortalamasından ayrılır.
- **Kabul kriterleri:** Kullanıcı detaydan ayrılmadan kitabı kitaplığına ekleyebilir. Boş açıklama veya bozuk kapak sayfayı bozmaz. Mobilde temel eylemler erişilebilir ve kitap kimliği yüklenmeden yazma işlemi yapılamaz.
- **Bağımlılıklar:** LIB-01, REV-01, mevcut katalog; parçalar bağımsız teslim edilebilir.

### CAT-02 — Eser ve baskı kimliği kararı

- [x] **P0 karar / P1 tam uygulama · Tamamlandı** (Faz 16, [#36](https://github.com/mtgezgin/BookHub/issues/36); canlıda doğrulandı 2026-11-15)
- **Karar kaydı:** [phases/phase-16-works-editions.md](phases/phase-16-works-editions.md) ·
  [#36](https://github.com/mtgezgin/BookHub/issues/36). `books` eser olarak kalır; yeni `editions`
  tablosu, kitap başına bir varsayılan baskı; puan ve yorum eser düzeyinde; genişlet → daralt, iki PR.
  Baskıları ilk sürümde yalnız admin ekler. Okuma kaydının baskıya bağlanması Faz 17'de.
- **İhtiyaç:** Aynı eserin farklı dil, çeviri ve baskılarını yanlışlıkla bağımsız kitaplar gibi çoğaltmamak.
- **Önerilen ayrım:** Eser: ortak başlık/kimlik/yazar ilişkisi. Baskı: ISBN, dil, yayınevi, çevirmen, yayın yılı, kapak ve sayfa sayısı. Bir eserin birden çok baskısı olabilir; ISBN her eserde zorunlu değildir.
- **Önerilen ürün kuralı:** Puan ve inceleme eser düzeyinde; okuma kaydı isteğe bağlı baskıya bağlı. Baskıya özgü eleştiri incelemede bağlam olarak gösterilebilir. Bu kural uygulama öncesi karara bağlanmalıdır.
- **İlk teslimat:** Kısa bir karar kaydı ve mevcut book ID'lerinin eşlenme/migration planı. Tam baskı seçici sonraki pakette olabilir.
- **Kabul kriterleri:** İki baskının farklı sayfa/kapak bilgisi tutulabilir. Mevcut URL, puan ve kitaplık ilişkileri kaybolmaz. Baskı değişimi eski ilerlemeyi sessizce yeni sayfa toplamına dönüştürmez.
- **Bağımlılıklar:** READ-01, CAT-03 ve katalog birleştirme tasarımını etkiler; kapsam büyümeden karar verilmelidir.

### CAT-03 — ISBN ile katalog bilgisi ön doldurma

- [ ] **P2 · Önerildi**
- **İlk kapsam:** ISBN girişi → biçim/checksum doğrulama → önce mevcut katalogda arama → gerekirse dış kaynaktan taslak → kullanıcı/admin kontrolü → normal öneri akışı.
- **İş kuralları:** Dış sonuç doğrudan yayınlanmaz. Bulunan mevcut baskı için tekrar oluşturmak yerine mevcut kayda yönlendirilir. Sağlayıcı kesintisi manuel girişi engellemez.
- **Kabul kriterleri:** Aynı ISBN için mükerrer baskı üretilmez. Eksik veya hatalı metadata düzeltilebilir. Kaynak ve alınma zamanı izlenebilir.
- **Bağımlılıklar:** CAT-02, MOD-01–02. Sağlayıcı seçimi, kullanım şartları, görsel kullanım hakları ve kota ayrıca araştırılır; bu belge sağlayıcı taahhüdü içermez.

### CAT-04 — Kitap serileri

- [ ] **P2 · Önerildi** (2026-11-23)
- **Kullanıcı ihtiyacı:** Bir serinin kaçıncı kitabındayım, sıradaki hangisi?
- **Ekran/akış:** Kitap detayı → "Vakıf serisi, 2/7" → seri sayfası (sıralı kitaplar, kendi durumum) → sıradaki kitap.
- **İlk kapsam:** Seri adı; eserin seri içindeki sırası; seri sayfası; detayda önceki / sonraki kitap. Seriyi yalnız admin tanımlar.
- **İş kuralları:** Seri **eser** düzeyindedir (baskı değil; CAT-02). Bir eser ilk sürümde en fazla bir seridedir. Sıra boşluklu olabilir (1, 2, 4); sıra numarası uydurulmaz. Yayında olmayan kitaplar seri sayfasında görünmez.
- **Kabul kriterleri:** Aynı seride aynı sıra iki kez kullanılamaz. Seriden çıkarılan kitap sayfadan kalkar. Kullanıcının kitaplık durumu seri sayfasında doğru görünür.
- **Bağımlılıklar:** CAT-02; kullanıcının seri önermesi MOD-01–02 ile.

### CAT-05 — Yazar kaydı ve yazar sayfası

- [x] **P1 · Tamamlandı** (Faz 19A, [#144](https://github.com/mtgezgin/BookHub/issues/144); canlıda 2026-12-02; daraltma 19C, canlıda 2026-12-08)
- **Kullanıcı ihtiyacı:** Bir yazarı tanımak ve bütün kitaplarını tek yerde görmek.
- **Ekran/akış:** Kitap detayında yazar adı → yazar sayfası (kısa biyografi, edebiyatı, kitapları) → kitap.
- **İlk kapsam:** Yazar ayrı bir kayıt (ad, kısa biyografi, sayfa adresi); mevcut kitaplar yazar kayıtlarına bağlanır; yazar sayfası. Yazarı yalnız admin tanımlar ve düzenler.
- **İş kuralları:** Yazar bugün eserde düz metin (`books.author`). Geçiş genişlet → yayınla → daralt sırasıyla yapılır. Ortak yazarlı eser birden çok yazara bağlanabilir. Aynı yazarın farklı yazılmış adları tek kayıtta birleştirilir; kullanıcı önerisindeki yazar adının nasıl eşleneceği spec'te kararlaştırılır.
- **Kabul kriterleri:** Her yayındaki kitap en az bir yazar kaydına bağlı. Yazar sayfası yayında olmayan kitapları göstermez. Arama yazar adını eskisi gibi bulur (`search_fold`).
- **Bağımlılıklar:** CAT-02. DISC-05 ve DISC-06 buna dayanır; DISC-05'in "düz metin eşleşmesi" ilk kapsamı bu kayıtla yer değiştirir.

### CAT-06 — Kataloğu toplu büyütme

- [ ] **P1 · Önerildi** (2026-12-08)
- **Kullanıcı ihtiyacı:** Aradığım kitabın katalogda olması. Katalog 2026-10-04'ten beri 53 kitap; keşif, benzer kitaplar ve edebiyat sayfaları bu sayıyla sınırlı kalıyor.
- **Ekran/akış:** Yönetici → İçe aktar → ISBN listesi ya da dosya → eşleşme önizlemesi (yeni / zaten var / bulunamadı) → seçilenler taslak olarak oluşur → normal moderasyon akışıyla yayınlanır.
- **İlk kapsam:** Yalnız yönetici. Dış kaynaktan başlık, yazar, yıl, sayfa, dil ve kapak taslağı; yazar adı mevcut yazar kaydına çözülür (CAT-05), baskı kaydı oluşur (CAT-02).
- **İş kuralları:** Dış sonuç doğrudan yayınlanmaz. Var olan eser ya da baskı yeniden oluşturulmaz. Kapak adresleri F37 (#104) kuralına uyar. Kaynak ve alınma zamanı kayıtta izlenir. Sağlayıcı seçimi, kullanım şartları, kapak görseli hakları ve kota spec'te araştırılır; bu madde sağlayıcı taahhüdü içermez.
- **Kabul kriterleri:** Aynı ISBN ikinci kez içe aktarılınca mükerrer kayıt oluşmaz. Önizlemesiz yazım yok. Sağlayıcı kesintisinde iş yarım veriyle yayınlanmaz. Eklenen kitaplar aramada ve yazar sayfasında görünür.
- **Bağımlılıklar:** CAT-02, CAT-05, MOD-02. CAT-03 aynı dış kaynak araştırmasına dayanır: CAT-03 tek kitabı kullanıcı önerisinde ön doldurur, bu madde yöneticinin toplu işidir.

## 8. İncelemeler ve değerlendirmeler

### REV-01 — Kendi kitap incelemesini yazma ve yönetme

- [x] **P0 · Tamamlandı** (Faz 17B, [#80](https://github.com/mtgezgin/BookHub/issues/80); canlıda 2026-11-26, canlı doğrulama 2026-11-27)
- **Kullanıcı ihtiyacı:** Puanımın nedenini anlatmak ve sonradan düzeltmek.
- **İlk kapsam:** Kitap başına kullanıcıya ait tek inceleme; yazma, düzenleme ve silme; oluşturma/güncelleme tarihi. Mevcut puan aynı kaynaktan gösterilir, ikinci bir puan alanı oluşturulmaz. Puan vermeden inceleme yazmak mümkündür.
- **İş kuralları:** İnceleme uzun değerlendirmedir; mevcut kısa yorumlarla aynı şey değildir. Kullanıcı yalnız kendi incelemesini yönetir. İncelemeyi silmek puanı otomatik silmez; bu açıkça belirtilir. Metin sınırı ve moderasyon görünürlüğü belirlenir.
- **Kabul kriterleri:** Başkasının incelemesi değiştirilemez. İkinci inceleme oluşturmak yerine mevcut inceleme düzenlenir. Düzenlendi bilgisi görünür; moderatörce gizlenmiş içerik kullanıcı düzenlemesiyle kendiliğinden yayınlanmaz.
- **Bağımlılıklar:** Mevcut kimlik/puanlama; MOD-04.
- **Brief ile ilişki:** Eski brief yalnız admin'in yorum silebileceğini söylüyor. Buradaki kullanıcı silme hakkı yeni inceleme nesnesi içindir; mevcut yorum politikası sessizce değiştirilmez. İki nesne birleştirilecekse açık ürün kararı gerekir.

### REV-02 — Spoiler işareti ve kontrollü gösterim

- [x] **P0 · Tamamlandı** (Faz 17B, [#80](https://github.com/mtgezgin/BookHub/issues/80); canlıda 2026-11-26; REV-04 ile parça başına spoiler'a genişledi)
- **İlk kapsam:** İnceleme yazarken spoiler işareti; listede ve detayda gizlenmiş metin; Spoiler'ı göster eylemi.
- **İş kuralları:** Gizleme yalnız detayda değil kart, profil ve bildirim önizlemesinde de uygulanır. İşaretli içeriğin metin özeti otomatik açığa çıkarılmaz.
- **Kabul kriterleri:** Kullanıcı açmadan spoiler metnini görmez. Klavye ve ekran okuyucuyla açma kontrolü kullanılabilir. İşaret düzenlenebilir.
- **Bağımlılık:** REV-01. İlk sürümde paragraf bazlı karmaşık editör gerekmez.

### REV-03 — İncelemeyi faydalı bulma ve sıralama

- [ ] **P1 · Önerildi**
- **İlk kapsam:** Faydalı bul/geri al; En yeni ve Faydalı bulunan sıralaması; eşitlikte deterministik tarih/ID sırası.
- **İş kuralları:** Kullanıcı-inceleme başına tek oy; kendi incelemesine oy veremez. İşlem kotası uygulanır. Gizli/silinmiş inceleme listelenmez.
- **Kabul kriterleri:** Tekrarlanan istek sayacı şişirmez. Oy geri alınınca sayı tutarlı azalır. Sayfalama kararlı çalışır.
- **Bağımlılıklar:** REV-01, MOD-04. İlk sürüm dışında: yanıt zincirleri ve özel mesajlar.

### REV-04 — Zengin metinli inceleme ve seçici spoiler

- [x] **P1 · Tamamlandı** (Faz 17C, [#128](https://github.com/mtgezgin/BookHub/issues/128); canlıda 2026-11-28, daraltma 2026-11-30)
- **Kullanıcı ihtiyacı:** İncelememi biçimlendirmek ve yalnız spoiler olan kısmı gizlemek; okurken spoiler olmayan kısmı görebilmek.
- **İlk kapsam:** İnceleme düzenleyicisinde paragraf, kalın, italik, alıntı, liste ve **satır içi spoiler**. Okuma tarafında her spoiler parçası kendi düğmesiyle açılır. Başlık, resim ve bağlantı ilk sürümde yok.
- **İş kuralları:** İnceleme HTML olarak saklanmaz; yapılandırılmış bir belge olarak saklanır ve sunucu her kaydı izin listesine göre doğrular. Okuma tarafı belgeyi kendi bileşenleriyle çizer (editör kütüphanesi yalnız yazana iner). Hazır bir editör çekirdeği kullanılır; sıfırdan editör yazılmaz (kullanıcı kararı, 2026-11-27). Eski düz metin incelemeler tek paragraflı belgeye çevrilir. Uzunluk sınırı görünen metne göre sayılır.
- **Kabul kriterleri:** Açılmayan spoiler parçasının metni sayfada yok (REV-02'nin kuralı parça başına). İzin listesinde olmayan tür ya da HTML içeren kayıt reddedilir. Düzenleyici klavyeyle ve ekran okuyucuyla kullanılabilir (axe temiz). Sürümlü yazım (409) ve yönetici gizlemesi aynen çalışır.
- **Bağımlılıklar:** REV-01, REV-02. Editör çekirdeği seçimi (lisans, paket boyutu, sürüm yaşı, erişilebilirlik) spec'te karşılaştırılır. REV-02'deki "karmaşık editör gerekmez" notu ilk sürüm içindi; bu madde onu genişletir.

### REV-05 — Zengin metinli yorumlar; düzenleyicide başlık, kod ve bağlantı

- [ ] **P1 · Planlandı** (2026-12-01; Faz 17D, spec onaylı, [#146](https://github.com/mtgezgin/BookHub/issues/146))
- **Kullanıcı ihtiyacı:** Yorumda vurgu yapmak, kitaptan bir cümleyi alıntılamak, spoiler'ı gizlemek; incelemeyi başlıklarla bölmek, kod ve kaynak bağlantısı eklemek.
- **Ekran/akış:** Kitap detayı → yorum alanına odaklan (düzenleyici o anda yüklenir) → biçimlendir → gönder → listede biçimli gör. İnceleme düzenleyicisinde yeni düğmeler: başlık, kod, kod bloğu, bağlantı.
- **İlk kapsam:** Yorumlar belge olarak saklanır (ProseMirror JSON; REV-04'ün biçimi). Yorum şeması incelemeden dardır. İncelemeye başlık (H2/H3), satır içi kod, kod bloğu ve bağlantı eklenir.
- **İş kuralları:** Markdown ya da HTML saklanmaz; ham HTML basılmaz. Bağlantı yalnız `http`/`https`; sunucu doğrular, çizim `rel="nofollow noopener ugc"` kullanır. Her yeni düğüm üç yerde birlikte tanımlanır (istemci şeması, sunucu izin listesi, çizim). 2000 karakter sınırı belgenin düz metni üzerinden. Geçiş genişlet → yayınla → daralt; `content` türetilmiş alan olarak kalır.
- **Kabul kriterleri:** Mevcut yorumlar aynı metinle okunur. `javascript:` ve `data:` adresleri reddedilir. Yalnız okuyan ziyaretçiye düzenleyici inmez. Yeni araçlar klavyeyle kullanılır, axe temiz. Düzenleyici parçası gzip'te en çok 10 kB büyür. Yorumda en çok 3, incelemede en çok 10 bağlantı. Sunucu yeni düğümleri, onları çizen arayüz canlıya çıkmadan kabul etmez.
- **Bağımlılıklar:** REV-04 (canlıda). Faz 19A `main`'e girdikten sonra başlar. Spec: [phase-17d](phases/phase-17d-rich-comments.md), issue [#146](https://github.com/mtgezgin/BookHub/issues/146).

### REV-06 — Okurun kendi yorumunu silmesi

- [ ] **P1 · Önerildi** (2026-12-13)
- **Kullanıcı ihtiyacı:** Yanlış yazdığım ya da artık durmasını istemediğim yorumu kaldırabilmek.
- **Bugünkü durum:** Yorumu yalnız yönetici silebiliyor; okur kendi yorumunun yanında düğme görmüyor ([PRODUCT_REVIEW](PRODUCT_REVIEW.md) K7, yerelde denendi).
- **İlk kapsam:** Yorum sahibine silme: API'de sahiplik kontrollü uç, arayüzde onaylı "Sil". Düzenleme REV-05 (17D) ile gelir.
- **İş kuralları:** Sahiplik servis ya da SQL katmanında kontrol edilir (IDOR yok). Silme onay ister (REVIEW_FEEDBACK F40: yönetici silmesi bugün onaysız). Silinen yorum listeden ve sayımdan birlikte düşer.
- **Kabul kriterleri:** Başkasının yorumunu silme denemesi reddedilir. Kendi yorumunu silen okur değişikliği sayfayı yenilemeden görür. Yöneticinin silme yetkisi değişmez.
- **Bağımlılıklar:** REV-05 ile aynı faza alınabilir.

## 9. Kullanıcı katkısı ve moderasyon

### MOD-01 — Önerilerim ve düzeltip yeniden gönderme

- [ ] **P0 · Önerildi**
- **İlk kapsam:** Kullanıcının kendi önerileri; bekliyor/onaylandı/reddedildi durumları; tarih ve red gerekçesi; onaylanan kitap bağlantısı. Reddedilen öneriyi düzeltip tekrar incelemeye gönderme.
- **İş kuralları:** Yayınlanmamış öneriyi sahibi ve yetkili moderatör görür. Yeniden gönderim önceki karar ve içeriğin izini silmez; öneri revizyonu ve katalog yayın durumu ayrı ele alınır.
- **Kabul kriterleri:** Başka kullanıcı bekleyen öneriyi okuyamaz. Red gerekçesi görünür. Yeniden gönderilen içerik onaysız yayınlanmaz; önceki karar geçmişte kalır.
- **Bağımlılıklar:** Mevcut öneri sistemi, MOD-02.
- **Karar gerektirir:** Mevcut REJECTED durumunun terminal olması bu akışla değişir. State machine, audit ve kullanıcı izinleri birlikte güncellenmelidir.

### MOD-02 — Tam moderasyon inceleme ekranı

- [ ] **P0 · Önerildi**
- **İlk kapsam:** Önerinin bütün alanları, öneren, revizyon ve işlem geçmişi; onay öncesi düzeltme; gerekçeli red; arşivleme ve geri yayınlama.
- **İş kuralları:** Önerilen yeni politika: red gerekçesi zorunlu. İki admin'in aynı kayıt üzerindeki çakışması sessizce üzerine yazma yerine açık uyarı üretir. Kullanıcıya gerekçe ile sistem içi not aynı alan değildir.
- **Kabul kriterleri:** Yayınlanacak içerik karar öncesi görülebilir. İptal eylemi kayıt değiştirmez. Karar, düzenleme ve audit tutarlıdır. Yanlış kararın düzeltme yolu bellidir.
- **Bağımlılıklar:** F12/F15 ile birlikte ele alınır. Red gerekçesinin zorunluluğu mevcut opsiyonel davranıştan farklı, önerilen bir ürün kararıdır.

### MOD-03 — Kitap bilgisi hatası bildirme

- [ ] **P1 · Önerildi**
- **İlk kapsam:** Kitap detayında Bilgi hatası bildir → alan seçimi → önerilen doğru değer ve isteğe bağlı kaynak → admin kuyruğu → kabul/red sonucu.
- **İş kuralları:** Kullanıcı doğrudan katalog değiştirmez. Bildirim ve uygulanan değişiklik bağlantılı tutulur. Aynı kullanıcının aynı kayıt için açık tekrar bildirimleri sınırlandırılır.
- **Kabul kriterleri:** Admin mevcut ve önerilen değeri karşılaştırabilir. Kabul edilen düzeltme audit üretir; reddedilen bildirim kataloğu değiştirmez.
- **Bağımlılık:** MOD-02. Mükerrer eserleri birleştirme ayrı, daha kapsamlı bir iş olarak planlanır.

### MOD-04 — İçerik şikâyeti ve inceleme kuyruğu

- [ ] **P1; incelemeler geniş kullanıma açılmadan önce · Önerildi**
- **İlk kapsam:** Yorum/inceleme için spam, hakaret, işaretlenmemiş spoiler ve diğer gerekçeleri; açıklama; admin kuyruğu; içeriği gizleme veya şikâyeti kapatma.
- **İş kuralları:** Şikâyetçi kimliği halka açılmaz. Tekrarlı şikâyetler birleştirilir/sınırlanır. Salt şikâyet sayısı otomatik silme sebebi değildir. Kararın aktörü ve gerekçesi kaydedilir.
- **Kabul kriterleri:** Şikâyet sahibinin kimliği içerik sahibine sızmaz. Gizlenen içerik liste, detay ve profilde tutarlı biçimde kaldırılır. Yetkisiz kullanıcı moderasyon işlemi yapamaz.
- **Bağımlılıklar:** Mevcut yorumlar veya REV-01; admin yetkileri ve rate limit.

### MOD-05 — Sonuçsuz aramadan kitap önermeye geçiş

- [ ] **P0 · Önerildi** (2026-12-13; kapalı beta)
- **Kullanıcı ihtiyacı:** Aradığım kitap katalogda yoksa ne yapacağımı bilmek ve onu birkaç adımda önermek.
- **Bugünkü durum:** Sonuçsuz aramada yalnız "Aramanı ya da türü değiştirmeyi dene" ve "Filtreleri temizle" var; öneri sayfasına bağlantı yok ([PRODUCT_REVIEW](PRODUCT_REVIEW.md) K1, canlıda görüldü).
- **Ekran/akış:** Katalogda sonuçsuz arama → "Aradığın kitap yok mu? Öner" → ziyaretçiyse giriş, sonra geri dönüş → öneri formu, başlık alanı arama metniyle dolu.
- **İlk kapsam:** Katalog aramasının sonuçsuz durumu; girişten öneri formuna dönüş; başlığın ön doldurulması.
- **İş kuralları:** Arama metni yalnız formun alanına taşınır; ölçüme ve loga girmez. Sonuçsuzluğun sebebi tür süzgeciyse "Filtreleri temizle" önce gelir, öneri bağlantısı yine görünür. Form gönderilmeden hiçbir şey kaydedilmez.
- **Kabul kriterleri:** Sonuçsuz aramada bağlantı görünür ve klavyeyle erişilir. Ziyaretçi girişten sonra başlığı dolu formu görür. Sonuç varken bağlantı gösterilmez.
- **Bağımlılıklar:** MOD-01 (önerinin akıbeti) olmadan da çalışır; birlikte anlamlıdır.

### MOD-06 — Hesabı askıya alma ve içeriklerini topluca gizleme

- [ ] **P0 · Önerildi** (2026-12-13; açık kayıt kapısı)
- **Kullanıcı ihtiyacı (yönetici):** Kötüye kullanan bir hesabı tek adımda durdurmak; yorumlarını ve incelemelerini tek tek silmek zorunda kalmamak.
- **Bugünkü durum:** Yönetici incelemeyi gizleyebiliyor, yorumu silebiliyor; hesaba dair bir işlem yok ([PRODUCT_REVIEW](PRODUCT_REVIEW.md) §4).
- **İlk kapsam:** Gerekçeli askıya alma ve geri alma; askıdaki hesabın oturumlarının sonlanması; içeriklerinin silinmeden gizlenmesi; audit kaydı.
- **İş kuralları:** Yönetici kendini askıya alamaz. Askı kalkınca içerik geri görünür. Askıdaki hesabın elindeki erişim belirtecinin ne zaman geçersizleşeceği REVIEW_FEEDBACK F06 ile birlikte kararlaştırılır.
- **Kabul kriterleri:** Askıdaki hesap giriş ve oturum yenileme yapamaz. İçerikleri liste, detay ve sayımlarda görünmez. İşlem audit'te aktör ve gerekçeyle durur. Yetkisiz kullanıcı askıya alamaz.
- **Bağımlılıklar:** MOD-04 (şikâyet kuyruğu); REVIEW_FEEDBACK F06 (yetki kaldırma ve mevcut token), F15 (audit kapsamı).

## 10. Arama, keşif ve öneriler

### DISC-01 — Katalog araması ve kullanılabilir filtreler

- [ ] **P1 · Önerildi**
- **İlk kapsam:** Başlık/yazar araması; tür, dil ve sayfa aralığı; Son eklenen, Başlık ve En yüksek ağırlıklı puan sıralamaları. Aktif filtre etiketleri ve tümünü temizle.
- **İş kuralları:** Sayfa aralığında sayfa sayısı bilinmeyen kayıtlar eşleşmiş sayılmaz. Yalnız yayınlanmış kayıtlar gösterilir. Filtre değişince sayfa sıfırlanır. Türkçe karakter ve büyük/küçük harf davranışı örneklerle tanımlanır.
- **Kabul kriterleri:** Paylaşılan URL aynı filtre durumunu açar. Hızlı arama değişimlerinde eski sonuçlar gelmez. Boş sonuçta filtre temizleme yolu vardır.
- **Bağımlılıklar:** Katalog metadata kalitesi, F10/F14. Arama motoru eklemek ön koşul değildir; önce mevcut sorgular ölçülür.

### DISC-02 — Benzer kitaplar

- [ ] **P1 · Önerildi**
- **İlk kapsam:** Detayda ortak türlere dayalı sınırlı liste; eşitlikte mevcut ağırlıklı puan ve kararlı ID sırası. Öneri gerekçesi: Örneğin “Bilim kurgu türünden”.
- **İş kuralları:** Mevcut kitap ve yayınlanmamış kayıtlar dışlanır. Yeterli benzer kayıt yoksa ilgisiz sonuçlarla doldurulmaz. Yazar benzerliği, katalog kimliği güvenilir olduğunda eklenir.
- **Kabul kriterleri:** Aynı veri için kararlı ve tekrarsız sonuçlar; her sonuç için açıklanabilir eşleşme. Kitap arşivlenince görünürlük kuralları uygulanır.
- **Bağımlılıklar:** Türler, CAT-01. AI veya embedding gerektirmez.

### DISC-03 — Tematik keşif bölümleri

- [ ] **P1 · Önerildi**
- **İlk kapsam:** Son eklenenler, Kısa kitaplar ve Az bilinen, beğenilenler. Her bölümün liste ekranı ve dahil edilme açıklaması.
- **İş kuralları:** Son eklenenler için öneri tarihi yerine yayınlanma/onay zamanı kullanılması önerilir. Kısa kitap eşiği açık gösterilir. Az bilinen bölümünde minimum oy, maksimum oy ve ağırlıklı puan eşiği tanımlanır; tek yüksek oy yeterli olmaz.
- **Kabul kriterleri:** Her bölümün ölçütü belgelenir ve sonuçlar buna uyar. Eşikler uygulama öncesinde örnek veriyle seçilir. Az veri varsa bölüm gizlenir veya dürüst boş durum gösterilir.
- **Bağımlılıklar:** Güvenilir metadata ve puan verisi. Eşikler bu belgede kesinleştirilmemiştir.

### DISC-04 — Tercihlere dayalı kişisel keşif

- [ ] **P2 · Önerildi**
- **İlk kapsam:** İsteğe bağlı favori tür seçimi; seçilen türler ve yüksek kişisel puanlardan türeyen basit öneriler; Neden önerildi açıklaması.
- **İş kuralları:** Okudum/Yarım bıraktım kayıtları varsayılan olarak dışlanır; öneri kuralı belgelenir. Veri yoksa genel keşif gösterilir. Kullanıcı tercihini değiştirebilir veya sıfırlayabilir.
- **Kabul kriterleri:** Yeni kullanıcı boş öneri ekranında kalmaz. Her sonuç anlaşılır gerekçeye sahiptir. Tercih değişimi sonucu etkiler; gizli profil verisi başka kullanıcılara açılmaz.
- **Bağımlılıklar:** LIB-01, kişisel puanlar, DISC-02–03. İlk sürüm dışında: benzer kullanıcı modeli ve AI önerileri.

### DISC-05 — Yazarın diğer kitapları

- [ ] **P1 · Kısmen** (2026-11-23; yazar sayfası Faz 19A ile canlıda 2026-12-02; katalogda yazar süzgeci ve detaydaki şerit yok)
- **Kullanıcı ihtiyacı:** Sevdiğim yazarın başka ne yazdığını görmek.
- **Ekran/akış:** Kitap detayında yazar adı bir bağlantı → katalog o yazarın kitaplarıyla açılır (süzgeç URL'de) → süzgeç etiketiyle kaldırılır.
- **İlk kapsam:** Katalogda yazar süzgeci; detayda "Yazarın diğer kitapları" şeridi (en çok birkaç kitap, "tümü" bağlantısı).
- **İş kuralları:** Yazar bugün eserde düz metin (`books.author`); eşleşme `search_fold` ile yapılır, büyük/küçük harf ve Türkçe harfler sorun olmaz (Faz 16b kuralı; `lower()`/`ILIKE` yok). Ortak yazarlı ve farklı yazılmış adlar ilk sürümde ayrı yazardır; yazar kimliği (ayrı tablo) ayrı karardır. Yayında olmayan kitaplar dışlanır.
- **Kabul kriterleri:** "orhan kemal" ile "Orhan Kemal" aynı listeyi verir. Paylaşılan URL aynı süzgeci açar. Sorgu 500 bin kitaplık deney verisinde ölçülür ve index kullanır (Faz 16c yöntemi).
- **Bağımlılıklar:** DISC-01; yazar kimliği gelirse DISC-02'nin "yazar benzerliği" de buna dayanır.

### DISC-06 — Edebiyatlara göre keşif

- [x] **P1 · Tamamlandı** (Faz 19B, [#144](https://github.com/mtgezgin/BookHub/issues/144); canlıda 2026-12-07: backend PR [#151](https://github.com/mtgezgin/BookHub/pull/151), arayüz PR [#168](https://github.com/mtgezgin/BookHub/pull/168); ilk kapsamdaki katalog edebiyat süzgeci yapılmadı)
- **Kullanıcı ihtiyacı:** Fransız, İngiliz, Türk, Rus edebiyatı gibi bir edebiyatın yazarlarını ve kitaplarını bir arada gezmek.
- **Ekran/akış:** Ana sayfa → Edebiyatlar → edebiyat sayfası (tanıtım, öne çıkan yazarlar, kitaplar) → yazar ya da kitap. Kitap ve yazar sayfalarından edebiyata bağlantı.
- **İlk kapsam:** Edebiyat kaydı (ad, kısa tanıtım, sayfa adresi); edebiyat sayfası; edebiyatlar listesi; katalogda edebiyat süzgeci. Edebiyatı yalnız admin tanımlar.
- **İş kuralları:** Edebiyat türden (genre) ayrı bir sınıflandırmadır. Yazara mı, kitaba mı bağlanacağı spec'in ana kararıdır: çoğu durumda yazara bağlamak yeter; iki dilde yazan ya da göç etmiş yazarlar için kitap düzeyinde ayrıca belirtme gerekebilir. Yayında olmayan kitaplar görünmez.
- **Kabul kriterleri:** Edebiyat sayfası yazarları ve kitapları kararlı sayfalamayla listeler. Paylaşılan adres aynı sayfayı açar. Sorgular 500 bin kitaplık deney verisinde ölçülür ve index kullanır (Faz 16c yöntemi).
- **Bağımlılıklar:** CAT-05.

## 11. Profil, görünürlük ve sosyal akış

### SOC-01 — Profil sayfası ve kişisel ana sayfa

- [ ] **P1 · Önerildi**
- **İlk kapsam:** Görünen ad, kısa biyografi, izin verilen kitaplık ve incelemeler. Kullanıcının kendi ana sayfasında Şu an okuyorum ve hızlı ilerleme güncelleme alanı.
- **İş kuralları:** E-posta profil bilgisi olarak yayınlanmaz. Sahip görünümü ile ziyaretçi görünümü ayrıdır. İlk sürümde avatar yükleme zorunlu değildir.
- **Kabul kriterleri:** Sahip ve ziyaretçi yalnız izin verilen alanları görür. Okunan kitap yoksa kitap seçmeye yönlendirme bulunur.
- **Bağımlılıklar:** ACC-03, LIB-01, READ-01, SOC-02. Kişisel ana sayfa, herkese açık profil hazır olmadan teslim edilebilir.

### SOC-02 — Kitaplık görünürlüğü

- [ ] **P0 varsayılan gizlilik · Tamamlandı (Faz 15, canlıda 2026-10-25) / P1 paylaşım · Önerildi**
- **İlk kapsam:** Kitaplık için Özel/Herkese açık seçimi; varsayılan Özel. İncelemeler yayınlama eylemiyle herkese açılır; kitaplığın gizli olması incelemeyi otomatik gizlemez ve bu fark açıklanır.
- **İş kuralları:** Kontrol yalnız UI'da değil backend'de uygulanır. Gizli kitaplık sayıları, okuma tarihleri ve ilerleme verileri de korunur. Admin erişimi gerekiyorsa açık yetki ve amaçla sınırlanır.
- **Kabul kriterleri:** Özel kitaplığa doğrudan API çağrısı veri döndürmez. Gizliye alınan kitaplık önbellek ve sosyal gösterimlerde görünmez. Kullanıcı hangi alanın paylaşıldığını önizleyebilir.
- **Bağımlılık:** LIB-01. Sosyal akış yayınlanmadan önce tamamlanır.

### SOC-03 — Kullanıcı takip etme ve faaliyet akışı

- [ ] **P2 · Önerildi**
- **İlk kapsam:** Takip et/bırak; takip edilenlerin açık incelemeleri ve izin verdikleri kitap bitirme olayları; tarih sıralı sayfalama.
- **İş kuralları:** Kişi kendini takip edemez; ilişki tekildir. Okuma paylaşımı ayrıca isteğe bağlıdır. Gizli kitaplık faaliyeti yayınlanmaz. Gizlilik değişimi veya içerik silinmesi eski faaliyetlerin görünürlüğüne yansır.
- **Kabul kriterleri:** Tek olay tekrar tekrar görünmez. Takip bırakma sonrası kişinin akışı artık dahil edilmez. Gizli faaliyet veri, sayaç veya önizleme üzerinden sızmaz.
- **Bağımlılıklar:** SOC-01–02, REV-01, READ-02; sosyal yayına çıkmadan engelleme/kötüye kullanım politikası da belirlenir.
- **İlk sürüm dışında:** Mesajlaşma, algoritmik akış, gruplar ve okuma kulüpleri.

### SOC-04 — Kitap bağlantısı önizlemesi

- [ ] **P1 · Önerildi** (2026-11-23)
- **Kullanıcı ihtiyacı:** Bir kitabın bağlantısını mesajla attığımda karşı taraf kapağı ve başlığı görsün.
- **Ekran/akış:** Kullanıcı `/books/{id}` adresini paylaşır → mesajlaşma uygulaması sayfayı okur → kapak, başlık, yazar ve kısa açıklama kartı.
- **İlk kapsam:** Kitap sayfaları için Open Graph ve Twitter kartı etiketleri (`og:title`, `og:description`, `og:image`, `og:url`); diğer sayfalarda bugünkü genel açıklama.
- **İş kuralları:** Site tek sayfa uygulaması: bugün her adres aynı `index.html`'i döner ve önizleme okuyucuları JavaScript çalıştırmaz, bu yüzden etiketler sunucuda üretilmeli. Tasarım araştırılır; sınırlar: API private ve iki servis sınırı (yeni servis yok), kitap verisi HTML'e **kaçışlanarak** yazılır (kullanıcı önerisinden gelen metin XSS taşıyabilir), yalnız yayındaki kitaplar, CSP gevşetilmez, kişisel veri (kendi puanı, kitaplık durumu) etikete girmez.
- **Kabul kriterleri:** Yayındaki bir kitabın bağlantısı bir önizleme denetleyicisinde kapak ve başlıkla görünür. Yayında olmayan ya da olmayan kitap genel önizleme verir, varlığını sızdırmaz. `<script>` içeren bir başlık sayfada metin olarak kalır (test).
- **Bağımlılıklar:** CAT-01. Kapak adresleri F37 (#104) kuralına uyar.

## 12. Hesap erişimi ve oturum kontrolü

### ACC-01 — E-posta doğrulama

- [ ] **P0 — genel kullanıma açılmadan önce · Önerildi**
- **İlk kapsam:** Kayıt sonrası doğrulama e-postası, tek kullanımlık süreli bağlantı, yeniden gönderme, başarı/süre doldu ekranları.
- **İş kuralları:** Token özeti saklanır; yeniden gönderim kotası vardır. Önerilen kural: doğrulanmamış hesap kişisel kitaplığını kullanabilir, herkese açık katkı için doğrulama gerekir. Mevcut hesaplara geçiş davranışı açıkça planlanır.
- **Kabul kriterleri:** Süresi geçmiş/kullanılmış bağlantı reddedilir. Tekrarlı gönderim sınırlandırılır. E-posta servisi hatası hesap oluşturuldu bilgisini kaybettirmez ve yeniden deneme yolu sunulur.
- **Bağımlılıklar:** E-posta gönderim altyapısı ve teslimat takibi; sağlayıcı ayrıca seçilir.

### ACC-02 — Parola sıfırlama ve değiştirme

- [ ] **P0 — genel kullanıma açılmadan önce · Önerildi**
- **İlk kapsam:** Parolamı unuttum; süreli tek kullanımlık bağlantı; yeni parola; girişli kullanıcı için mevcut parolayla değiştirme.
- **İş kuralları:** Sıfırlama talebi hesabın varlığını ifşa etmez. Token özeti saklanır ve kullanım parola değişikliğiyle atomik olur. Parola sıfırlama sonrası bütün oturum ailelerinin iptali önerilir; mevcut access token'ların ne kadar yaşayacağı F06 politikasıyla uyumlu olmalıdır.
- **Kabul kriterleri:** Aynı bağlantı ikinci kez kullanılamaz. Başarılı sıfırlama sonrası eski parola ve iptal edilmiş refresh oturumları kullanılamaz. İşlem yarıda kalırsa tutarsız parola/token durumu oluşmaz.
- **Bağımlılıklar:** ACC-01 e-posta altyapısı; oturum iptalinin güvenilir olması.

### ACC-03 — Profil ve hesap ayarları

- [ ] **P0 temel profil / P1 genişletme · Önerildi**
- **İlk kapsam:** Görünen adı düzenleme; profil görünürlüğü ve ileride biyografi. Hesap e-postası görünür ama ilk sürümde değiştirilemeyebilir.
- **İş kuralları:** Rol istemciden değiştirilemez. E-posta değiştirme eklenirse yeni adres doğrulanmadan geçiş tamamlanmaz ve hassas işlem için yeniden doğrulama gerekir.
- **Kabul kriterleri:** Güncellenen ad ilgili ekranlarda tutarlıdır. Yetkisiz alan gönderimi rol değiştiremez. E-posta değişikliği ilk kapsam dışında kalıyorsa UI bunu vaat etmez.
- **Bağımlılıklar:** Mevcut hesap sistemi; görünürlük için SOC-02.

### ACC-04 — Aktif oturumları görme ve sonlandırma

- [ ] **P1; F01–F03 ön koşul · Önerildi**
- **İlk kapsam:** Oturum başlangıcı, son etkinlik ve yaklaşık tarayıcı/cihaz etiketi; Bu oturum işareti; tek oturumu veya diğerlerini kapatma.
- **İş kuralları:** Liste yalnız sahibine açıktır; token değerleri gösterilmez. User-Agent kesin cihaz kimliği veya güven kanıtı olarak kullanılmaz. Access token iptal gecikmesi varsa kullanıcıya doğru anlatılır.
- **Kabul kriterleri:** Seçilen ailenin refresh işlemi reddedilir; diğer aileler korunur. Başka kullanıcının aile ID'siyle sonlandırma yapılamaz. Diğerlerini kapat mevcut oturumu korur.
- **Bağımlılıklar:** Mevcut refresh aileleri, F01–F03/F06 kararları. Yaklaşık konum gösterimi ilk sürüm dışında.

### ACC-05 — Google ile giriş

- [ ] **P1 · Önerildi** (kullanıcı talebi, 2026-11-17) · **Ön koşul: özel alan adı** (aşağıda)
- **Kullanıcı ihtiyacı:** Yeni bir parola belirlemeden, var olan Google hesabımla kayıt olmak ve giriş yapmak.
- **Ekran/akış:** Giriş ya da kayıt ekranı → Google ile devam et → Google'ın onay ekranı → BookHub'a dönüş, oturum açık. İlk girişte hesap oluşur; görünen ad Google'dan gelir.
- **İlk kapsam:** Yalnız Google ve yalnız kimlik bilgisi (`openid`, `email`, `profile`). Giriş, ilk girişte hesap açma, hesap ayarlarında Google bağlantısını görme. E-posta ve parolayla giriş olduğu gibi kalır.
- **İş kuralları:**
  - Hesap, Google'ın değişmeyen kullanıcı kimliğiyle (`sub`) eşlenir; e-posta eşleme anahtarı değildir.
  - Google'ın doğrulanmış saymadığı e-posta kabul edilmez.
  - Aynı e-postayla parolalı bir hesap varsa kendiliğinden birleştirilmez: kullanıcı önce parolasıyla girer, bağlantıyı hesap ayarlarından kurar. Neden: e-posta doğrulaması (ACC-01) yokken başkasının e-postasıyla önceden açılmış bir hesap, gerçek sahibinin Google girişiyle ele geçirilebilirdi. ACC-01 geldiğinde bu kural yeniden değerlendirilir.
  - Yalnız Google'la açılmış hesabın parolası yoktur; parola belirlemek ayrı ve yeniden kimlik doğrulaması isteyen bir adımdır.
  - Oturum, bugünkü oturum düzeninin aynısıdır (refresh çerezi, aileler, çıkış). Google'ın erişim anahtarları saklanmaz.
- **Kabul kriterleri:** Yeni kullanıcı Google ile girince hesabı oluşur; ikinci girişte aynı hesaba döner, ikinci hesap oluşmaz. Aynı e-postalı parolalı hesap varken Google girişi o hesaba erişim vermez ve kullanıcıya ne yapacağı söylenir. Onayı iptal eden ya da hata alan kullanıcı giriş ekranına anlaşılır bir mesajla döner. `state` değeri eşleşmeyen dönüş reddedilir (başkasının hesabıyla oturum açtırılamaz). Girişten sonra kullanıcı başladığı sayfaya döner (UX-01). Hesap silme (DATA-02) Google bağlantısını da siler.
- **Bağımlılıklar:** Özel alan adı (ön koşul); mevcut oturum sistemi; ACC-03 (hesap ayarları); DATA-02. Gizlilik politikası ve kullanım koşulları sayfaları: Google'ın marka doğrulaması bunları ve alan adı sahipliğini ister; doğrulama yapılmazsa onay ekranında uygulama adı yerine alan adı görünür. Yalnız temel kapsamlar istendiği için Google'ın uygulama doğrulaması zorunlu değildir.
- **İlk sürüm dışında:** Facebook ve X ile giriş (her birinin ayrı uygulama incelemesi var; `code.run` adresiyle davranışları kontrol edilmedi), Google One Tap, profil fotoğrafı, birden çok Google hesabını tek hesaba bağlama.
- **Ön koşul — özel alan adı** (teknik iş; kullanıcıyla birlikte yapılacak):
  - **Neden:** Canlı adres `*.code.run`, Public Suffix List'te Northflank'ın joker kuralıyla yer alıyor; adresin kendisi "public suffix" sayıldığı için altında kayıt edilebilir alan adı yok. Google, dönüş adresinde kayıt edilebilir alan adı ister ve bu adresi reddeder ("must use a domain that is a valid top private domain"). 2026-11-17'de liste indirilip algoritma çalıştırılarak doğrulandı; aynı adres biçimiyle yaşanmış bir örnek var. Kendi Google Cloud Console'umuzda denenmedi.
  - **Adımlar:**
    1. Alan adını seç ve satın al (kullanıcı).
    2. Northflank'ta alan adını doğrula ve `web` servisine bağla: DNS'e TXT ve CNAME kaydı; kök alan adı için CNAME düzleştirme gerekir. TLS sertifikası kendiliğinden gelir; ücretsiz planda var.
    3. Repoda canlı adresi güncelle: `uptime.yml` (`BASE_URL`), README, DEPLOYMENT, STATUS. Eski `code.run` adresinin yeni adrese yönlendirilip yönlendirilmeyeceği karara bağlanır.
    4. Etkisi: oturum çerezi host'a bağlı olduğundan herkes bir kez yeniden giriş yapar. CSRF koruması ve CSP aynı origin'e göre çalıştığından ayar değişikliği beklenmez; yayından sonra doğrulanır.
    5. Google tarafı (kullanıcı): Search Console'da alan adı sahipliği; Google Cloud'da onay ekranı, yetkili alan adı, OAuth istemcisi ve dönüş adresi. İstemci sırrı doğrudan Northflank'a girilir, asistana verilmez.
  - **Yan faydası:** ACC-01 ve ACC-02'nin e-posta gönderimi de kendi alan adını ister (gönderen doğrulaması DNS kaydıyla yapılır; `code.run`'ın DNS'i bizde değil).

## 13. Veri sahipliği ve taşınabilirlik

### DATA-01 — Kişisel kitaplığı dışa aktarma

- [ ] **P1 · Önerildi**
- **İlk kapsam:** CSV veya JSON olarak kitaplık, okuma durumu/tarihleri, kişisel puan ve kendi incelemeleri. Format sürümü ve dışa aktarım zamanı.
- **İş kuralları:** Yalnız kullanıcının verisi çıkarılır. CSV kullanılıyorsa formül enjeksiyonuna karşı hücreler güvenli üretilir. UTF-8 ve kararlı alan adları kullanılır; token/e-posta gibi gereksiz hesap verisi eklenmez.
- **Kabul kriterleri:** Türkçe karakter, satır sonu ve tırnak içeren içerik bozulmaz. Gizli kitaplık sahibine aktarılabilir; başkasına aktarılamaz. Çıktıdaki kayıt sayısı kapsamla eşleşir.
- **Bağımlılıklar:** LIB/READ/REV alan modelleri. CSV içe aktarma ayrı P2 işidir: [DATA-03](#data-03--başka-sitelerden-içe-aktarma).

### DATA-02 — Hesap silme ve bağlı verilerin akıbeti

- [ ] **P0 — genel kullanıma açılmadan önce · Önerildi**
- **İlk kapsam:** Etkileri gösteren hesap silme ekranı, yakın zamanda kimlik doğrulama, açık onay, işlem sonucu.
- **Karara bağlanacak veri politikası:** Özel kitaplık/okuma kayıtlarının silinmesi; kamusal yorum/incelemelerin silinmesi veya anonimleştirilmesi; puanların kaldırılması; önerilen katalog kayıtlarının korunması; audit saklama kapsamı. Bu belge hukuki saklama süresi belirlemez.
- **İş kuralları:** Oturumlar iptal edilir. Puan kaldırılıyorsa kitap istatistikleri güncellenir. İlişkili kayıtlar üzerinde kısmi silme hatası oluşmaması ve işlemin tekrar denenebilmesi tasarlanır.
- **Kabul kriterleri:** Eski hesap erişim sağlayamaz; özel kayıtlar erişilemez. Kamusal içerik seçilen politikaya uyar. Puan özetleri tutarlıdır; başka kullanıcı veya ortak katalog verisi yanlışlıkla silinmez.
- **Bağımlılıklar:** F01/F06, veri ilişkilerinin envanteri; sonradan eklenen her özellik silme politikasına dahil edilir.

### DATA-03 — Başka sitelerden içe aktarma

- [ ] **P2 · Önerildi** (2026-11-23; önce § 18'de ertelenmişti)
- **Kullanıcı ihtiyacı:** Yıllardır başka bir sitede tuttuğum kitaplığımı yeniden girmeden getirmek.
- **Ekran/akış:** Hesap → İçe aktar → CSV dosyası yükle → eşleşme önizlemesi (bulundu / bulunamadı / emin değil) → onayla → özet.
- **İlk kapsam:** Yaygın bir kitap sitesinin dışa aktarma CSV'si ve DATA-01'in kendi biçimi; kitaplık durumu, okuma tarihleri ve kişisel puan. Eşleşme önce ISBN, sonra başlık + yazar (`search_fold`).
- **İş kuralları:** Önizlemesiz yazım yok; kullanıcı onaylamadan hiçbir kayıt oluşmaz. Eşleşmeyen kitap kataloğa kendiliğinden eklenmez (isteğe bağlı olarak öneri akışına gider; MOD kuralları). Var olan kayıt sessizce ezilmez. Dosya boyutu ve satır sayısı sınırlı; dosya diske ve loga yazılmaz; işlem hız sınırlı. Aynı dosyayı iki kez yüklemek kopya üretmez.
- **Kabul kriterleri:** Türkçe karakterli ve tırnaklı satırlar doğru okunur. Hatalı satır bütün işlemi düşürmez, raporda görünür. Özetteki sayılar yazılanlarla aynıdır.
- **Bağımlılıklar:** READ-02 (tarihler), CAT-03 (ISBN ile eşleşme kalitesi), DATA-01. Gerçek kullanıcıya açılma kararıyla değerlendirilir.

## 14. Bildirimler ve ortak kullanıcı deneyimi

### NOTIF-01 — Öneri ve bildirim sonuçları için uygulama içi gelen kutusu

- [ ] **P1 · Önerildi**
- **İlk kapsam:** Öneri onaylandı/reddedildi ve bilgi düzeltme talebi sonuçlandı bildirimleri; okunmamış sayısı; okundu işareti; ilgili kayda bağlantı.
- **İş kuralları:** Bildirim başarılı karardan sonra oluşur; tekrar işleme aynı olayı çoğaltmaz. Yetki kontrolü hedef ekranda da uygulanır. Şikâyetçi kimliği veya özel moderasyon notu gösterilmez.
- **Kabul kriterleri:** Başarısız moderasyon işlemi başarı bildirimi üretmez. Aynı karar tek bildirim oluşturur. Bildirimi okundu yapmak diğer kullanıcının verisini etkilemez.
- **Bağımlılıklar:** MOD-01–03. İlk sürüm dışında: push ve pazarlama e-postaları. MOD-01 bildirim olmadan da kullanılabilir olmalı.

### NOTIF-02 — E-postayla bildirim

- [ ] **P2 · Önerildi** (2026-12-08)
- **Kullanıcı ihtiyacı:** Siteye girmeden, önerimin sonucunu ya da beni ilgilendiren bir gelişmeyi öğrenmek.
- **İlk kapsam:** NOTIF-01'deki olayların e-posta karşılığı; hesap ayarlarında tür bazında aç/kapat; her e-postada tek tıkla abonelikten çıkma.
- **İş kuralları:** Varsayılan kapalı (açık rıza). Yalnız doğrulanmış adrese gönderilir. E-postada spoiler ve başka kullanıcının kişisel verisi yer almaz. Gönderim kotası uygulanır.
- **Kabul kriterleri:** Kapatılan tür gönderilmez. Abonelikten çıkma oturum açmadan çalışır. Aynı olay için ikinci e-posta gitmez.
- **Bağımlılıklar:** NOTIF-01, ACC-01 (doğrulanmış adres), ACC-03; bir e-posta sağlayıcısı ve gönderen alan adı (özel alan adı).

### UX-01 — İşlem durumu ve giriş sonrası devam etme

- [ ] **P0 · Önerildi**
- **İlk kapsam:** Yükleniyor, boş, hata, başarılı durumları; yeniden dene; işlem sırasında tekrar gönderim koruması; giriş sonrası başlatılan akışa dönüş.
- **İş kuralları:** Dönüş adresi uygulama içi güvenli rotayla sınırlıdır. Başarılı işlem sonrası mesajın süresi ve konumu tutarlıdır. Yeniden deneme kullanıcı metnini kaybettirmez.
- **Kabul kriterleri:** Anonim kullanıcı kitaplığa eklemek için giriş yaptığında aynı kitaba döner ve niyetini tamamlayabilir. Ağ hatası formu temizlemez. Eski istek yeni ekrana veri yazamaz.
- **Bağımlılıklar:** F10/F11/F14; her P0 akışının teslimatına dahildir.

### UX-02 — Mobil ve erişilebilir ortak bileşenler

- [ ] **P0 · Önerildi**
- **İlk kapsam:** Dar ekranda navigasyon, filtreler, kartlar ve form düzeni; anlamlı etiketler; klavye odağı; seçili durum ve işlem sonucunun erişilebilir bildirimi.
- **Kabul kriterleri:** 320/360/390 px genişliklerde yatay taşma yoktur. Temel akışlar klavyeyle tamamlanır. Dialog kapanınca odak başlatan kontrole döner. Puan, raf durumu ve hata yalnız renkle anlatılmaz.
- **Bağımlılık:** F13. Ayrı bir son rötuş olarak ertelenmez; her yeni ekranın kabul koşuludur.

### UX-03 — Telefona kurulabilir site (PWA, ilk adım)

- [ ] **P2 · Önerildi** (2026-11-23)
- **Kullanıcı ihtiyacı:** Kitabın yanında telefondan sayfa numarasını hızlıca girmek.
- **Ekran/akış:** Telefonda tarayıcının "Ana ekrana ekle"si → BookHub simgesiyle tam ekran açılır → kitaplığım / şu an okuduklarım.
- **İlk kapsam:** Web uygulaması bildirimi (manifest: ad, simgeler, renk, başlangıç adresi), kurulabilirlik. Çevrimdışı çalışma ilk adımda **yok**.
- **İş kuralları:** Bir service worker eklenirse API yanıtlarını önbelleğe almaz (kişisel veri; çıkışta temizlik Faz 16d'de istemci tarafında) ve yeni sürüm yayınlanınca eski kodu sunmaya devam etmez. CSP'nin `default-src 'self'`'i aynı kökenden manifest ve worker'a zaten izin verir; gevşetilmez.
- **Kabul kriterleri:** Android Chrome'da kurulabilir. Kurulu uygulamada giriş, çıkış ve yenileme çerezi akışı tarayıcıdakiyle aynı çalışır. Yeni yayından sonra kurulu uygulama yeni sürümü açar.
- **Bağımlılıklar:** UX-02 (mobil düzen), SOC-01'in hızlı ilerleme alanı.

### UX-04 — Hakkında, iletişim ve geri bildirim

- [ ] **P0 · Önerildi** (2026-12-13; kapalı beta)
- **Kullanıcı ihtiyacı:** Siteyi kimin, neden yaptığını bilmek; bir sorunu ya da isteği iletebilmek; verimi sildirmek için nereye yazacağımı bilmek.
- **Bugünkü durum:** Sitede alt bilgi, hakkında sayfası ve iletişim yolu yok ([PRODUCT_REVIEW](PRODUCT_REVIEW.md) K3, canlıda görüldü).
- **Ekran/akış:** Her sayfanın altında alt bilgi: Hakkında, İletişim / geri bildirim, kaynak kod, sürüm; LEGAL-01 gelince Gizlilik ve Koşullar.
- **İlk kapsam:** Alt bilgi ve kısa bir "Hakkında" sayfası; bir geri bildirim yolu (iletişim adresi ya da GitHub'da issue bağlantısı; seçim kullanıcıda).
- **İş kuralları:** Kişisel e-posta adresi sayfaya yazılmaz; projeye ayrılmış bir adres kullanılır (özel alan adıyla gelir). Hakkında sayfası canlıda olmayan özelliği anlatmaz.
- **Kabul kriterleri:** Alt bilgi her sayfada görünür, 320 px'te taşmaz, bağlantıları klavyeyle erişilir. Kayıt ekranından iletişim yoluna ulaşılır.
- **Bağımlılıklar:** LEGAL-01 (gizlilik ve koşullar), DATA-02 (silme talebinin yolu).

## 14a. Görünürlük, ölçüm ve yasal sayfalar

Bu bölüm 2026-12-08'de eklendi; sonraki bölümlerin numarası değişmesin diye "14a".

### VIS-01 — Arama motoru görünürlüğü

- [ ] **P1 · Önerildi** (2026-12-08)
- **Kullanıcı ihtiyacı:** Bir kitabı ya da yazarı arama motorunda aradığımda BookHub sayfasını bulabilmek.
- **Bugünkü durum (canlıda doğrulandı, 2026-12-07):** `/robots.txt`, `/sitemap.xml` ve olmayan adresler 200 ile aynı `index.html`'i dönüyor; her sayfa sunucudan "BookHub" başlığıyla çıkıyor.
- **İlk kapsam:** `robots.txt`; yayındaki kitap, yazar ve edebiyat sayfalarını listeleyen `sitemap.xml`; bu sayfalar için sunucuda üretilen başlık, açıklama ve kanonik adres; olmayan adreste 404 durum kodu.
- **İş kuralları:** Etiketleri sunucuda üretme mekanizması SOC-04 ile ortaktır; iki madde birlikte tasarlanır. Sınırlar aynı: yeni servis yok, veri HTML'e kaçışlanarak yazılır, yalnız yayındaki kayıtlar, CSP gevşetilmez, kişisel veri etikete girmez. Oturum gerektiren sayfalar (kitaplık, hesap, yönetim) dizine kapalıdır. Kanonik adres özel alan adına göre yazılır; alan adı kararı bu işten önce verilir.
- **Kabul kriterleri:** Sitemap yalnız yayındaki kayıtları içerir ve arşivlenen kitap çıkar. Kitap sayfasının sunucu yanıtında kitaba özgü başlık var. Olmayan kitap ve olmayan adres 404 döner (tek sayfa uygulaması yine "bulunamadı" ekranını çizer). Sitemap sorgusu 500 bin kitapta ölçülür (Faz 16c yöntemi).
- **Bağımlılıklar:** SOC-04 (ortak mekanizma), özel alan adı kararı, VIS-02 (adres biçimi değişecekse önce o).

### VIS-02 — Kalıcı kitap adresi

- [ ] **P2 · Önerildi** (2026-12-08)
- **Kullanıcı ihtiyacı:** Paylaştığım bağlantının ne olduğu adresinden anlaşılsın.
- **Bugünkü durum:** Kitap adresi kimlikle (`/books/54`); `slug` veride var, yazar ve edebiyat sayfaları slug kullanıyor.
- **İlk kapsam:** Kitap sayfası slug'lı adreste; eski kimlikli adres yenisine yönlendirir.
- **İş kuralları:** Eski bağlantılar kırılmaz. Başlık değişince eski slug'ın akıbeti (yönlendirme mi, kimlik + slug birleşik adres mi) spec'in ana kararıdır. Slug benzersizliği veritabanında zorlanır.
- **Kabul kriterleri:** Kimlikli eski adres aynı kitabı açar. Aynı başlıklı iki kitap farklı adres alır. Canlı kontrol senaryoları ve paylaşılmış bağlantılar çalışmaya devam eder.
- **Bağımlılıklar:** CAT-02. VIS-01 ve SOC-04'ten önce yapılırsa kanonik adres bir kez yazılır.

### VIS-03 — Kayıt olmadan deneme

- [ ] **P1 · Önerildi** (2026-12-08)
- **Kullanıcı ihtiyacı:** Hesap açmadan önce kitaplık ve okuma takibinin nasıl çalıştığını görmek.
- **Bugünkü durum:** Ürün döngüsünün "kitaplığına ekle → oku → değerlendir" kısmı yalnız kayıtlı kullanıcıya görünüyor.
- **İlk kapsam:** Seçenekler spec'te karşılaştırılır: (a) herkese açık, salt okunur örnek kitaplık ve okuma özeti sayfası; (b) tarayıcıda kalan misafir kipi; (c) paylaşılan demo hesabı.
- **İş kuralları:** Paylaşılan ve yazılabilen bir hesap moderasyon ve kötüye kullanım yükü getirir; önerilen başlangıç (a). Örnek veri gerçek bir kullanıcının verisi değildir. Deneme, kayıt akışının güvenlik kurallarını (rate limit, CSRF) gevşetmez.
- **Kabul kriterleri:** Ziyaretçi oturum açmadan dolu bir kitaplık ve okuma ilerlemesi örneği görür. Örnek sayfadan kayıt ekranına tek adımda geçilir. Örnek veri ziyaretçi tarafından değiştirilemez.
- **Bağımlılıklar:** LIB-02, READ-01; STATS-01 ve SOC-01 canlıya çıkınca örnek onları da gösterir.

### VIS-04 — Ziyaretçiye ürünün değerini anlatan karşılama

- [ ] **P1 · Önerildi** (2026-12-13)
- **Kullanıcı ihtiyacı:** Siteye ilk geldiğimde kayıt olursam ne kazanacağımı anlamak.
- **Bugünkü durum:** Ana sayfanın alt başlığı "Klasiklerden bilim kurguya; okurların puanları ve yorumlarıyla."; kitaplık, okuma takibi ve yıllık özet anlatılmıyor ([PRODUCT_REVIEW](PRODUCT_REVIEW.md) K2).
- **Ekran/akış:** Ziyaretçi ana sayfasında başlığın altında bir cümle (kitaplık, okuma takibi, yıllık özet) ve "Kayıt ol" çağrısı. Girişli okur bunu görmez.
- **İlk kapsam:** Metin ve çağrı; tanıtım sayfası ya da görsel yok.
- **İş kuralları:** Metin canlıda olanı anlatır, olmayanı vaat etmez.
- **Kabul kriterleri:** Ziyaretçi ana sayfasında kitaplık ve okuma takibi tek cümlede geçer; çağrı kayıt ekranına gider; girişli okurda görünmez; axe temiz.
- **Bağımlılıklar:** VIS-03 (kayıt olmadan deneme) gelince çağrının yanına "örneğe bak" eklenebilir.

### MEAS-01 — Ürün ölçümü

- [ ] **P1 · Önerildi** (2026-12-08; gerçek kullanıcıya açılmadan önce)
- **İhtiyaç:** § 17'deki ölçülerin (ilk ekleme oranı, okuma takibine dönüş, başlatma → bitirme) bugün hiçbiri sayılmıyor; ürün kararları kullanım verisi olmadan veriliyor.
- **İlk kapsam:** § 17 tablosundaki ölçüler için sayımlar. Önce var olan tablolardan (kitaplık, okuma, inceleme kayıtları) sorguyla çıkarılabilenler; ancak ondan sonra, eksik kalanlar için olay kaydı.
- **İş kuralları:** Kitap adı, inceleme metni ve e-posta ölçüme girmez (§ 17). Üçüncü taraf izleyici ve çerez yok; CSP gevşetilmez. Ölçülen her şey gizlilik sayfasında yazılır (LEGAL-01). Hata izleme ayrı bir iştir (ROADMAP, teknik hat).
- **Kabul kriterleri:** § 17'deki her ölçünün tanımı, sorgusu ve ilk değeri belgelenir. Ölçüm kapatılınca uygulama aynen çalışır.
- **Bağımlılıklar:** LEGAL-01; telemetri altyapısı ([#96](https://github.com/mtgezgin/BookHub/issues/96)) teknik metrikler içindir, ürün ölçüsünün yerini tutmaz.

### LEGAL-01 — Gizlilik ve kullanım koşulları sayfaları

- [ ] **P0 · Önerildi** (2026-12-08; gerçek kullanıcıya açılma kapısı)
- **Kullanıcı ihtiyacı:** Hangi verimin neden tutulduğunu, kimin gördüğünü ve nasıl sildireceğimi bilmek.
- **İlk kapsam:** Gizlilik (KVKK aydınlatma) sayfası ve kullanım koşulları sayfası; kayıt ekranından ve alt bilgiden bağlantı; kayıt sırasında kabul.
- **İş kuralları:** Sayfalar gerçekte yapılanı anlatır: tutulan veri, saklama süresi, yedekler, kullanılan altyapı sağlayıcıları, silme yolu (DATA-02). Metnin hukuki yeterliliği asistanın doğrulayabileceği bir şey değildir; yayından önce kullanıcı (gerekirse bir hukukçu) onaylar. Bugünkü demo uyarısı gerçek kullanıcıya açılana kadar kalır.
- **Kabul kriterleri:** Kayıt ekranından iki sayfaya ulaşılır. Sayfalardaki her veri türü koddaki bir tabloya karşılık gelir; yeni veri türü ekleyen faz sayfayı da günceller.
- **Bağımlılıklar:** DATA-02 (silme yolu), MEAS-01 (ne ölçüldüğü). ACC-05'in ön koşullarından biridir.

## 15. Teslimat paketleri

> Sıra (17 Ekim 2026, [ROADMAP](ROADMAP.md)): Paket A = Faz 15 (şimdi) · CAT-02 baskılar = Faz 16 ·
> Paket B = Faz 17 · Paket C = Faz 18 · D ve E daha sonra.

### Paket A — Kişisel kitaplığın ilk kullanılabilir sürümü

**Çıktı:** Kullanıcı kitap bulur, kitaplığına ekler ve kendi listesini yönetir.

- LIB-01, LIB-02, CAT-01'in katalog/kitaplık bölümü.
- CAT-02 kimlik kararı; tam baskı sistemi bu pakette zorunlu değil.
- SOC-02 özel kitaplık varsayılanı; UX-01–02.
- Teknik ön koşul: [inceleme belgesindeki](REVIEW_FEEDBACK.md) oturum ve veri doğruluğu bulgularının ilgili akışları etkilememesi.

### Paket B — Okuma takibi ve değerlendirme

**Çıktı:** Kullanıcı okumaya başlar, ilerlemesini kaydeder, bitirir ve değerlendirme yazar.

- READ-01–02, REV-01–02, CAT-01'in değerlendirme bölümü.
- Mevcut yorum/inceleme ayrımı ve silme kuralları karara bağlanır.
- Geniş kullanıma açılış öncesinde MOD-04 koruması tamamlanır.

### Paket C — Katkı döngüsü ve hesap sahipliği

**Çıktı:** Kullanıcı önerisinin sonucunu görür; hesabını kurtarabilir, düzenleyebilir ve silebilir.

- MOD-01–02, ACC-01–03, DATA-02.
- Bunların tamamlanması genel kullanıma açılma kapısıdır; yalnız geliştirme sıralamasında C yazması güvenlik/hak sahipliği özelliklerini erteleme gerekçesi değildir.
- NOTIF-01, MOD-03, ACC-04 ve DATA-01 takip eden küçük teslimatlar olabilir.
- Gerçek kullanıcıya açılma kararıyla birlikte değerlendirilir (2026-11-23): CAT-04, DATA-03, UX-03.
- Genel kullanıma açılma kapısına eklendi (2026-12-08): LEGAL-01, MEAS-01; hata izleme (ROADMAP, teknik hat).

### Paket D — Keşif ve okuma özeti

**Çıktı:** Kullanıcı uygun yeni kitap bulur ve geçmiş okumalarını anlamlandırır.

- DISC-01–03, STATS-01, READ-03, REV-03.
- 2026-11-23 eklenenler: SOC-01'in kişisel ana sayfa yarısı ("Şu an okuyorum" ve hızlı ilerleme),
  DISC-05, SOC-04, READ-04. Sıra: Faz 17'nin hemen ardından ([ROADMAP](ROADMAP.md)).
- 2026-11-27 eklenenler: REV-04, CAT-05, DISC-06; üçü de öne alındı ([ROADMAP](ROADMAP.md)).
- 2026-12-01 eklenen: REV-05 (REV-04'ün devamı); spec onaylandı, 19A'dan sonra başlar.
- Metadata ve kullanıcı verisi yeterliliği doğrulanır.

### Paket E — Sosyal ve kişiselleştirilmiş deneyim

**Çıktı:** İsteğe bağlı paylaşım ve açıklanabilir kişisel öneriler.

- SOC-01–03'ün kamusal bölümleri, DISC-04, STATS-02, LIB-03, CAT-03.
- Ön koşul: Gizlilik, moderasyon ve hesap silmenin bütün yeni veri türlerini kapsaması.

## 16. Veri modeli ve tasarım sınırları

Bu tablo önerilen kavramsal ayrımdır; migration veya zorunlu tablo adı değildir.

| Kavram | Sorumluluk | Karıştırılmaması gereken |
|---|---|---|
| Katalog eseri | Ortak kitap kimliği | Belirli dil/baskının sayfa sayısı |
| Baskı | ISBN, dil, yayınevi, kapak, sayfa | Kullanıcının okuma ilerlemesi |
| Kitaplık kaydı | Kullanıcı-eser ilişkisi ve güncel durum | Her yeniden okumada yeni katalog/kitaplık kaydı |
| Okuma kaydı | Başlama/bitiş, ilerleme, seçilmiş baskı | Herkesin gördüğü puan |
| Puan | Kullanıcı-eser başına tek değerlendirme sayısı | İnceleme içinde ikinci bağımsız puan |
| İnceleme | Kullanıcının uzun değerlendirmesi ve spoiler durumu | Kısa yorum veya özel kişisel not |
| Öneri revizyonu | İncelemeye sunulan içerik ve karar geçmişi | Yayındaki katalog kaydını doğrudan değiştirme |
| Faaliyet/bildirim | Kaynak olayın kullanıcıya gösterimi | Yetki kontrolünü atlayan kalıcı veri kopyası |

Mevcut Go modüler monolit yapısı sürdürülebilir. Yeni bir özellik; migration, domain kuralları, API ve kullanıcı ekranıyla dikey bir parça olarak teslim edilmeli. Sırf bu backlog büyüdü diye mikroservis, mesaj kuyruğu, ayrı arama motoru veya AI katmanı eklenmemeli.

## 17. Başarı ölçümü

Başlangıçta sayısal başarı hedefleri uydurulmaz; önce küçük bir kullanım grubu üzerinden başlangıç değerleri ölçülür. Ölçüm için özel kitap adı, inceleme metni veya e-posta toplamak gerekmez.

| Amaç | Önerilen ölçüm | Tanım |
|---|---|---|
| İlk değer | Kitaplığa ilk ekleme oranı | Belirlenen yeni kullanıcı grubunda en az bir kitap ekleyenler / gruptaki kullanıcılar |
| Düzenli kullanım | Okuma takibine dönüş | İlk eklemeden sonraki 7 gün içinde ilerleme güncelleyen kullanıcı oranı |
| Akış tamamlama | Başlatma → bitirme | Aynı okuma kaydının tamamlanması; gözlem süresi ve henüz aktif kayıtlar ayrı raporlanır |
| Katkı kalitesi | Moderasyon bekleme süresi | Gönderim ile ilk karar arasındaki süre; yeniden gönderimler ayrıca izlenir |
| Keşif değeri | Öneriden kitaplığa ekleme | Öneri bölümünden açılan kitapların aynı oturumda kitaplığa eklenme oranı |
| Sağlamlık | Başarısız temel işlem oranı | Ekleme/ilerleme/inceleme işlemlerindeki teknik hata oranı; doğrulama hataları ayrı tutulur |

## 18. Şimdilik ertelenecek fikirler

- AI sohbeti ve notlar üzerinde soru-cevap: Önce gerçek not/veri ve kullanıcı ihtiyacı oluşmalı.
- Okuma kulübü, grup sohbeti ve özel mesaj: Moderasyon ve güvenlik kapsamı belirgin şekilde büyür.
- Rozet, seri ve liderlik tablosu: Temel okuma deneyimi yeterli olmadan aktiviteyi yanlış teşvik edebilir.
- Karmaşık makine öğrenmesi önerileri: Az veriyle anlamlı avantajı gösterilmeden eklenmez.
- Tam sosyal ağ, gelişmiş editör ve kapsamlı baskı kataloğunu aynı sürümde kurma: İlk ürün paketini gereksiz büyütür.
- ~~Özel notlar, alıntılar ve CSV içe aktarma~~: 2026-11-23'te backlog'a alındı — READ-04 ve DATA-03.

## 19. Özellik bazında uygulama kaydı

Bir özellik işe alındığında ilgili bölümün altına şu kayıt eklenebilir:

```text
Durum: Önerildi / Karar bekliyor / Planlandı / Geliştiriliyor / Doğrulanıyor / Tamamlandı / Ertelendi
Kesinleşen kapsam ve ürün kararları:
Bağımlılıklar:
Etkilenen ekranlar ve API sözleşmesi:
Migration / mevcut veri geçişi:
Commit veya PR:
Kabul kriteri doğrulama sonuçları:
Kalan iş ve riskler:
```

Bir özellik yalnız endpoint hazır olduğunda tamamlanmış sayılmaz. İlgili kullanıcı akışı, sahiplik kontrolleri, mobil/erişilebilir durumlar, hata/boş/yükleme davranışları ve mevcut verinin geçişi birlikte doğrulanmalıdır.
