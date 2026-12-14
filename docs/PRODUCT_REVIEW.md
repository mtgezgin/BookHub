# Ürün incelemesi: BookHub gerçek bir okura hazır mı?

**Tarih:** 13 Aralık 2026 · **Denetlenen sürüm:** canlıda `4de9d0a` (yerel denemeler aynı commit'ten) ·
**Durum:** öneri kabul edildi (kullanıcı, 2026-12-13: "Öyle yapalım"); karar ve sıra [ROADMAP](ROADMAP.md)'te

Bu belge ürünü bir kullanıcının gözünden uçtan uca denetler ve [ROADMAP](ROADMAP.md)'te 2026-12-08'den beri açık
duran soruya ("gerçek kullanıcıya açılmanın ölçütü ya da tarihi") ölçütlü bir cevap önerir. Teknik bulgular
[REVIEW_FEEDBACK](REVIEW_FEEDBACK.md)'te, özellik maddeleri [FEATURE_REQUESTS](FEATURE_REQUESTS.md)'te durur; burada
tekrar edilmez, kimliğiyle anılır. 7 Aralık'taki ürün incelemesinin (vitrin; VIS, CAT-06, MEAS, LEGAL maddeleri)
devamıdır. Fark: bu kez ürün tarayıcıda ziyaretçi, okur ve yönetici olarak baştan sona kullanıldı.

## 1. Kısa cevap

**Okuma döngüsü** (bul → kitaplığa ekle → oku → bitir → değerlendir) uçtan uca çalışıyor ve işçiliği yüksek:
32 adımlık okur ve yönetici yolculuğu takılmadan geçti, 16 sayfada otomatik erişilebilirlik taraması sıfır ihlal
buldu, 390 px'te hiçbir sayfa taşmıyor.

**Ama bugün gerçek bir okurun düzenli kullanacağı bir ürün değil.** Sebep kod kalitesi değil, dört eksik:

1. **Katalog.** 53 kitap, çoğu klasik. Okurun aradığı kitap büyük olasılıkla yok (çıkarım; arama verisi
   tutulmadığı için ölçülemedi). Eksik kitabı önerme yolu da geri bildirimsiz: öneri gönderildikten sonra okur
   akıbetini göremiyor.
2. **Hesap güvencesi ve yasal zemin.** Parolasını unutan okur kitaplığını kaybeder (sıfırlama yok). E-posta
   doğrulanmıyor. Hesap silme, veri indirme, gizlilik metni ve iletişim adresi yok; sitede alt bilgi yok.
3. **Kapasite ve kötüye kullanım.** Canlıda giriş, kayıt ve inceleme sınırları kişi başına değil site geneli
   (her biri dakikada 10). Giriş 3–4 saniye sürüyor ve aynı anda tek parola özeti hesaplanıyor. Yorumda kişi başı
   sınır, şikâyet düğmesi ve kullanıcıyı askıya alma yok.
4. **İşletme.** Yedek haftada bir (en kötü durumda 7 günlük kayıp), geri yüklemenin süresi ölçülmedi, tarayıcıdaki
   hatalar hiçbir yere düşmüyor.

**Önerim:** önce bir karar: site demo olarak mı kalacak, yoksa 10–30 davetli okurla **kapalı betaya** mı açılacak?
Ben kapalı betayı öneriyorum (§8). ROADMAP'teki sonraki işlerin (katalog büyütme, demo incelemeleri, 17D, READ-04)
değerini ölçmenin tek yolu gerçek kullanım. Betanın kapısı §8'de on bir maddelik bir liste; çoğu backlog'da zaten
var (Paket C, LEGAL-01, MEAS-01, F04, F23). İlk adım, her seçenekte gereken **özel alan adı**.

**Karardan bağımsız, hemen yapılabilecek:** altı küçük arayüz düzeltmesi (§6, K1–K6): sonuçsuz aramada öneri
bağlantısı, karşılama metni, alt bilgi, sayfa geçişinde başa kaydırma, mobilde Kitaplığım, 320 px taşması.

## 2. Ürün: ne, kimin için

- **Söz** ([FEATURE_REQUESTS §1](FEATURE_REQUESTS.md)): "Okumak istediğin kitapları bul, okumalarını takip et ve
  düşüncelerini paylaş."
- **Başlangıç** ([PROJECT_BRIEF](PROJECT_BRIEF.md)): bir öğrenme projesi; ilk kullanıcısı proje sahibinin kendisi
  ("okuduğum kitapları kaydetmek").
- **Hedef okur (varsayım, kullanıcıyla sınanmadı):** Türkçe okuyan; okuduğunu ve okuyacağını tek yerde tutmak
  isteyen; reklamsız ve sade bir araç arayan.
- **Bugün ayırt edici olan** (hepsi canlıda):
  - Türkçe harflere duyarlı arama ("ince memed" → "İnce Memed").
  - Yazarları geleneğine göre gezdiren "Edebiyatlar".
  - Baskı bilgisi; okuma bir baskıya ya da yüzdeye bağlanabiliyor.
  - Seçili kısmı gizleyen spoiler'lı zengin inceleme.
  - Okuma geçmişi, yeniden okuma, yıllık özet.
  - Kitaplık varsayılan olarak gizli. Sayfalarda üçüncü taraf betik ya da izleyici yok; tek dış istek kapak
    görselleri.
- **Rakipler:** bu incelemede pazar araştırması yapılmadı. Türkçe okur için yerleşik seçenekler var (ör. Goodreads,
  1000Kitap). Gerçek kullanıcıya açılınca "neden BookHub?" sorusu cevap ister; kapalı beta bunu en ucuza sınar.

## 3. Nasıl denetlendi

| Ne | Nerede | Nasıl |
|---|---|---|
| Ziyaretçi deneyimi | Canlı | Playwright 1.65 + axe-core 4.14 (varsayılan kurallar). 16 sayfa × masaüstü (1280 px) ve mobil (390 px); ayrıca 320 px, koyu tema, yavaşlatılmış ağ ve işlemci (yavaş 4G, 4× CPU). Ekran görüntüsü, hız, istek ağırlığı, taşma, kırık görsel, konsol hatası, kaydırma konumu. Yalnız okuma. |
| Katalog verisi | Canlı API | 53 kitabın listesi ve detayları (yalnız okuma). |
| Okur ve yönetici | Yerel yığın: aynı commit, demo verisi | Yeni bir okur hesabıyla 32 adım: kayıt → arama → kitaplığa ekleme → okumaya başlama → ilerleme → puan → yorum → inceleme → ana sayfa şeridi → bitirme → Kitaplığım → Özet → öneri → Hesabım → çıkış → hatalı giriş → aynı e-postayla kayıt → korumalı sayfadan giriş. Yönetici kuyruğu, onay ve red diyalogları. Aynı ekranlar mobilde. Hepsi geçti (43 sn). |
| Kod ve belgeler | Repo | Rotalar, sayfalar, NGINX ve API sınırları, [DEPLOYMENT §5](DEPLOYMENT.md), REVIEW_FEEDBACK, FEATURE_REQUESTS, ROADMAP. |

Canlıda giriş yapılmadı (kural: asistan canlıda hesap açmaz). Canlının girişli akışlarını Live check her yayında
yedi senaryoyla sınıyor.

## 4. Yolculuk aşama aşama

"Hazır": gerçek okur bugün kullanabilir. "Eksik": kullanılır ama okur takılır. "Engel": okur bu adımda kaybedilir.

| # | Aşama | Bugün (doğrulandı) | Hüküm | Karşılığı |
|---|---|---|---|---|
| 1 | İlk izlenim | Başlık "Bir sonraki kitabını bul", alt metin "Klasiklerden bilim kurguya; okurların puanları ve yorumlarıyla." Kitaplık ve okuma takibinden söz yok; "Kayıt ol" üst çubukta. Isınmış sayfada ilk bayt 70–220 ms; günün ilk isteğinde bir kez 2,8 sn ölçüldü. | Eksik: ziyaretçi kayıt olunca ne kazanacağını görmüyor. | Yeni (Ö5) |
| 2 | Keşif ve arama | Türkçe duyarlı arama, tür süzgeci, sıralama, "Okurların en sevdikleri" ve "Nasıl sıralanıyor?" iyi çalışıyor. Sonuç yoksa "Aramanı ya da türü değiştirmeyi dene" ve "Filtreleri temizle"; kitap önermeye bağlantı yok. | Engel (katalog). Eksik (sonuçsuz arama çıkmaz sokak). | CAT-06, CAT-03, yeni (Ö1) |
| 3 | Kitap sayfası | Puan dağılımı, baskılar, yazar sayfası, aynı türden kitaplar. Ziyaretçiye "Kitaplığa eklemek için giriş yap"; girişten sonra aynı sayfaya dönüş. Açıklamalar kısa: ortalama 74 karakter, en uzunu 105. 53 kitabın 17'sinde Türkçe baskı yok (ör. Martin Eden'in tek baskısı 1909 İngilizce baskısı). | Eksik: karar vermeye yetecek bilgi az. | CAT-01 (kısmen), CAT-06 |
| 4 | Kayıt ve giriş | Üç alan ve demo uyarısı ("veriler her an silinebilir"). Hata mesajları açık. Korumalı sayfadan girişte kalınan sayfaya dönüyor. Canlıda giriş ve kayıt 3–4 sn ([DEPLOYMENT §5](DEPLOYMENT.md)). Parola sıfırlama, e-posta doğrulama, koşul ve gizlilik onayı yok. | Engel: parolasını unutan okur kitaplığını kaybeder. | ACC-02, ACC-01, LEGAL-01 |
| 5 | Kitaplık ve okuma | "Okumak istiyorum" → "Okumaya başla" → sayfa ilerlemesi → "Bitirdim". Ana sayfadaki "Şu an okuyorum" şeridinden ilerleme ve bitirme. "Yarım bıraktım", "Ertele", "Okumayı düzenle" (baskı ya da yüzde), "Yeniden oku". Okuma geçmişi ve günleri düzeltme; her adımda bildirim. | **Hazır.** Ürünün en güçlü yeri. | LIB-01/02, READ-01/02 |
| 6 | Değerlendirme | 10'luk puan (kaldırılabilir). Zengin inceleme: kalın, italik, spoiler, alıntı, listeler; 5.000 karakter; düzenleme ve silme. Yorum 2.000 karakter. Okur kendi yorumunu silemiyor ve düzenleyemiyor: düğme yalnız yöneticide. Şikâyet yolu yok. | Eksik. | REV-05 (17D), MOD-04, yeni (Ö3) |
| 7 | Kitaplığım ve Özet | Durum, tür, puanlı/puansız süzgeçleri; üç sıralama. Yıllık özet: biten okuma, farklı kitap, aylara göre grafik, bitenler listesi. Dışa aktarma yok. | Hazır; ama veri dışarı taşınamıyor. | DATA-01 |
| 8 | Eksik kitabı önerme | Başlık, yazar, yıl, açıklama. Gönderince "incelemeye gönderildi" metni; sonra öneri okurun gözünden kaybolur: "Önerilerim" ekranı ve sonuç bildirimi yok. Yönetici onaylarken yazar kaydını eşlemek zorunda; red geri alınamaz. | Engel: kitabı katalogda olmayan okurun yolu burada biter. | MOD-01, NOTIF-01, MOD-02 |
| 9 | Hesabım | Ad ve e-posta görünür; yalnız parola değiştirme var. Ad değiştirme, hesap silme, veri indirme, oturumları görme yok. | Engel: silme ve iletişim yolu yok. | ACC-03, DATA-02, ACC-04 |
| 10 | Mobil | 390 px'te taşma yok. 320 px'te iki sayfada taşma: sonuçsuz arama 31 px, kitap sayfası 8 px. Girişli okurun "Kitaplığım" ve "Kitap öner" bağlantıları mobilde avatar menüsünün içinde. Sayfa geçişinde kaydırma konumu taşınıyor (§6, K4). | Eksik. | F13, F40, UX-02 |
| 11 | Erişilebilirlik | axe: 16 sayfa, açık ve koyu tema, 0 ihlal. Konsol hatası yok (bulunamayan kitap sayfasındaki beklenen 404'ler dışında); kırık görsel yok. Klavye akışları yerel E2E'de sınanıyor. Ekran okuyucuyla denenmedi. | Hazır (otomatik ölçütlerde). | UX-02 |
| 12 | Yönetici | Kuyruk satırında yalnız başlık, yazar, tarih: açıklama ve kapak karar öncesi görünmüyor. Onayda yazar eşleme diyaloğu; red diyaloğu gerekçeli ve "geri alınamaz" uyarılı. İncelemeyi gizleme ve yorumu silme var. Kullanıcıyı askıya alma ya da içeriklerini topluca gizleme yok; tek yönetici. | Beta için yeter; açık kayıtta engel. | F12 / MOD-02, MOD-04, yeni (Ö4) |

## 5. Açılmanın önündeki engeller

### E1. Katalog

- **Durum:** 53 kitap (hepsi 4 Ekim'de eklendi), 368 puan, canlıda tek inceleme. Okurun eksik kitabı ekleme yolu
  bir yönetici onayına bağlı ve geri bildirimsiz.
- **Neden önemli:** döngünün ilk adımı "kitabımı bul". Bulamayan okur kitaplık kuramaz; ürünün güçlü olduğu yer
  (okuma takibi) hiç görülmez.
- **Ne yapılmalı:** toplu katalog (CAT-06): açık bir kaynaktan, önce Türkçe baskısı olan kitaplar. Arama tarafı
  hazır görünüyor: 500 bin kitaplık deney verisinde sorgular 1–82 ms sürdü (yerel ölçüm,
  [Faz 16b](phases/phase-16b-search.md)). Önerinin akıbeti görünür olmalı (MOD-01 "Önerilerim", NOTIF-01). ISBN ile
  ön doldurma (CAT-03) önerinin kalitesini artırır, yöneticinin işini azaltır.

### E2. Hesap güvencesi ve yasal zemin

- **Durum:** parola sıfırlama, e-posta doğrulama, hesap silme, veri indirme yok. Gizlilik/aydınlatma metni, kullanım
  koşulları ve iletişim adresi yok; sitede alt bilgi yok.
- **Neden önemli:** e-posta ve okuma geçmişi kişisel veri. Türkiye'deki kişilerin verisini işleyen bir sitenin KVKK
  kapsamında aydınlatma yapması ve silme talebine cevap verebilmesi beklenir (hukuki ayrıntı bir kaynaktan
  doğrulanmadı; LEGAL-01 de "metni kullanıcı, gerekirse bir hukukçu onaylar" diyor). Pratik tarafı: aylarca biriken
  bir kitaplık, unutulan tek bir parolayla kaybolur.
- **Ne yapılmalı:** e-posta gönderimi (sağlayıcı ve gönderen alan adı, yani önce özel alan adı) → ACC-02 sıfırlama,
  ACC-01 doğrulama. DATA-02 silme: beta için iletişim adresinden elle silme yeter, açık kayıtta kendi kendine.
  LEGAL-01 ve bir iletişim yolu (Ö2).

### E3. Kapasite ve kötüye kullanım

- **Durum** ([DEPLOYMENT §5](DEPLOYMENT.md) ve kod): canlıda API istemciyi NGINX'in iç adresi sanıyor
  (`TRUSTED_PROXIES` boş); NGINX de ağ geçidinin adresini görüyor. Bu yüzden şu sınırlar kişi başına değil site
  genelinde işliyor:
  - Giriş, kayıt, parola değişimi ve inceleme kaydı: her biri dakikada 10 istek (API, `AUTH_RATE_LIMIT_PER_MIN`
    varsayılanı).
  - Giriş ve kayıt için ayrıca ortak bir kova: dakikada 20, anında 11 istek (NGINX).
  - Parola özeti 0,1 vCPU'da yaklaşık 3,3 sn ve aynı anda tek özet hesaplanıyor; sırası 5 sn'de gelmeyen istek
    "meşgul" (503) alıyor (F04 ilerleme notu).
  - Yorum, öneri ve puan yazımında kişi başı sınır yok (F04).
- **Neden önemli:** bir duyuru günü aynı dakikada 10'dan fazla kişinin kaydolması ya da giriş yapması 429 ve 503
  üretir. Sınır ortak olduğu için tek bir istemci girişleri herkes için tıkayabilir. E-posta doğrulaması
  olmadığından açık kayıtta tek kişi çok sayıda hesap açabilir; yorumda kişi başı sınır da yok.
- **Ne yapılmalı:** gerçek istemci adresini zincir boyunca taşımak: NGINX'te katalog sınırının kullandığı ağ geçidi
  başlığı, API'de `TRUSTED_PROXIES`. F04'ün çekirdeği; ROADMAP zaten "Faz 18'den önce" diyor. Ardından yorum ve
  öneri için kişi başı sınır, şikâyet (MOD-04) ve kullanıcıyı askıya alma (Ö4). Açık kayıttan önce API planı ya da
  ölçülmüş bir yük testi.

### E4. İşletme

- **Durum:**
  - Şifreli yedek haftada bir (pazartesi 03:17 UTC) ve her migration'dan önce. Geri yükleme bir kez denendi, süresi
    ölçülmedi (F23).
  - Tarayıcıdaki JavaScript hataları toplanmıyor.
  - Dış erişilebilirlik kontrolü günde bir (GitHub saatlerce geciktirebiliyor); Grafana'da iki alarm (5xx ve veri
    kesildi).
  - Supabase ücretsiz projesi bir hafta hareketsiz kalırsa duruyor ve kendiliğinden uyanmıyor.
  - Siteyi tek kişi işletiyor.
- **Neden önemli:** gerçek kullanıcıyla en kötü durumda 7 günlük okuma kaydı kaybolabilir. Arayüzde bir hata okuru
  durdurursa haberimiz olmaz.
- **Ne yapılmalı:** günlük yedek ve süresi ölçülmüş geri yükleme (F23). Ön yüz hata izleme (ROADMAP: "gerçek
  kullanıcı kararından önce şart"). Kesinti ve veri talepleri için kısa bir işletme notu: kim bakar, ne kadar sürede.

### E5. Paylaşma ve bulunma (beta için değil, açık kayıt için)

- **Durum:**
  - Adres `code.run` alt alanı.
  - Open Graph ve kanonik etiket yok; sunucu her sayfaya aynı başlık ve açıklamayı veriyor (başlıklar sonradan
    tarayıcıda değişiyor).
  - Bilinmeyen adres ve bulunmayan kitap HTTP 200 dönüyor.
  - `/robots.txt` ve `/sitemap.xml` uygulama kabuğunu döndürüyor.
- **Karşılığı:** SOC-04 ve VIS-01; ROADMAP'te "Şimdi", alan adı kararını bekliyor.

## 6. Hissedilen kullanılabilirlik sorunları

Engel değiller ama okur fark eder. K1–K6 yalnız arayüz değişikliği (CLAUDE.md'ye göre tek onayla geçen iş).

| # | Bulgu (doğrulandı) | Öneri | Karşılığı | Büyüklük |
|---|---|---|---|---|
| K1 | Sonuçsuz aramada kitap önermeye yol yok. | "Aradığın kitap yok mu? Öner" bağlantısı; ziyaretçi girişten sonra öneri formuna gider, arama metni başlığa dolar. | Yeni (Ö1) | Küçük |
| K2 | Karşılama metni yalnız keşfi anlatıyor. | Kitaplığı, okuma takibini ve yıllık özeti anlatan bir cümle ve kayıt çağrısı. | Yeni (Ö5) | Küçük, metin |
| K3 | Alt bilgi yok: hakkında, iletişim, gizlilik, kaynak kod, sürüm. | Alt bilgi; LEGAL-01 sayfaları gelince oraya bağlanır. | LEGAL-01 (kısmen), yeni (Ö2) | Küçük |
| K4 | Kaydırma konumu sayfadan sayfaya taşınıyor. Canlıda, 390 px: kitap sayfasının dibinden logoya basınca ana sayfa 2.248 px aşağıda açıldı. Ana sayfada 1.337 px'teyken bir kitaba basınca kitap sayfası başta değil 536 px'te açıldı ve öyle kaldı. Geri tuşu eski yeri doğru koruyor. | Rota değişince başa kaydırma; geri ve ileride eski yer korunur; tek yerde. | F40 | Küçük |
| K5 | Mobilde girişli okurun "Kitaplığım" ve "Kitap öner" bağlantıları avatar menüsünde. | Kitaplığım mobil üst çubukta görünsün. | UX-02 | Küçük |
| K6 | 320 px'te taşma: sonuçsuz arama 31 px, kitap sayfası 8 px. | Taşan öğeyi sarmak ya da daraltmak. | F13 (kabul ölçütü 320/360/390 px) | Küçük |
| K7 | Okur kendi yorumunu silemiyor ve düzenleyemiyor. | Sahibine silme; düzenleme 17D ile. | REV-05, yeni (Ö3) | Orta: API + arayüz |
| K8 | Ana sayfa ağırlığının %69'u kapaklar (1.113 kB'ın 772'si); kapaklar `covers.openlibrary.org` → `archive.org` yönlendirmesiyle geliyor. En büyük içerik mobil koşuda 3,1 sn'de, koyu temada 3,5 sn'de çizildi; kapakların yüklenmediği yavaş ağ koşusunda 2,1 sn. Farkın kapaklardan geldiği bir çıkarım (çizilen öğe kaydedilmedi). Google'ın "iyi" sınırı 2,5 sn. | Kapakları kendi adresimizden, küçültülmüş sunmak. | F37 | Orta |
| K9 | Var olan bir e-postayla kayıt "bu e-posta zaten kayıtlı" diyor; bir adresin sitede hesabı olduğu öğrenilebiliyor. | E-posta doğrulamasıyla birlikte tek tip cevap. | ACC-01 | Düşük |
| K10 | Bazı tıklanabilir öğeler 24 px'ten alçak (tür çipleri 22 px). axe ihlal saymadı; gerçek cihazda denenmedi. | İzlemek yeter. | UX-02 | Düşük |

## 7. İyi olanlar: korunmalı

- **Döngü eksiksiz ve sağlam.** Eski ekrandan yapılan yazım 409 alıyor, sessizce ezilmiyor. Geçmiş düzeltilebiliyor,
  aynı kitap yeniden okunabiliyor. Bitirince "Puan ver" daveti ve kitaba dönüş bağlantısı var.
- **Hız ve ağırlık.** JavaScript 129 kB. Yerelde API cevapları milisaniyeler içinde; canlıda ısınmış sayfalarda ilk
  bayt 70–220 ms.
- **Erişilebilirlik ve tema.** Koyu tema dahil 0 ihlal; "İçeriğe atla"; klavyeyle kullanılabilen zengin düzenleyici.
- **Gizlilik.** Kitaplık varsayılan gizli; izleyici ve üçüncü taraf betik yok; loglarda arama terimi tutulmuyor.
- **Mühendislik güvencesi.** Her yayında otomatik canlı kontrol (yedi senaryo), şifreli yedek, imaj taraması,
  Sonar, telemetri ve alarm. Gerçek kullanıcıya açılırken en az iş isteyecek kısım bu.
- **Dil.** Boş durum ve hata metinleri Türkçe, kısa ve yön gösterici ("Kitaplığın boş — Bir kitabın sayfasından onu
  kitaplığına ekleyebilirsin").

## 8. Açılış seçenekleri ve kapı ölçütleri (öneri)

| Seçenek | Ne demek | Getirdiği yükümlülük | Ne zaman mantıklı |
|---|---|---|---|
| A. Demo kalır | Bugünkü gibi: kayıt açık, uyarılı, duyurulmaz | Yok denecek kadar az | Amaç yalnız öğrenmek ve göstermekse |
| B. Kapalı beta | 10–30 davetli okur; site duyurulmaz | Sınırlı: veri koruma, destek, kesintide haber | Ürünün değeri ölçülmek isteniyorsa (önerim) |
| C. Açık kayıt | Herkes kaydolur, paylaşılır, arama motorunda görünür | Tam: moderasyon, kapasite, sürekli işletme | Beta ölçüleri iyi çıkınca |

**Neden B:** öğrenme hedefiyle çelişmiyor, tersine: gerçek trafik, gerçek olay ve gerçek geri bildirim projenin
henüz öğretmediği şeyler. ROADMAP'in sonraki işleri "veri olmadan gösterilemiyor" diyor (Sonra (1)); demo incelemesi
yazmak yerine gerçek okur yazar. Yükümlülük davetli sayısıyla sınırlı tutulur.

**Beta kapısı.** Hepsi karşılanmadan davet gönderilmez:

1. Özel alan adı canlıda, HTTPS'li; eski adres yeni adrese yönleniyor. Her seçenekte gerekli; "Şimdi"yi de açar.
2. Site e-posta gönderebiliyor ve "Parolamı unuttum" akışı çalışıyor (ACC-02'nin kalan yarısı).
3. Gizlilik (KVKK aydınlatma) ve kullanım koşulları sayfaları kayıt ekranından ve alt bilgiden açılıyor; bir
   iletişim adresi var (LEGAL-01 + Ö2). Metinler bir hukuk kaynağına dayanıyor.
4. Hesap silme yolu var (DATA-02); beta için iletişim adresinden, kullanıcının belirleyeceği bir süre içinde.
5. Sınırlar istemci başına: bir istemcinin denemeleri başka bir okurun girişini etkilemiyor; bir testle kanıtlı
   (F04 çekirdeği).
6. Günlük şifreli yedek ve süresi ölçülmüş bir geri yükleme provası (F23).
7. Ön yüz hata izleme: tarayıcıda yakalanmayan bir hata kayda geçiyor ve alarm üretiyor.
8. Katalogun ilk dalgası (CAT-06). Ölçüt uydurmak yerine yöntem: davetlilerden birkaç "son okuduğum kitap" alınır,
   katalogda olmayanlar ilk dalgaya girer.
9. Önerinin akıbeti görünüyor: "Önerilerim" ekranı (MOD-01'in ilk yarısı).
10. En az ölçüm (MEAS-01): [FEATURE_REQUESTS §17](FEATURE_REQUESTS.md)'deki sayımlar, sunucu tarafında, çerezsiz.
11. Kayıt ekranındaki demo uyarısı beta metniyle değişiyor ("veriler her an silinebilir" kalkıyor).

**Açık kayıt kapısı** (beta sonrası):

- ACC-01 e-posta doğrulama.
- MOD-04 şikâyet ve kullanıcıyı askıya alma (Ö4); MOD-02 tam moderasyon ekranı (F12).
- Yorum ve öneri için kişi başı sınır.
- SOC-04 + VIS-01: paylaşım ve arama motoru.
- Kapasite: API planı ya da ölçülmüş bir yük testi (giriş 3–4 sn, tek özet kuyruğu); F20 bölge taşıması.
- İkinci bir yönetici ya da yazılı moderasyon kuralları.

**Beta neyi ölçer:** §17 kuralı gereği sayısal hedef uydurulmaz; beta, oradaki ölçülerin ilk değerlerini çıkarır:
ilk ekleme oranı, okuma takibine dönüş, başlatma → bitirme, moderasyon bekleme süresi, başarısız temel işlem
oranı. Bir ek önerim var: **sonuçsuz biten aramaların oranı** (yalnız sayı; arama metni tutulmaz). Katalog
yeterliliğinin doğrudan ölçüsü bu olur.

## 9. Önerilen sıra

1. **Karar (kullanıcı):** A, B ya da C. ROADMAP'teki açık soru kapanır.
2. **Özel alan adı:** her seçenekte gerekli; hem SOC-04/VIS-01'i hem e-posta gönderimini açar.
3. **Küçük arayüz paketi** (§6, K1–K6; tek PR). Kararı beklemez.
4. B seçilirse **"Beta kapısı" fazı:** §8'deki 2–7 ve 9–11 (Faz 18'in bir alt kümesi + F04 + F23 + hata izleme).
   Ardından **CAT-06 ilk dalga** (8), sonra davet.
5. **SOC-04 + VIS-01:** B'de beta sonrasına, açık kayda yakın; A'da bugünkü yerinde.
6. **17D (REV-05) ve READ-04:** betadan gelen isteğe göre. Ö3 (kendi yorumunu silme) 17D'ye eklenebilir.

ROADMAP'in "Hedef" bölümü zaten "Gerçek kullanıcıya açılma kararı verilirse Faz 18 ile canlı izleme öne alınır"
diyor; bu öneri o cümlenin somut hâli.

## 10. Backlog'a önerilen yeni maddeler

Kullanıcı onayıyla 2026-12-13'te [FEATURE_REQUESTS](FEATURE_REQUESTS.md)'e eklendi; kimlikleri tabloda.

| Öneri | Kimlik | Kısa tanım | Öncelik |
|---|---|---|---|
| Ö1 | MOD-05 | Sonuçsuz aramadan kitap önermeye geçiş; ziyaretçi girişten sonra öneri formuna, arama metni başlığa dolu | P0 (beta) |
| Ö2 | UX-04 | Hakkında ve iletişim: alt bilgi, iletişim adresi, geri bildirim yolu | P0 (beta) |
| Ö3 | REV-06 | Okurun kendi yorumunu silmesi (düzenleme 17D ile) | P1 |
| Ö4 | MOD-06 | Yöneticinin bir hesabı askıya alması ve içeriklerini topluca gizlemesi | P0 (açık kayıt) |
| Ö5 | VIS-04 | Ziyaretçiye ürünün değerini anlatan karşılama metni ve kayıt çağrısı | P1 |

Teknik hatta (backlog maddesi değil): F04'ün kalanı (gerçek istemci adresi; yorum ve öneri için kişi başı sınır),
günlük yedek, ön yüz hata izleme.

## 11. Doğrulanmayanlar

- Gerçek cihazlar (iOS Safari, Android Chrome) ve ekran okuyucular (NVDA, VoiceOver) denenmedi. Otomatik ölçütler
  ve E2E'deki klavye akışları var.
- Canlıda yük testi yapılmadı; E3'teki sınırlar yapılandırmadan ve belgelenmiş ölçümlerden çıkarıldı.
- Ücretsiz planların kotaları (Supabase, Upstash, Northflank, Grafana) kontrol edilmedi.
- KVKK yükümlülükleri hukuki bir kaynaktan doğrulanmadı.
- Supabase'in günlük erişilebilirlik kontrolünü "etkinlik" sayıp saymadığı bilinmiyor.
- Günün ilk isteğindeki 2,8 sn'nin tekrarlanıp tekrarlanmadığı bilinmiyor (tek gözlem).
- Kitap sayfasının 536 px'te açılmasının nedeni incelenmedi; yalnız ölçüldü.
- Kullanıcı görüşmesi ve pazar araştırması yok; hedef okur bir varsayım.
- "Okurun kitabı büyük olasılıkla katalogda yok" bir çıkarım; arama verisi tutulmadığı için ölçülemedi.
- Canlıda girişli akışları bu inceleme koşmadı (kural). Aynı commit yerelde koşuldu; canlıda Live check her yayında
  yedi senaryoyu sınıyor.

## Ek A: canlı ölçümler (13 Aralık 2026)

| Ölçü | Değer |
|---|---|
| Sayfalar | 16 sayfa × masaüstü ve mobil; hepsi 200 |
| axe ihlali | 0 (açık ve koyu tema) |
| Kırık görsel / konsol hatası | 0 / yalnız bulunamayan kitap sayfasında beklenen üç 404 |
| Ana sayfa ilk ziyaret | 58 istek, yaklaşık 1.113 kB: JS 129, CSS 9, yazı tipi 199, görsel 772 |
| Yavaş 4G + 4× işlemci | Ana sayfa LCP 2,1 sn; kitap sayfası LCP 2,3 sn |
| İlk bayt | Isınmış: 70–220 ms · günün ilk isteği (tek gözlem): 2,8 sn, LCP 5,5 sn |
| Yatay taşma | 390 px: yok · 320 px: sonuçsuz arama 31 px, kitap sayfası 8 px |
| Katalog | 53 kitap, 10 tür, 12 edebiyat, 368 puan, 1 inceleme, 14 yorum. Açıklama ortalama 74 karakter. 36 kitapta varsayılan baskı Türkçe; 17'sinde Türkçe baskı yok |
| `/robots.txt`, `/sitemap.xml`, bilinmeyen adres | 200, uygulama kabuğu |
| Dış istekler | Yalnız kapak görselleri (`covers.openlibrary.org` → `archive.org`) |
