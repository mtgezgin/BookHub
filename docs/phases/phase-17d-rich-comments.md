# Faz 17D — Zengin metinli yorumlar; düzenleyicide başlık, kod ve bağlantı

> Durum: ✅ **spec onaylandı** (2026-12-01; K1–K6 ve PR sırası), uygulama **19A `main`'e girdikten sonra** ·
> [ROADMAP](../ROADMAP.md) · Backlog: [FEATURE_REQUESTS](../FEATURE_REQUESTS.md) REV-05 ·
> Issue: [#146](https://github.com/mtgezgin/BookHub/issues/146) · İlgili:
> [phase-17c](phase-17c-rich-reviews.md) (düzenleyici, doğrulayıcı, genişlet → daralt örneği),
> [extensions.ts](../../frontend/src/components/review-editor/extensions.ts),
> [richtext](../../backend/internal/richtext/richtext.go),
> [ReviewDoc.tsx](../../frontend/src/components/ReviewDoc.tsx)

## 🎯 Amaç

Yorumları da belge olarak saklamak ve düzenleyiciyle yazdırmak; düzenleyiciye başlık, kod ve
bağlantı eklemek. Saklama biçimi ProseMirror JSON olarak kalır; Markdown ya da HTML saklanmaz, ham
HTML basılmaz. Canlı veri ve bugünkü API bozulmadan, genişlet → yayınla → daralt sırasıyla.

## 🔍 Başlangıç durumu (2026-12-01'de bakıldı)

- **Yorum:** `comments.content`, düz metin, `CHECK (char_length(content) BETWEEN 1 AND 2000)`
  ([0004](../../backend/migrations/0004_comments_ratings.sql)). Yorum yazılır ve yönetici tarafından
  yumuşak silinir; **düzenleme yok**, sürüm yok. Form `BookDetail.tsx`'te düz `Textarea`.
- **Canlı veri:** 14 yorum; hepsi tek satır, en uzunu 85 karakter, satır sonu içeren yok.
- **Okuma yolu bir görünümden geçiyor:** `visible_comments`, `SELECT * FROM comments WHERE deleted_at
  IS NULL`. Postgres `*`'ı görünüm kurulurken kolon listesine çevirir: tabloya eklenen kolon görünümde
  **kendiliğinden görünmez**, ve görünüm var oldukça `content` kolonu silinemez ya da tipi değişemez.
- **Yorum yazma ucunda hız sınırı yok** (`POST /api/books/{id}/comments`); inceleme ucunda var.
- **Doğrulayıcı tek biçimli:** `richtext.Parse` tek bir izin listesi ve tek bir metin sınırı (5000)
  bilir. Hiçbir düğümde `attrs` kabul etmez. Metinde sekme dışındaki bütün denetim karakterleri
  yasak, **satır sonu dahil**.
- **Çizim tanımadığı düğümü atlar** (`ReviewDoc.tsx`, `default: return null`): yeni bir düğüm türü,
  onu bilmeyen eski bir arayüzde **sessizce kaybolur**.
- **Düzenleyici parçası** 342,7 kB (gzip 105,1 kB), ayrı yüklenir; giriş paketi onu anmaz. E2E bunu
  ağ isteğini sayarak sınıyor (`editorChunk()`).
- **Aday paketler** (npm, 3.34.0; kurulu Tiptap sürümüyle aynı): `extension-heading` (27 kB açık
  boyut, bağımlılıksız), `extension-code` (38 kB), `extension-code-block` (87 kB), `extension-link`
  (188 kB **+ `linkifyjs` 270 kB**). Açık boyutlar pakete giren boyut değildir; adım 1'de ölçülür.
- **Faz 19A** (yazarlar) `0021` numaralı migration'ı kullanıyor ve henüz birleşmedi.
- **Sayfanın başlık yapısı** (`BookDetail.tsx`, `ReviewSection.tsx`, `MyReview.tsx`; K4 için bakıldı):
  `<h1>` kitap adı; `<h2>` Puan, Diğer baskılar, İncelemeler, Yorumlar, "… türünden başka kitaplar";
  `<h3>` yalnız "Senin incelemen" (okurun kendi incelemesinin kutusu). **İnceleme listesindeki
  kartlarda başlık yok**: yazar adı `<strong>`, tarih `<time>`.

## 🧠 Yeni kavramlar

- **Profil (aynı doğrulayıcı, iki izin listesi):** inceleme ve yorum aynı ağaç biçimini kullanır ama
  izin verilen düğümler ve sınırlar farklıdır. Doğrulayıcı kopyalanmaz; kurallar bir profil değeriyle
  verilir. İstemcide de aynısı: tek düzenleyici bileşeni, iki şema.
- **Öznitelikli düğüm ve işaret:** bugüne kadar hiçbir düğümde `attrs` yoktu, bu da "bilinmeyen
  öznitelik" sorusunu baştan kapatıyordu. Başlık (`level`) ve bağlantı (`href`) ilk öznitelikler.
  İzin listesi artık öznitelik adına ve **değerine** de bakar.
- **Adres doğrulama bir güvenlik sınırıdır:** `href` tarayıcıda çalıştırılabilir bir değerdir
  (`javascript:`). Kural "kötüleri ele" değil "yalnız şunlara izin ver"dir: ayrıştır, şemaya bak,
  kanonik hâlini sakla. Çizim de aynı kontrolü bir kez daha yapar (iki hat).
- **`ugc` ve `nofollow`:** arama motoruna "bu bağlantıyı site değil kullanıcı koydu, itibar aktarma"
  der; yorum spam'inin ödülünü düşürür. `noopener`, açılan sayfanın bizim sekmemize erişmesini keser.
- **Görünüm ve `*`:** görünüm kolonlarını kurulduğu anda dondurur; şema değişikliği görünümü de
  yeniden kurmayı gerektirir.
- **Etkileşimde yükleme:** kodu sayfa açılırken değil, kullanıcı ona ihtiyaç duyduğu anda indirmek.
  Bedeli: yükleme sürerken kullanıcının yazdığını kaybetmemek ayrı bir iş.

## 🎨 Kararlar (onaylandı, 2026-12-01)

Altı ana karar **K1–K6**; 16 ve 17 onayla birlikte eklendi.

| # | Konu | Öneri | Neden | Öteki yol |
| --- | --- | --- | --- | --- |
| **K1** | Yorum şeması | Paragraf, alıntı; kalın, italik, spoiler, satır içi kod, bağlantı. **Liste, başlık ve kod bloğu yok.** | Yorum kısa metin (2000 karakter; canlıdakilerin en uzunu 85). Alıntı "kitaptan bir cümle" için, spoiler incelemeyle tutarlılık için gerekli. Araç çubuğu 6 düğmede kalır. Stack Overflow yorumları da yalnız satır içi biçim kabul eder. | Listeleri de açmak: iki düğme ve girinti düğmeleri daha; kısa metinde karşılığı az. |
| **K2** | İnceleme şemasına eklenenler | Başlık (yalnız H2 ve H3), satır içi kod, kod bloğu, bağlantı | İstenen kapsam. Uzun inceleme (5000 karakter) bölümlenebilir. | — |
| **K3** | Bağlantı eklentisi | **Kendi küçük işaretimiz** (`Spoiler` gibi `Mark.create`), `@tiptap/extension-link` değil. Bağlantı bir düğme ve Ctrl+K ile, küçük bir adres kutusundan eklenir. | Hazır eklenti `linkifyjs`'i getirir (yeni bağımlılık, 270 kB açık boyut) ve JSON'a `target`, `rel`, `class` özniteliklerini yazar; sunucu yalnız `href` kabul edeceği için hepsini kapatmak gerekir. Bizim işaretimiz yalnız `href` taşır. Bedeli: yazarken adresin kendiliğinden bağlantıya dönmesi (autolink) ve yapıştırılan adresin tanınması ilk sürümde yok. **Adım 1'de iki yol da ölçülür ve sonuç yazılır; fark 5 kB'ın (gzip) altındaysa hazır eklentiye geçilir** (kullanıcı kararı). | Hazır eklenti: autolink gelir; yeni bağımlılık ve daha büyük paket. |
| **K4** | Başlıkların çizimi | Düzey **çizildiği yere göre** seçilir (aşağıda "K4 — eşleme"); belgede saklanan düzey (2, 3) değişmez | Belgedeki başlık, üstündeki en yakın sayfa başlığının bir altına iner. İki yerde üstteki başlık farklı olduğu için tek bir sabit eşleme ya bir düzeyi atlar ya bölüm başlığıyla aynı düzeye çıkar. | Görünüşü başlık, anlamı paragraf yapmak: ekran okuyucu bölümleri göremez. |
| **K5** | Bağlantının açılışı | Yeni sekmede (`target="_blank"`), `rel="nofollow noopener ugc"`. Her bağlantının sonunda görsel bir simge (`aria-hidden`) ve yalnız ekran okuyucunun okuduğu "yeni sekmede açılır" metni; ikisi de bağlantının içinde, erişilebilir adın parçası | Okur kitap sayfasını ve yazdığı yorumu kaybetmez. İstenen `rel` aynen; `noreferrer` eklenmez (gittiği siteye "BookHub'dan geldi" bilgisi gitmesinde sakınca görmedim). | Aynı sekmede açmak: daha az sürpriz, ama yarım kalan yorum taslağı kaybolur. |
| **K6** | Faz 19 ile sıra | Bu iş **19A `main`'e girdikten sonra, `main`'den açılan ayrı bir dalda** başlar; 19A beklerken başlanmaz | İki dal da migration ekliyor; goose numara sırasına bakar. İkisi aynı anda açık kalırsa biri ötekinin numarasını yeniden almak zorunda kalır. | Önce bu iş: 19A'nın `0021`'i yeniden numaralanır. |
| 7 | Doğrulayıcı | `richtext.Parse(raw, profil)`; `richtext.Review` ve `richtext.Comment`. Var olan inceleme belgeleri yeni inceleme profilinin alt kümesidir, dokunulmaz. | Tek doğrulayıcı, iki izin listesi. | İki ayrı paket: kurallar ayrışır. |
| 8 | Öznitelikler | Yalnız iki tane: `heading.attrs.level` (2 ya da 3), `link.attrs.href`. Başka öznitelik ve bu ikisinde başka alan reddedilir. Kod bloğunda dil özniteliği **yok**. | İzin listesi küçük kalsın. Dil yalnız renklendirme için gerekir; o kapsam dışı. | — |
| 9 | Adres kuralı | Ayrıştırılabilir, şema `http` ya da `https`, alan adı dolu, kullanıcı bilgisi (`user:pass@`) yok, denetim karakteri ve boşluk yok, en çok 2000 karakter. Saklanan, ayrıştırılıp yeniden yazılmış hâldir. Çizim `href`'i yeniden denetler; geçmezse metni bağlantısız çizer. | `javascript:`, `data:`, `vbscript:` ve göreli adresler kuralın doğal sonucu olarak dışarıda kalır. | — |
| 10 | Kod ve öteki işaretler | Satır içi kod başka işaretle birleşmez (Tiptap'in varsayılanı); sunucu da reddeder. Kod bloğunun metni işaretsizdir ve **satır sonu içerebilir** (metindeki satır sonu yasağının tek istisnası). | İstemci ile sunucu aynı kuralı söylesin. | — |
| 11 | Düz metin ve uzunluk | Başlık ve kod bloğu düz metinde birer satır (kod bloğu kendi satır sonlarıyla). Bağlantının adresi düz metne **girmez** ve sınıra sayılmaz; yalnız görünen metin sayılır. | `content` ve `body` "okunan metin"dir. Adres ayrıca 2000 karakterle sınırlı. | Adresi de saymak: sayaç görünmeyen bir şeyi sayar. |
| 12 | `comments.content` | Kalır; belgenin düz metni (türetilmiş). Cevapta `content` kalır, `doc` eklenir. | 17C karar 5'in aynısı; eski arayüz yayın sırasında bozulmaz. | — |
| 13 | Tanınmayan düğüm | `ReviewDoc` tanımadığı düğümü atlamaz; **içindeki metni düz yazı olarak çizer** | Yeni düğüm türleri çıkınca açık kalmış eski sekmede içerik kaybolmasın. Bu değişiklik düzenleyici PR'ından **önce** yayınlanır. | — |
| 14 | Yükleme başarısız olursa | Düz metin alanı çalışmaya devam eder; gönderirken metin satır satır paragraflara çevrilir (istemcide küçük bir fonksiyon) | Ağ hatası yüzünden yorum yazılamaz hâle gelmesin. | — |
| 15 | Hız sınırı | `POST …/comments` için `rateLimit(limiter, "comment")` | Bağlantı spam'in ödülünü artırır; inceleme ucunda zaten var. | — |
| 16 | **Yayın güvenliği** (kullanıcı kararı) | Sunucu yeni düğümleri (başlık, satır içi kod, kod bloğu, bağlantı), onları çizen arayüz canlıya çıkmadan **kabul etmez**. PR 1'de doğrulayıcı yeni düğümleri tanır ama iki profilde de **kapalıdır**; PR 2 canlıda doğrulandıktan sonra ayrı ve küçük bir PR onları açar. Anahtar **kodda** bir sabittir (profil tanımı), ortam değişkeni değil. | Kapı olmazsa isteği elle gönderen biri, hiçbir arayüzün çizemediği bir belgeyi saklatabilir (eski arayüz düğümü atlar). Kodda sabit: açılış gözden geçirilen bir PR olur, CI'dan geçer, Northflank panelinde elle ayar gerekmez; iki durum da testte ayrı ayrı sınanır. | Ortam değişkeni: PR'sız açılır kapanır, ama üç yerde tanım ister (`internal/config`, `.env.example`, DEPLOYMENT) ve canlı değeri panelden senin girmen gerekir. |
| 17 | **Bağlantı sayısı** (kullanıcı kararı) | Yorumda en çok **3**, incelemede en çok **10** bağlantı. Sunucu doğrulayıcısında zorunlu; aşılırsa 400 `validation_error`, mesaj: "yorumda en çok 3 bağlantı olabilir" / "incelemede en çok 10 bağlantı olabilir". Düzenleyici sınıra gelince bağlantı düğmesini kapatır ve nedenini söyler. | Yorum 2000 karakter; üçten fazla bağlantı tanıtım yazısıdır. İnceleme 5000 karakter ve kaynak gösterebilir (yazarın söyleşisi, başka bir inceleme, alıntının kaynağı); 10, en uzun incelemede 500 karakterde bir bağlantı eder ve bir bağlantı listesine dönüşmesini keser. | İncelemede sınırsız: yönetici silmesine kalır. |

### K4 — eşleme (sayfanın gerçek başlık yapısına göre)

| Belge nerede çizilir | Üstündeki en yakın sayfa başlığı | Belgedeki H2 | Belgedeki H3 |
| --- | --- | --- | --- |
| İnceleme listesindeki kart | `<h2>` İncelemeler (kartta başlık yok; yazar adı `<strong>`) | `<h3>` | `<h4>` |
| "Senin incelemen" kutusu (okuma görünümü) | `<h3>` Senin incelemen | `<h4>` | `<h5>` |
| Düzenleyicinin içi (inceleme formu, aynı kutuda) | `<h3>` Senin incelemen | `<h4>` | `<h5>` |
| Yorum | — | yorum profilinde başlık yok | — |

- **Gerekçe:** her yerde kural aynı: "üstteki başlığın bir altı". Sabit bir eşleme (her yerde
  `<h3>`/`<h4>`) "Senin incelemen" kutusunda belgedeki başlığı kutunun başlığıyla **aynı düzeye**
  çıkarırdı; her yerde `<h4>`/`<h5>` ise listede `<h2>`'den `<h4>`'e **atlardı**.
- **Uygulama:** `ReviewDoc` bir `headingBase` değeri alır (liste 3, kutu 4); düzenleyicide başlık
  eklentisinin çizimi aynı değerle kurulur. Belgede saklanan `level` her yerde 2 ya da 3'tür.
- **Kart başlık kazanırsa:** ileride kartlara bir başlık (ör. yazar adı `<h3>`) eklenirse liste de
  4'e iner; kural değişmez, yalnız `headingBase`. Test, çizilen düzeyin üstteki başlıktan tam bir
  fazla olduğunu iki yerde de denetler.

## 🚫 Kapsam dışı

Resim, tablo, sözdizimi renklendirme, canlı önizleme paneli, kullanıcı etiketleme; yorum düzenleme
ve yorumlara cevap; bağlantı önizlemesi; yazarken adresin kendiliğinden bağlantıya dönmesi (K3);
bağlantıların yönetici onayından geçmesi; Markdown ya da HTML olarak saklama ve aktarma; var olan
inceleme belgelerinin değiştirilmesi.

## 🗺️ Bölümler ve PR sırası

Beş yayın; her biri öncekinin canlıda doğrulanmasından sonra (sıra onaylandı, 2026-12-01).

| PR | İçerik | Canlıdaki kodla uyum |
| --- | --- | --- |
| **1 — Backend, genişletme (yeni düğümler KAPALI)** | Profilli doğrulayıcı; yeni düğümler tanımlı ama iki profilde de kapalı (karar 16); `comments.content_doc` kolonu; yorum ucu iki gövde kabul eder (`doc` ya da `content`); cevapta `doc`; bağlantı sınırı (karar 17); hız sınırı | Yalnız yeni kolon. Eski arayüz `content` göndermeye devam eder; sunucu onu belgeye çevirip ikisini de yazar. Yeni düğüm gönderen istek 400 alır. |
| **2 — Arayüz, çizim** | `ReviewDoc` yeni düğümleri ve bağlantıyı çizer (K4, K5); tanınmayan düğümün metni; yorum listesi belgeyi çizer | Yeni düğümleri henüz kimse saklatamaz; yalnız görünüm hazırlanır. |
| **2b — Backend, açma** | Tek değişiklik: profillerde yeni düğümler açılır. **PR 2 canlıda doğrulanmadan birleşmez.** | Çizebilen arayüz canlıda; saklanan her belge okunabilir. |
| **3 — Arayüz, düzenleyici** | Ortak düzenleyici bileşeni ve iki şema; yeni araç çubuğu düğmeleri; yorum formu; odakta yükleme | PR 2 ve 2b canlıda olduğu için yazılan her şey kabul edilir ve okunur. |
| **4 — Daraltma** | Belgesiz yorumların kalıcı çevirisi, `content_doc NOT NULL`, eski gövdenin reddi | PR 3 canlıda doğrulandıktan sonra; canlıdaki kod her yazımda belgeyi de yazıyor olur. |

PR 2b'yi atlamanın bedeli: PR 1 ile PR 2 arasındaki sürede isteği elle gönderen biri hiçbir arayüzün
çizemediği bir belge saklatabilirdi. PR 2b'nin kendisi birkaç satırdır; testleri PR 1'de yazılır
(açık profil doğrudan sınanır), PR 2b yalnız canlıdaki profili değiştirir.

## 🪜 Adımlar

### 1. Deney ve ölçüm (kod yazılmadan önce)

- Dört eklentinin pakete etkisi ayrı ayrı (gzip): başlık, satır içi kod, kod bloğu, bağlantı (kendi
  işaretimiz ve hazır eklenti). Sonuç K3'ü ve kabul kriteri 8'in sayısını kesinleştirir.
- Paketlerin sürüm yaşı (14 gün kuralı) ve `linkifyjs`'in lisansı ile yaşı (gerekirse).
- Eklentilerin JSON'a yazdığı öznitelikler: başlıkta yalnız `level` mi, kod bloğunda `language`
  kapatılabiliyor mu (17C'deki `PlainOrderedList` yöntemi).
- Odakta yükleme: düz alandan düzenleyiciye geçişte odak, imleç yeri ve yazılmış metin.
- Kayıt: spec'e, 17C adım 1'deki gibi.

### 2. Doğrulayıcı: profil ve yeni düğümler (PR 1)

```
doc         → blok+
paragraph   → text*
heading     → text*            attrs: {level: 2|3}        yalnız inceleme
codeBlock   → text*            metin işaretsiz, "\n" serbest  yalnız inceleme
blockquote  → blok+
bulletList, orderedList, listItem                           yalnız inceleme
text.marks  → bold | italic | spoiler | code | link{href}
```

- `Profile`: izin verilen düğümler, işaretler, `MaxTextLen` (inceleme 5000, yorum 2000), `MaxLinks`
  (inceleme 10, yorum 3).
- **Kapalı başlar (karar 16):** PR 1'de canlının kullandığı iki profil yeni düğümleri içermez
  (inceleme: bugünkü izin listesi; yorum: paragraf, alıntı, kalın, italik, spoiler). Açık hâlleri
  ayrı profil değerleri olarak tanımlıdır ve yalnız testler kullanır; PR 2b canlıdaki profilleri
  onlara çevirir. Kapalıyken yeni düğüm "bilinmeyen tür" ile aynı cevabı alır (400).
- **Bağlantı sayımı (karar 17):** bir bağlantı, aynı paragrafta art arda gelen ve aynı `href`'i
  taşıyan metin düğümlerinin bütünüdür (içinde bir kelime kalın diye iki sayılmaz). Sınır aşımı
  `ErrLimit`'tir; mesaj profilin adını ve sınırı söyler, istemcinin gönderdiği adresleri taşımaz.
- İşaretlerin kanonik sırası: `bold, italic, code, link, spoiler`. Komşu metinlerin birleşmesi
  bağlantıda `href`'e de bakar (aynı adres → tek düğüm).
- Adres kuralı (karar 9) `net/url` ile; kabul ve ret örnekleri ortak örnek dosyasına
  (`testdata/vectors.json`) girer, arayüz aynı dosyayla sınanır.
- `Doc.Text()` yeni düğümleri karar 11'e göre yazar.
- Var olan inceleme belgeleri: testte, bugünkü örnek dosyasındaki her geçerli belge yeni inceleme
  profilinden de geçer ve aynı kanonik çıktıyı verir.

### 3. Yorumlar: kolon ve iki gövde (PR 1)

```sql
ALTER TABLE comments
    ADD COLUMN content_doc jsonb
    CONSTRAINT comments_content_doc_is_object CHECK (content_doc IS NULL OR jsonb_typeof(content_doc) = 'object');

CREATE OR REPLACE VIEW visible_comments AS
SELECT * FROM comments WHERE deleted_at IS NULL;
```

- Görünüm yeniden kurulur ki yeni kolonu görsün (`CREATE OR REPLACE`, sona kolon eklemeye izin
  verir). Down önce görünümü eski kolon listesiyle kurar, sonra kolonu siler.
- `POST /api/books/{id}/comments`: `{doc}` ya da `{content}`; ikisi birlikte 400. `content` gelirse
  sunucu `FromPlain` ile belgeye çevirir. Her iki durumda `content` (düz metin) ve `content_doc`
  birlikte yazılır.
- Liste cevabı: `content` kalır, `doc` eklenir; belgesiz satırda okurken çevrilir (17C'deki geçici
  yol; daraltmada kalkar).
- Hız sınırı (karar 15).
- Migration testi (0019 kalıbı): eski kodun yorum ekleme sorgusu yeni şemada çalışır ve belgeyi boş
  bırakır; görünüm yeni kolonu döndürür; Down.

### 4. Çizim (PR 2)

- `ReviewDoc`: başlık (K4), satır içi kod, kod bloğu (`<pre><code>`, yatay kaydırılabilir ve
  klavyeyle odaklanabilir), bağlantı (K5, karar 9'un ikinci hattı), tanınmayan düğümün metni (karar 13).
- Spoiler içindeki bağlantı ve kod: spoiler kapalıyken metin de adres de sayfada yok (17C kuralı).
- Yorum listesi `doc`'u çizer. `ReviewDoc` bugün `ReviewSection` parçasında; yorumlar sayfanın
  kendisinde çizildiği için giriş paketine ne kadar eklendiği ölçülür ve yazılır.

### 5. Düzenleyici (PR 3)

- `ReviewRichEditor` → profil alan ortak bileşen; `extensions.ts`'te `reviewExtensions` ve
  `commentExtensions`. Tek parça, iki şema.
- Araç çubuğu: inceleme için Başlık 2, Başlık 3, Kod, Kod bloğu, Bağlantı eklenir; yorum için Kalın,
  İtalik, Spoiler, Kod, Bağlantı, Alıntı. Yazım kısayolları: `` `kod` ``, ```` ``` ````, `## `, `### `.
- Bağlantı: Ctrl+K ya da düğme küçük bir adres kutusu açar; adres istemcide de karar 9'la denetlenir;
  Esc kapatır ve odağı metne döndürür. Seçim boşsa adresin kendisi metin olur.
- Yorum formu: düz alan görünür; **odaklanınca** düzenleyici parçası istenir. Parça gelene kadar düz
  alan çalışır; gelince yazılan metin ve imleç düzenleyiciye taşınır. Parça gelmezse karar 14.
- Sayaç belgenin düz metnini sayar (2000); sunucuyla aynı örnek dosyası.

### 6. Daraltma (PR 4)

- Migration: belgesiz yorumlar SQL'de çevrilir (0020'deki çeviri; spoiler yok), `content_doc NOT
  NULL`. Çeviri `richtext.FromPlain`'e karşı sınanır. `content`, `created_at`, `updated_at` değişmez.
- Yorum ucu yalnız `doc` kabul eder; okurken çeviri yolu kalkar.
- Silinmiş (yumuşak) yorumlar da çevrilir: kolon bütün satırlar için zorunlu olur.

## ⚠️ Riskler

| Risk | Ne olur | Önlem |
| --- | --- | --- |
| **Görünüm kolonu dondurur** | `content_doc` eklenir ama `visible_comments` onu döndürmez; liste sorgusu derlenmez ya da belgeyi hiç okumaz | Görünüm aynı migration'da yeniden kurulur; migration testi görünümden okur. |
| **Mevcut 14 yorum** | Çeviri metni değiştirirse yorum bozulur | Çeviri 0020'de sınanan kuralın aynısı; daraltmadan önce Deploy şifreli yedek alır; test `FromPlain` ile karşılaştırır; yayından sonra 14 yorumun metni canlıda yeniden okunur. |
| **Migration numarası çakışması** | Faz 19 ile aynı numara ya da ters sıra; Deploy durur | K6: 19A'dan sonra; numara PR açılırken alınır. |
| **Paket boyutu** | Düzenleyici parçası büyür; `linkifyjs` gelirse daha da | Adım 1'de ölçüm; kabul kriteri 8 (en çok +10 kB gzip); K3. |
| **Giriş paketi** | Yorumları çizmek için `ReviewDoc` giriş paketine taşınır | Adım 4'te ölçülür; düzenleyicinin kendisi yine ayrı parçada kalır. |
| **Odakta yükleme** | Yükleme sürerken yazılan harfler kaybolur; odak kaybolur; ekran okuyucu alanın değiştiğini duymaz | Düz alan yükleme bitene kadar çalışır; geçiş E2E'de yavaşlatılmış ağla sınanır (17C'de görülen iki zamanlama yarışı burada daha olası). |
| **Bağlantı güvenliği** | `javascript:` adresi saklanır ve tıklanınca çalışır | Sunucuda izin listesi, çizimde ikinci kontrol, ham HTML yasağı (`check_raw_html`) yerinde; ret örnekleri ortak dosyada. |
| **Yanıltıcı bağlantı** | Metin "banka.com", adres başka | Bu sürümde çözülmüyor; `rel="ugc nofollow"` ve yönetici silmesi var. Açık risk olarak kayıtlı. |
| **Spam** | Bağlantı yorum spam'ini çeker | Hız sınırı (karar 15), `nofollow ugc`. Yeterli olmazsa bağlantılı yorumun onaya düşmesi ayrı iş. |
| **Eski sekme** | Yeni düğümü bilmeyen arayüz içeriği atlar | Karar 13, düzenleyiciden önce yayınlanır (PR 2). |
| **Başlık sırası ve kod bloğu** | axe `heading-order`, `scrollable-region-focusable` ihlalleri | K4; kod bloğu `tabindex="0"` ve etiketli; axe iki profilde de koşar. |
| **Canlı kontrol kalıntısı** | Canlı senaryo yorum yazarsa: yorum yalnız yumuşak silinir, hesap silinince satır sahipsiz kalır | `live-check.sh` temizliği geçici hesapların yorumlarını hesaplardan **önce** kalıcı siler; "kendi verisini silmeyen senaryo eklenmez" kuralı korunur. |

## 🧪 Test planı

- **Yayın güvenliği:** canlının kullandığı profiller PR 1'de dört yeni düğümün her birini reddeder
  (ayrı test); açık profiller aynı belgeleri kabul eder. PR 2b'de bu testin beklentisi tersine döner:
  kapı yanlışlıkla erken açılırsa PR 1'in testi kırılır.
- **Bağlantı sınırı:** yorumda 3 kabul, 4 ret; incelemede 10 kabul, 11 ret; biçimli tek bağlantı bir
  sayılır; hata mesajı sınırı söyler ve adres içermez.
- **Başlık düzeyi (K4):** listede ve "Senin incelemen" kutusunda çizilen düzey, üstteki sayfa
  başlığından tam bir fazladır.
- **Doğrulayıcı (birim):** profil başına izin ve ret tablosu; öznitelik adı ve değeri; adres kabul ve
  ret örnekleri; kod bloğunda satır sonu; kanonik sıra ve birleşme; eski belgelerin değişmeden
  geçmesi. Örnekler ortak dosyada, arayüz testleri aynı dosyayı okur.
- **Migration (gerçek Postgres):** genişletme ve daraltma ayrı ayrı; canlıdaki kodun sorgu metinleri;
  görünüm; çeviri `FromPlain`'e karşı; mutasyonla testin yakaladığı doğrulanır.
- **API:** iki gövde, ikisi birlikte 400, 2000 sınırı, yorum profiline başlık gönderme, hız sınırı.
- **Arayüz (vitest):** çizim her düğüm için; kapalı spoiler'da bağlantı adresinin DOM'da olmaması;
  geçersiz `href`'in bağlantısız çizilmesi; sayaç.
- **E2E (Playwright):** yorum yaz (kalın, kod, bağlantı, spoiler) → listede gör; parça odaktan önce
  inmez, odakta bir kez iner; yavaş ağda yazılan metin korunur; incelemede başlık ve kod bloğu;
  klavyeyle bağlantı ekleme (Ctrl+K, Esc); axe iki formda ve iki listede.
- **Canlı kontrol:** yorum senaryosu eklenir (yaz → ziyaretçi olarak oku → temizlik).
- **Ölçüm:** paket boyutları her PR'da spec'e yazılır.

## ✅ Kabul kriterleri

Issue [#146](https://github.com/mtgezgin/BookHub/issues/146)'daki on bir kriter. Sayı taşıyanlar:
2000 karakter (kriter 3), düzenleyici parçası en çok +10 kB gzip (kriter 8; adım 1'deki ölçümden
sonra kesinleşir), mevcut 14 yorumun aynı metinle okunması (kriter 2), bağlantı sınırları 3 ve 10
(kriter 11). Kriter 10 yayın güvenliğidir: PR 2b canlıya çıkana kadar yeni düğüm taşıyan her yazım
400 alır.

## ✅ Tamamlanma

(Yayınlardan sonra doldurulur.)
