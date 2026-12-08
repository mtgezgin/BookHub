# Faz 19 — Yazarlar ve edebiyatlar

> Durum: ✅ **19A canlıda** (2026-12-02, PR [#149](https://github.com/mtgezgin/BookHub/pull/149); canlı doğrulama aynı gün) · ✅ **19B canlıda** (backend: PR [#151](https://github.com/mtgezgin/BookHub/pull/151), 2026-12-03; arayüz: PR [#168](https://github.com/mtgezgin/BookHub/pull/168), 2026-12-07; Live check'in edebiyat senaryosu canlıda yeşil) · ✅ **19C canlıda** (PR [#170](https://github.com/mtgezgin/BookHub/pull/170), 2026-12-08) ·
> [ROADMAP](../ROADMAP.md) · Backlog: [FEATURE_REQUESTS](../FEATURE_REQUESTS.md) CAT-05, DISC-06, DISC-05 ·
> Issue: [#144](https://github.com/mtgezgin/BookHub/issues/144) · İlgili:
> [phase-16](phase-16-works-editions.md) (genişlet → daralt örneği),
> [phase-16b](phase-16b-search.md) (`search_fold`), [phase-16c](phase-16c-catalog-queries.md) (ölçüm yöntemi)
>
> Numara: 18, "Katkı döngüsü ve hesap" için ayrılmış durumda; bu faz 19 adını alır.

## 🎯 Amaç

Yazarı kitabın içindeki bir metin olmaktan çıkarıp **ayrı bir kayıt** yapmak; okurun bir yazarın
bütün kitaplarını ve bir edebiyatın (Rus, Türk, Fransız…) yazarlarını tek yerde gezebilmesi. Canlı
veri ve bugünkü API bozulmadan, genişlet → yayınla → daralt sırasıyla.

## 🔍 Başlangıç durumu (2026-12-01'de bakıldı)

- Yazar bugün `books.author` (`text NOT NULL`, [0001](../../backend/migrations/0001_books_genres.sql)).
  Canlıda 53 kitap, 45 farklı yazar metni var. Üçü ortak yazarlı ve virgülle yazılmış:
  `Alan Donovan, Brian Kernighan`, `Andrew Hunt, David Thomas`,
  `Erich Gamma, Richard Helm, Ralph Johnson, John Vlissides`. Yani 45 metin 50 kişiye karşılık geliyor.
- `books.author`'ı okuyan yerler: arama belgesi (`book_search`, 0014'teki tetikleyici
  `UPDATE OF title, author…` ile yeniler), `book_view`, kitap JSON'u (`author` alanı), arayüzde kart,
  detay, kitaplık, moderasyon ve öneri formu (10 dosya).
- Yazarı yazan yerler: okurun önerisi (`POST /api/books/suggestions`, serbest metin), yöneticinin
  kitap eklemesi ve düzeltmesi (`POST` / `PATCH /api/admin/books`).
- Yazar ya da edebiyat sayfası, yönetim ekranı yok. Yönetim arayüzünde yalnız moderasyon sayfası var;
  tür ve baskı yönetimi yalnız API ile yapılıyor.

## 🧠 Yeni kavramlar

- **Varlık çıkarma (bir metni tabloya taşımak):** aynı değer birçok satırda tekrar ediyorsa ve
  onun hakkında söylenecek başka şeyler varsa (biyografi, edebiyat), o değer kendi tablosunu ister.
  Bedeli: her okuma bir birleştirme, her yazma bir eşleme sorusu ("bu metin hangi kayıt?").
- **Çoka çok ilişki ve sıra:** bir kitabın birden çok yazarı, bir yazarın birden çok kitabı olur;
  aradaki tablo (`book_authors`) ilişkinin kendi bilgisini de taşır (kapaktaki yazar sırası).
- **Türetilmiş kopya (denormalizasyon):** `books.author` metni silinmez; yazar kayıtlarından
  üretilen bir kopya olarak kalır. Okuması bedava, tutarlılığı tek bir yazma yolunun sorumluluğu.
  17C'de `reviews.body` için verilen kararın aynısı.
- **Takma ad / yazım çeşidi:** "Dostoyevski", "Dostoyevsky", "Dostoevsky" aynı kişidir. Kimlik
  kayıtta, yazımlar ayrı bir tabloda durur; eşleme `search_fold` üzerinden yapılır.

## 🎨 Kararlar (onaylandı, 2026-12-01)

Dört ana karar **K1–K4**; gerisi onlardan çıkıyor.

| # | Konu | Öneri | Neden | Öteki yol |
| --- | --- | --- | --- | --- |
| **K1** | Edebiyat neye bağlanır | **Yazara**, yazar başına en çok bir edebiyat (boş olabilir) | 50 yazarın hepsinde tek cevap var; teknik kitap yazarlarında boş kalır. Kitap düzeyinde bağlamak her kitap için ayrı veri girişi demek. | Kitaba da bağlamak (iki dilde yazan yazarlar: Nabokov, Beckett). Kapsam dışına aldım; şema sonradan `books.literature_id` eklemeye engel değil. |
| **K2** | `books.author` metni | **Kalır**, yazar kayıtlarından üretilir (adlar sırayla, `, ` ile) | Arama belgesi, `book_view`, kart ve kitaplık hiç değişmez; daraltmada kolon silinmez. Yazar adı düzeltilince kitaplarının metni aynı işlemde yeniden yazılır. | Kolonu silip her okumada birleştirmek: arama tetikleyicisi, görünüm ve bütün liste sorguları yeniden yazılır; kazancı yok. |
| **K3** | Okurun önerdiği yazar adı | Öneri serbest metin kalır. Sunucu metni virgülden böler ve her adı kayıtlı adlarla/yazımlarla `search_fold` üzerinden **tam** eşler. Eşleşmeyen ad varsa kitap **onaylanamaz**: yönetici önce var olan bir yazarı seçer ya da yenisini açar. | "Yayındaki her kitap en az bir yazara bağlı" kriterini korur; okuru yazar aramaya zorlamaz. Benzerlik (bulanık) eşlemesi yanlış kişiye bağlayabilir, o yüzden yok. | Öneri formunda yazar seçtirmek: okur için fazla adım, olmayan yazarı yine yazması gerekir. |
| **K4** | Yazar ve edebiyat süzgeci nerede | Yazarın kitapları **yazar sayfasında**, edebiyatın kitapları ve yazarları **edebiyat sayfasında** listelenir. Katalogda (`/api/books`) yazar ve edebiyat süzgeci **yok**. | Katalog sorguları tür × sıra için ayrı ayrı yazılı (16c, ölçülerek). İki süzgeç daha eklemek sorgu sayısını dörde katlar. DISC-05'in "katalogda yazar süzgeci" kapsamı yazar sayfasıyla karşılanır. | Katalog süzgeci: tür + edebiyat birlikte süzmek gerçekten istenirse ayrı iş. |
| 5 | Yazımlar | `author_names (author_id, name, name_fold UNIQUE)`; yazarın asıl adı da burada bir satır | Eşleme tek tabloda, tek index'te. `name_fold` benzersiz: aynı yazım iki kişiye ait olamaz. | — |
| 6 | Yazar birleştirme (iki kayıt aynı kişi çıkarsa) | İlk kapsamda **yok** | Yazarı yalnız yönetici açar ve açmadan önce eşleme yapılır; çift kayıt ancak yönetici hatasıyla oluşur. | Gerekirse ayrı iş. |
| 7 | Arama | Bugünkü gibi `books.author` üzerinden; yazımlar (takma adlar) arama belgesine **girmez** | Kabul kriteri "arama yazar adını eskisi gibi bulur". Yazımları aramaya katmak arama belgesinin tetikleyicisini değiştirir; ayrı iş. | — |
| 8 | Herkese açık JSON | `author` alanı kalır; kitap **detayına** `authors: [{id, name, slug}]` eklenir (liste uçlarına değil; adım 2 kaydı) | Eski arayüz yayın sırasında bozulmaz (API ve web ayrı yayınlanıyor). | — |
| 9 | Kim yönetir | Yazar ve edebiyat kayıtlarını yalnız yönetici, API ile; yönetim ekranı yalnız moderasyondaki yazar eşleme adımı için | Tür ve baskıda da ekran yok; demo verisi migration ile gelir. | Tam yönetim ekranı: ayrı iş. |
| 10 | Demo verisi | Edebiyatlar ve yazar–edebiyat atamaları, kısa biyografiler migration ile (0009 ve 0012'deki gibi; ad eşleşirse uygulanır) | Canlı veritabanına başka yoldan veri giremiyor. | — |

## 🚫 Kapsam dışı

- Kitap düzeyinde edebiyat; bir yazara birden çok edebiyat.
- Yazar birleştirme aracı; yazar fotoğrafı; doğum/ölüm tarihi.
- Katalogda yazar ya da edebiyat süzgeci; yazımların aramaya katılması.
- Yazar ve edebiyat yönetim ekranları (moderasyondaki eşleme adımı dışında).
- Okurun yazar önermesi ya da yazar bilgisini düzeltmesi.

## 🗺️ Bölümler

Üç yayın; her biri öncekinin canlıda doğrulanmasından sonra.

- **19A — Yazar kaydı (genişletme).** Tablolar, mevcut kitapların taşınması, okuma API'si, yazar
  sayfası, kitap detayında yazar bağlantıları ve "Yazarın diğer kitapları" şeridi, yönetici uçları,
  moderasyonda yazar eşleme.
- **19B — Edebiyatlar.** Tablo, `authors.literature_id`, demo verisi, edebiyatlar listesi ve
  edebiyat sayfası, yazar ve kitap sayfasından bağlantı.
- **19C — Daraltma.** Yönetici kitap eklerken ve düzeltirken serbest `author` metni kabul edilmez,
  yalnız yazar kimlikleri; "yazarsız yayında kitap" veritabanında da engellenir.

## 🪜 19A — adımlar

### 1. Şema ve taşıma (migration `0021`)

```sql
CREATE TABLE authors (
    id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name       text NOT NULL,
    slug       text NOT NULL UNIQUE,
    bio        text NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE author_names (
    author_id bigint NOT NULL REFERENCES authors (id) ON DELETE CASCADE,
    name      text NOT NULL,
    name_fold text NOT NULL UNIQUE          -- search_fold(name)
);
CREATE TABLE book_authors (
    book_id   bigint NOT NULL REFERENCES books (id) ON DELETE CASCADE,
    author_id bigint NOT NULL REFERENCES authors (id) ON DELETE RESTRICT,
    position  smallint NOT NULL,            -- kapaktaki sıra, 1'den
    PRIMARY KEY (book_id, author_id),
    UNIQUE (book_id, position)
);
CREATE INDEX book_authors_author_idx ON book_authors (author_id, book_id);
```

- **Taşıma:** yayına girmiş her kitabın (`APPROVED`, `ARCHIVED`) `author` metni virgülden bölünür;
  `search_fold`'u aynı olan adlar tek yazardır. `books.author`'a **dokunulmaz**. Taşıma yeniden
  çağrılabilir bir fonksiyondur (`backfill_book_authors()`; adım 4 kaydı).
- **Slug:** `search_fold(name)`'in boşlukları tire olmuş hâli (`fyodor-dostoyevski`). Çakışırsa
  sonuna sayı. Kuralın Go'daki karşılığıyla aynı sonucu verdiği testte karşılaştırılır (0020'deki
  yöntem).
- **Geriye uyum:** yalnız yeni tablolar; canlıdaki kod onları bilmez ve çalışmaya devam eder.
  Taşıma ile yeni kodun yayını arasındaki birkaç dakikada eski kodla eklenen kitap yazarsız kalır:
  bekleyen öneriyse onay kuralı (adım 3) yakalar; yöneticinin doğrudan eklediği kitap için taşıma
  daraltma migration'ında bir kez daha koşar (19C adım 1).
- **Bölme riski:** adında virgül olan tek kişi ("Brooks, Frederick P.") iki kişiye bölünür.
  Canlıdaki 45 metinde böyle bir yazım yok (bakıldı); test bu durumu belgeler, taşıma onu çözmez.

#### Adım 1 — kayıt (2026-12-01)

- **Yazıldı:** `backend/migrations/0021_authors.sql`,
  `backend/internal/database/migrate_0021_integration_test.go`.
- **Taslaktan sapmalar:**
  - **Yalnız yayına girmiş kitaplar taşınır**, bütün statüler değil. Bekleyen ve reddedilen
    önerilerdeki yazar metni kimsenin bakmadığı okur metnidir; ondan kayıt açılsaydı sonraki
    öneriler o kayıtlarla eşleşirdi (K3'ü delerdi). Arşivdeki kitaplar taşınır: yayına girmişlerdi ve
    geri alınınca doğrudan yayına dönerler.
  - `author_names`'in birincil anahtarı `name_fold` (taslakta ayrı `UNIQUE`'ti); `author_id` index'li.
  - Slug SQL'de `lower()` kullanmaz: Türkçe yerel ayarlı veritabanında `lower('I')` `ı` verirdi.
    Büyük harfler `translate` ile iner.
  - Slug çakışması için döngü gerekti (bir yazarın adresi öncekilere bağlı), o yüzden taşıma bir
    `DO` bloğunda (PL/pgSQL); goose'ta `StatementBegin` / `StatementEnd` ile.
- **Sınandı:**
  - `TestMigration0021Authors`: 14 kitap (ortak yazarlı, aynı yazarın iki kitabı, yalnız büyük harf
    farkı, aynı kitapta iki kez geçen ad, boş parçalar, slug çakışması, Latin olmayan ad, arşiv,
    bekleyen, reddedilen). Slug `slug.Make` ile karşılaştırılıyor. Canlıdaki kodun kitap ekleme
    sorgusu 0021'den sonra çalışıyor. Kısıtlar ve Down.
  - Mutasyon: sekiz bilerek konmuş hatanın sekizi de yakalandı (arşiv taşınmaz, bekleyen taşınır,
    yazım son kitaptan, `ł` haritada yok, birleşik işaret atılmaz, sıra ters, `ß` → `s`, yedek ad).
  - Yerel demo verisinde (94 kitap, 71'i yayında; yazar metinleri canlıdakiyle aynı 45 metin) taşıma
    bir işlem içinde koşulup geri alındı: 50 yazar, 76 bağ, yazarsız yayında kitap 0, yazar
    kayıtlarından yeniden üretilen metin her kitapta `books.author` ile aynı, sayı almış slug yok.
  - `internal/database` paketi yeşil; lint temiz.
- **Belgelenen sınır:** adında virgül olan tek kişi ikiye bölünür (testte `Brooks, Frederick P.`).
- **Sınanmadı:** canlı veritabanında taşıma (yayında görülecek: 50 yazar bekleniyor; okuma uçları
  adım 2'de geldiği için bu adım tek başına yayınlanırsa dışarıdan yalnız Deploy günlüğü görülür).

### 2. `internal/authors` ve okuma uçları

- `GET /api/authors/{slug}` → `{id, name, slug, bio, book_count}`; yoksa 404.
- `GET /api/authors/{slug}/books?limit&offset` → kitap sayfası (yalnız yayındakiler; en yeni önce,
  `id` ikincil anahtar). Sorgu 16c'deki "önce kimlik, sonra görünüm" kalıbında.
- Kitap detayına `authors` (kapaktaki sırayla).
- Yayında kitabı olmayan yazarın sayfası 404 (onaylanmamış önerinin yazarı sızmasın).

#### Adım 2 — kayıt (2026-12-01)

- **Yazıldı:** `backend/sql/queries/authors.sql` (üç sorgu), `internal/authors` (yalnız okuma;
  service katmanı yok), `cmd/api/authors.go`, `books.Repository.Authors`, kitap detayında `authors`.
- **Taslaktan sapma:** `authors` yalnız **detayda**, liste uçlarında yok. Kartlarda yazar adı bağlantı
  değil (karar: iç içe bağlantı olmaz), yani listede kimse okumayacaktı; baskılardaki kuralın aynısı
  ("liste uçları şişmesin"). Katalog, arama, kitaplık ve en iyi puanlılar cevapları hiç değişmedi.
- **Davranış:**
  - `GET /api/authors/{slug}`: yazar ve `book_count` (yalnız yayındaki kitaplar). Yayında kitabı
    olmayan yazar, olmayan adres ve kalıba uymayan adres aynı cevabı alır: 404 `not_found`.
  - `GET /api/authors/{slug}/books`: katalogla aynı zarf (`items`, `total`, `limit`, `offset`); toplam
    ayrıca sayılmaz, yazarın `book_count`'udur. En yeni önce, `id` ikincil anahtar.
  - Yazar kaydına bağlanmamış kitabın detayında `authors` boş dizidir; `author` metni yine doludur.
- **Sınandı:**
  - Birim (sahte depo): 200 ve alan sözleşmesi, 404'ün üç yolu (kalıba uymayan adres sorguya
    gitmeden), 500'de ham hatanın sızmaması, sayfa parametrelerinin depoya gidişi, boş sayfada `[]`,
    geçersiz `limit` 400. Detay sözleşme testine `authors` eklendi.
  - Entegrasyon (gerçek Postgres): yalnız yayındaki kitaplar sayılır ve listelenir (bekleyen ve
    arşivdeki değil), sıra ve sayfalama, yalnız bekleyen kitabı olan yazar "yok"; kitabın yazarları
    ada ya da kimliğe göre değil kapak sırasıyla.
  - Backend testleri 23 pakette yeşil, lint temiz; sqlc CI ile aynı sürümle üretildi (1.31.1).
  - Yerelde API demo verisiyle çalıştırıldı (0021 gerçekten uygulandı: 50 yazar, 76 bağ):
    `/api/authors/oguz-atay` 2 kitap; Dostoyevski'nin kitapları sayfalı; dört yazarlı kitabın
    detayında dört yazar kapak sırasıyla; olmayan ve kalıba uymayan adres 404; `limit=0` 400.
- **Sınanmadı / sonraya kalan:** 500 bin kitapta ölçüm (adım 5); arayüz (adım 4).

### 3. Yazma yolu: tek yerden

- `books.SetAuthors(ctx, tx, bookID, authorIDs)`: `book_authors`'ı yazar ve `books.author` metnini
  **aynı transaction'da** yeniden üretir. Kitap–yazar ilişkisine dokunan başka kod olmaz.
- Öneri (`POST /api/books/suggestions`): metin kalır; adların hepsi kayıtlıysa kitap hemen bağlanır
  (K3; kısmi bağlama yok, adım 3 kaydı).
- Onay (`POST /api/admin/books/{id}/approve`): kitaba hiç yazar bağlı değilse ya da metindeki
  adlardan biri bile bağlanmamışsa 409 `authors_required`.
- Yönetici uçları: `POST /api/admin/authors`, `PATCH /api/admin/authors/{id}` (ad, biyografi, slug,
  yazımlar), `PUT /api/admin/books/{id}/authors {author_ids}`. Ad değişince o yazarın kitaplarının
  `author` metni aynı işlemde yenilenir (arama belgesi tetikleyiciyle kendiliğinden güncellenir).
- `POST` / `PATCH /api/admin/books`: `author` metni bu yayında hâlâ kabul edilir ve K3'teki gibi
  eşlenir; `author_ids` de kabul edilir. İkisi birlikte 400.

#### Adım 3 — kayıt (2026-12-02)

- **Yazıldı:** `internal/authors/write.go` (eşleme, bağlama, yazar açma), `internal/authors/service.go`
  (yönetici yazımları), `moderation.Service`'te öneri, ekleme, düzeltme ve onayın yazar bağlantısı,
  `cmd/api/authors_admin.go` (dört uç), `authors.sql`'e yazma sorguları.
- **Kural tek cümleyle:** okurun yazdığı addan yazar doğmaz; yöneticinin yazdığı addan doğar.
  - **Okur önerisi:** metindeki adların **hepsi** kayıtlıysa kitap hemen bağlanır ve metin
    kayıtlardaki yazıma döner ("ORHAN KEMAL" → "Orhan Kemal"). Biri bile kayıtlı değilse **hiçbiri**
    bağlanmaz, metin okurun yazdığı hâliyle kalır.
  - **Onay ve arşivden dönüş:** kitap bağsızsa metin bir kez daha eşlenir (yönetici arada yazarı
    açmış olabilir); hâlâ kayıtlı olmayan ad varsa 409 `authors_required`, hiçbir şey değişmez.
  - **Yöneticinin doğrudan eklemesi ve yazar metnini düzeltmesi:** kayıtlı olmayan her ad için yazar
    açılır, kitap hepsine bağlanır; açılan yazarlar denetim kaydında (`authors_created`).
  - **Yazar adı değişince:** yazarın geçtiği bütün kitapların metni aynı işlemde yenilenir; eski
    yazım yazarda kalır (eski adla gelen öneri yine onunla eşleşir).
- **Taslaktan sapmalar:**
  - **Kısmi bağlama yok** (taslak: "eşleşen adlar hemen bağlanır"). Metin "A, B" derken kayıtlar
    yalnız A'yı gösterseydi metin ile kayıtlar ayrışırdı; K2'nin sözü tutulamazdı.
  - **Yönetici yazar metni yazınca yazar açılır** (taslakta yalnız "eşlenir" yazıyordu). Aksi hâlde
    yöneticinin yeni yazarlı bir kitap eklemesi iki istek isterdi ve yayına yazarsız kitap girebilirdi.
    Yönetici metni yazarak ada kefil olmuş sayılır.
  - **Yazar adında virgül yasak** (400). Virgül yazar metninde adları ayırır; virgüllü ad metne
    yazılıp geri okununca iki kişiye bölünürdü.
  - **Yazım (takma ad) ekleme ucu yok.** Bir yazara ikinci yazım, adı değiştirince (eskisi kalır)
    eklenir; ayrı bir "yazım ekle" ucu gerekirse 19B'de.
  - **`author` ile `author_ids` birlikte** kitap ekleme ve düzeltme gövdesine eklenmedi: kitabın
    yazarlarını seçmek ayrı uçtur (`PUT …/authors`). Daraltmada (19C) kitap gövdesi buna göre değişir.
- **Yeni uçlar (hepsi yalnız yönetici):**
  - `POST /api/admin/authors` `{name, slug?, bio?}` → 201. Aynı ad (yalnız yazımı farklı olsa da) 409
    `author_exists`. Adres verilmezse addan türetilir, doluysa numaralanır; verilirse çakışma 409.
  - `PATCH /api/admin/authors/{id}`, `GET /api/admin/authors?q=` (en çok 20 yazar; yazım
    çeşitlerinde de arar), `PUT /api/admin/books/{id}/authors {author_ids}` (sıra = kapak sırası).
  - Kitabın yönetici görünümüne `authors` ve `unmatched_authors` (bağsız kitabın metnindeki kayıtlı
    olmayan adlar) eklendi; moderasyon ekranı bunu kullanacak.
- **Sınandı:**
  - Entegrasyon (gerçek Postgres): öneri → onay 409 → yazar açılınca onay; farklı yazımla eşleşme;
    kısmi eşleşmede bağsız kalma; yönetici eklemesinde ve düzeltmesinde yazar açma ve yeniden
    bağlama; yazarları elle seçme (sıra, yinelenen kimlik, olmayan yazar, boş liste, olmayan kitap);
    arşivden dönüş; yazar açma (ad çakışması, adres numaralama, geçersiz adlar); ad değişimi (tek ve
    ortak yazarlı kitabın metni, eski yazımın kalması, kanca); arama.
  - Birim (sahte servis): dört ucun doğrulaması, hata haritası, yetki (okur 403, girişsiz 401); yeni
    rotalar "korunan yönetici rotaları" listesine eklendi.
  - **Mutasyon:** yazma yoluna bilerek konan 14 hatanın 14'ü yakalandı (kısmi bağlama, onayın yazar
    istememesi, okur önerisinin yazar açması, metnin üretilmemesi, ad değişiminin kitaplara
    yansımaması, başkasının adının alınabilmesi, virgüllü ad, kancanın çağrılmaması…).
  - Backend testleri bütün paketlerde yeşil, lint temiz. Yeni onay kuralı iki eski testi kırdı
    (yazarı kayıtlı olmayan öneriyi onaylıyorlardı); yazarı önce açacak şekilde güncellendi.
- **Bu adım tek başına yayınlanamaz:** moderasyon ekranı henüz yazar çözmeyi bilmiyor. Yeni yazarlı
  bir öneride "Onayla" 409 alır ve ekran bunu genel bir hata olarak gösterir; E2E'deki
  `moderation.spec.ts` da bu yüzden kırılır (koşulmadı; adım 4 ekranı ve senaryoyu birlikte getirir).
- **Sınanmadı:** tarayıcıda akış (adım 4); iki yöneticinin aynı anda aynı adı açması (kod kısıt
  ihlalini 409'a çeviriyor, yarışın kendisi sınanmadı).

### 4. Arayüz

- `/authors/:slug`: ad, biyografi, kitapları (kart ızgarası, sayfalı).
- Kitap detayı: her yazar adı kendi sayfasına bağlantı; "Yazarın diğer kitapları" şeridi (en çok 6,
  bu kitap hariç; tek yazarlıysa "tümü" bağlantısı yazar sayfasına). Kartlarda ad bağlantı olmaz
  (kartın tamamı zaten kitaba bağlantı; iç içe bağlantı erişilebilirlik hatası).
- Moderasyon: bekleyen öneride eşleşmeyen adlar görünür; her biri için "var olan yazarı seç" ya da
  "yeni yazar aç". Hepsi çözülmeden "Onayla" kapalı.

#### Adım 4 — kayıt (2026-12-02)

- **Yazıldı:** `pages/Author.tsx` (`/authors/:slug`), `components/AuthorLinks.tsx` (yazar bağlantıları
  ve "Yazarın diğer kitapları" şeridi), `pages/admin/AuthorResolver.tsx` (yazar çözme diyaloğu),
  veri katmanı (`types.ts`, `client.ts`, `queries.ts`, `adminQueries.ts`), `e2e/moderation.spec.ts`.
- **Davranış:**
  - **Yazar sayfası:** ad, kitap sayısı, biyografi (düz metin olarak basılır), kitaplar 24'erli
    sayfalarla. Olmayan yazar "Yazar bulunamadı" ekranı. Adres paylaşılabilir.
  - **Kitap sayfası:** her yazar adı kendi sayfasına bağlantı, kapaktaki sırayla. Yazar kaydı yoksa
    (ya da yayın sırasında eski API alanı göndermiyorsa) yazar metni bağlantısız yazılır.
  - **"Yazarın diğer kitapları":** bu kitap hariç en çok altı kitap ve yazar sayfasına bağlantı.
    Ortak yazarlı kitapta şerit ilk yazar içindir ve başlık adını taşır. Yazarın başka kitabı yoksa
    ya da sorgu başarısızsa bölüm çizilmez (yardımcı içerik; "aynı türden kitaplar"daki kural).
  - **Moderasyon:** onay (ve arşivden dönüş) 409 `authors_required` alırsa hata kutusu yerine diyalog
    açılır. Kayıtlı olmayan adlar listelenir; her biri "Yeni yazar olarak aç" ile açılır ya da
    yönetici var olan yazarları arayıp sırayla seçer. Adlar hazır olunca diyalogdaki "Onayla" çalışır.
    Diyalog ancak onay geri çevrilince açılır: kuyrukta her satır için ayrı istek atılmaz.
- **Bulunan ve düzeltilen boşluk — demo verisi yazarsız kalıyordu.** `make demo-seed` kitapları
  migration'lardan **sonra** ekliyor; CI'ın E2E işinde ve taze yerel kurulumda 0021'in taşıması onları
  görmüyordu (canlıda sorun yok: orada kitaplar migration'dan önce var).
  - 0021'deki taşıma bir **fonksiyona** çevrildi: `backfill_book_authors()`. Yazar kaydına bağlı
    olmayan, yayına girmiş kitapları bağlar ve bağlanan kitap sayısını döner; yeniden çağrılabilir,
    bağlı kitaba ve var olan yazara dokunmaz.
  - Üç çağıran: migration'ın kendisi, `make demo-seed`, ve daraltma migration'ı (19C; ardından
    fonksiyonu siler). Uygulama kodu çağırmaz.
  - **0021 değişti** (senin okuduğun hâlinden sonra): kurallar aynı, `DO` bloğu `CREATE FUNCTION` +
    `SELECT` oldu; "yalnız bağsız kitaplar" ve "yazar yoksa aç" koşulları eklendi. Migration henüz
    yayına çıkmadı. Teste "ikinci çağrı hiçbir şey yapmaz; sonradan eklenen kitap var olan yazarla
    eşleşir" eklendi; sekiz mutasyon yine yakalandı.
- **Sınandı:**
  - Arayüz birim testleri: 34 dosyada 565 test yeşil (17 yeni: yazar sayfası 7, kitap sayfası 5,
    moderasyon diyaloğu 5); typecheck temiz.
  - Backend: 23 pakette yeşil (gerçek Postgres ve Redis), lint temiz.
  - **Yerel E2E 22/22** (tam yığın, gerçek tarayıcı). Güncellenen moderasyon senaryosu: okur kayıtlı
    olmayan bir yazarla öneriyor → yönetici "Onayla" → diyalog → "Yeni yazar olarak aç" → "Onayla" →
    ziyaretçi kitabı buluyor → yazar bağlantısı → yazar sayfası (1 kitap; aynı yazarla önerilip
    reddedilen kitap sayılmıyor) → sayfayı yeniliyor → kitaba dönüyor → olmayan yazar adresi.
    Diyalogda ve yazar sayfasında axe (WCAG 2.1 A/AA) ihlalsiz.
  - Yerel yığında demo verisi: 51 yazar, yayında yazarsız kitap 0, yazar kayıtlarından üretilen metin
    her kitapta `books.author` ile aynı. Tarayıcıda gözle: kitap sayfasında yazar bağlantısı, yazar
    sayfası, "Yazarın diğer kitapları" şeridi; konsolda hata yok.
- **Paket boyutu (gzip):** giriş paketi 109,07 → 109,88 kB (+0,81; yazar sayfası ve şerit), moderasyon
  parçası 2,29 → 3,45 kB (+1,16; diyalog). Düzenleyici parçası değişmedi.
- **Sınanmadı:** ekran okuyucuyla gerçek kullanım (erişilebilirlik ağacı ve axe sınandı); diyalogdaki
  "var olan yazarı seç" yolu gerçek tarayıcıda (birim testinde sınandı, E2E "yeni yazar" yolunu
  izliyor); 500 bin kitapta ölçüm ve canlı kontrol senaryosu (adım 5).

### 5. Testler ve ölçüm

- Migration testi (0019 ve 0020 kalıbı): ortak yazarlı kitap, aynı yazarın iki kitabı, yalnız büyük
  harf farkı olan iki yazım, slug çakışması; canlıdaki kodun kitap ekleme sorgusu 0021'den sonra
  çalışır.
- Servis: `SetAuthors` metni ve ilişkiyi birlikte yazar; ad değişimi kitaplara yansır; onay kuralı.
- E2E: öneri → moderasyonda yazar eşleme → onay → yazar sayfası → kitap.
- Canlı kontrol senaryosuna yazar sayfası eklenir (salt okunur; kendi verisini silme kuralı bozulmaz).
- **Ölçüm:** yazarın kitapları sorgusu 500 bin kitaplık deney verisinde, index kullandığı planla
  birlikte (16c yöntemi).

#### Adım 5 — kayıt (2026-12-02)

- **Yazıldı:** `frontend/e2e-live/author.spec.ts` (canlı kontrol senaryosu), `make authors-check`
  (tutarlılık sorgusu); ölçümün bulduğu iki sorgu düzeltmesi (`authors.sql`: `MatchAuthorNames`,
  `ListBooksByAuthor`; sqlc yeniden üretildi, Go kodu değişmedi).
- **Ölçüm verisi:** 500 bin kitaplık deney veritabanının kopyası (`bookhub_authors_lab`; yerel Postgres
  16), `0014`–`0021` uygulanarak. 500.033 kitap, 460.041'i yayında; 51.980 farklı yazar metni, ortak
  yazarlı kitap yok. Yazar başına kitap: ortanca 6, yüzde 99'luk 53, en çok 3.113.
- **Taşıma (`backfill_book_authors()`), 500 bin kitapta:** 17,4 sn; 51.856 yazar, 470.148 bağ; yayına
  girmiş yazarsız kitap 0; ikinci çağrı 0 kitap bağladı. Tablolar: `book_authors` 23 MB, üç index'i
  14 + 14 + 19 MB. Canlıda 53 kitap var; süre orada ölçülemeyecek kadar kısa olur.
  - **183 kitapta üretilen metin `books.author`'dan farklı** (124 yazım çifti; örnek: "Mehmet Cıcek" ile
    "Mehmet Çiçek" tek yazar oldu, kayda geçen ad küçük kimlikli kitaptaki yazım). Tasarım gereği:
    `search_fold`'u aynı olan adlar tek yazardır ve taşıma metne dokunmaz. Canlıdaki 45 metinde böyle
    çift yok (45 metin 50 kişiye bölündü, birleşen olmadı). `make authors-check` bu kitapları sayar.
- **Süreler** (ms; hazırlanmış deyim, 8 çalıştırmanın ilki atılıp 7'sinin ortancası; "özel plan"
  uygulamanın ayarı, `plan_cache_mode = force_custom_plan`):

  | Sorgu | Durum | Özel plan | Genel plan |
  | --- | --- | --- | --- |
  | Yazar (`GetPublicAuthor`) | 3.113 kitaplı | 7,4 | 6,8 |
  | | 21 kitaplı | 0,06 | 0,09 |
  | | olmayan adres | 0,02 | 0,03 |
  | Yazarın kitapları (`ListBooksByAuthor`) | 3.113 kitaplı, ilk sayfa | 11,5 | 9,2 |
  | | 3.113 kitaplı, son sayfa | 11,2 | 7,6 |
  | | 1.155 kitaplı, ilk sayfa | 5,9 | 3,1 |
  | | 865 kitaplı, ilk sayfa | 1,9 | 1,9 |
  | | 294 kitaplı, ilk sayfa | 0,74 | 0,70 |
  | | 50 kitaplı (yüzde 99'luk), ilk sayfa | 0,23 | 0,26 |
  | | 21 kitaplı | 0,15 | 0,17 |
  | Kitabın yazarları (`ListAuthorsForBook`) | | 0,01 | 0,03 |
  | Ad eşleme (`MatchAuthorNames`) | üç ad, biri kayıtsız | 0,12 | 0,08 |
  | Yönetici araması (`SearchAuthors`) | "kemal" (508 eşleşme) | 9,0 | 97 |

  Planlama ayrıca 0,2–0,6 ms. Yazar, kitapları, kitabın yazarları ve ad eşleme index kullanıyor
  (`authors_slug_key`, `book_authors_author_idx`, `books_pkey`, `book_authors_pkey`,
  `author_names_pkey`).
- **Bulgu 1 — ad eşleme index kullanmıyordu.** `regexp_split_to_table` kaç satır döneceğini
  planlayıcıya söylemez (1000 varsayılır); `author_names`'in tamamı okunup karma birleştirme
  kuruluyordu: 52 bin yazarda 12,6 ms, yazar sayısıyla doğru orantılı. Bu sorgu her öneride ve her
  onayda çalışır. `unnest(string_to_array(…))` ile her ad birincil anahtardan aranıyor: **0,1 ms**
  (iki plan kipinde de). Parçalar aynı (boş parça ve sondaki virgül dahil, yan yana koşularak bakıldı).
- **Bulgu 2 — yazarın kitapları, orta boy yazarda yanlış plan.** Sıralama ve `LIMIT` yazarın
  kitaplarıyla aynı düzeydeyken planlayıcı, kitabı çok ama katalogun küçük parçası olan yazarda "en
  yeniler" index'inde yürüyüp her kitapta yazarı arıyordu (16c'deki "nadir tür" tuzağı):

  | Yazar | Önce: ilk sayfa | Önce: şerit | Sonra: ilk sayfa | Sonra: şerit |
  | --- | --- | --- | --- | --- |
  | 3.113 kitap | 4,2 | 0,55 | 11,5 | 9,9 |
  | 1.155 kitap | 30,0 | 8,9 | 5,9 | 6,2 |
  | 865 kitap | 33,5 | 12,8 | 1,9 | 1,9 |
  | 294 kitap ve altı | 0,8 ve altı | 0,9 ve altı | aynı | aynı |

  Yazarın kitapları artık önce ayrı bir adımda okunuyor (`WITH mine AS MATERIALIZED`); maliyet
  yazarın kitap sayısıyla sınırlı. **Bedeli:** en çok kitaplı tek yazarda ilk sayfa 4 → 11 ms, şerit
  0,6 → 10 ms. En kötü durum 34 → 12 ms. Sonuçlar aynı (entegrasyon testleri ve E2E yeşil).
- **Bilinen sınırlar (düzeltilmedi):**
  - En çok kitaplı yazarın sayfası 7 + 11 ms (sayım + liste); maliyet kitap sayısıyla büyür. 10 bin
    kitaplı bir yazar çıkarsa sayımı saklamak gerekir; bugün ölçülmüş bir sorun değil.
  - Yönetici araması sıra taraması (9 ms, 52 bin yazar); yalnız yöneticiye açık, bilerek index'siz.
  - **Yazar adı değişimi** kitaplarının metnini aynı işlemde yeniler: 21 kitaplı yazarda 16 ms, 3.113
    kitaplı yazarda **2,7 sn** (1,9 sn'si arama belgesinin tetikleyicisi). Tek seferlik yönetici işi.
  - Genel plan sütunu yalnız bilgi için: uygulama her bağlantıyı özel planla açar (16c).
- **Canlı kontrol:** `e2e-live/author.spec.ts`, ziyaretçi olarak (oturumsuz, salt okunur; canlıya hiçbir
  şey bırakmaz): demo kitabın sayfasında yazar bağlantısı var → yazar sayfası (başlık, kitap listede,
  kitap sayısı listeyle tutarlı) → sayfa yenilenince aynı → kitaba dönüş → olmayan yazar adresi.
  Yerel yığına karşı geçti; kitabın yazar bağı silinince "kitap bir yazar kaydına bağlı olmalı" diye
  düştüğü görüldü. Live check iş akışı iki senaryoyu birlikte koşar (iş akışı dosyası değişmedi,
  yalnız açıklaması).
- **`make authors-check`:** yayında yazarsız kitap ve metni kayıtlardan farklı kitap sayısı; `0|0`
  değilse hata koduyla çıkar. Yerel demo verisinde `0|0`, deney verisinde `0|183` (yukarıdaki yazım
  çiftleri). Canlıya karşı koşmaz (yerel konteynere bağlanır); canlıdaki sayım yayın doğrulamasında
  API üzerinden yapılır.
- **Sınandı:** backend 23 pakette yeşil (gerçek Postgres ve Redis), lint temiz; arayüz typecheck
  temiz, 565 birim testi yeşil; yerel E2E 22/22 yeni sorgularla.
- **Sınanmadı:** canlı kontrol canlıda (19A yayınlanınca); süreler Supabase'te (yerel ölçüm; canlıda
  her sorguya ağ gidiş-dönüşü eklenir); soğuk önbellek (ölçümler ısınmış tamponla); ortak yazarlı
  kitapların 500 bin ölçeğinde davranışı (deney verisinde yok; demo verisinde ve testlerde var).

#### PR'da çıkanlar (PR #149, 2026-12-02)

- **CI'da E2E işi kırmızı: `mvp_smoke.sh` güncellenmemişti.** Betik, yazarı kayıtlı olmayan bir
  öneriyi onaylıyor ve yeni kural gereği 409 alıyordu. Yerelde koşulmamıştı (adım 3 ve 4'te yalnız
  Playwright senaryoları koşuldu); CI yakaladı. Betik artık kuralı da sınıyor: onay 409 → yönetici
  yazarı açar (201) → onay 200. Yazar adı koşuya özel. Kontrol sayısı 25 → 27; yerelde 27/27.
- **Sonar 13 bulgu yazdı** (kalite kapısı geçti):
  - **Düzeltildi (10):** sekiz test işlevinde bilişsel karmaşıklık (alt testler adlı işlevlere
    taşındı; davranış aynı), `handleSetBookGenres` (doğrulama `validateGenreIDs`'e çıktı; bu PR'ın
    dokunmadığı eski kod, dosya değiştiği için raporlandı), yazar çözme diyaloğunda `role="status"`
    yerine `<output>`.
  - **Düzeltilmedi, gerekçesiyle (3):**
    - `authors.sql`'de "sabit üç kez tekrar ediyor" (iki bulgu): tekrar eden şey değer değil, sqlc
      parametre adı (`sqlc.arg('book_id')`, `sqlc.arg('author_id')`), ayrı sorgularda. SQL'de sabit
      tanımı yok; konumlu parametreye (`$1`) dönmek okunurluğu düşürür.
    - `Author.tsx`'te yükleniyor iskeletinde `role="status"`: `<output>` yalnız satır içi öğe
      taşıyabilir, iskelet blokları `div`. Kitap, ana sayfa ve kitaplık iskeletlerindeki kalıbın aynısı.
  - Düzeltmelerden sonra: backend 23 pakette yeşil, lint temiz, vitest 565, moderasyon E2E senaryosu
    gerçek tarayıcıda yeşil (diyalogdaki `<output>` ve axe dahil).

## 🪜 19B — adımlar (2026-12-02'de ayrıntılandı; E1–E5 aynı gün onaylandı)

İki PR: önce backend (migration'lar ve uçlar), yayını doğrulanınca arayüz. Neden iki: API ve web ayrı
derlenir, sıra denetimi yok; yeni sayfalar eski API'de 404 alırdı (19A'da arayüz eksik alana
dayanabiliyordu, burada sayfanın kendisi yeni uca bağlı).

### İçerik kararları (E1–E5; kullanıcı onayı 2026-12-02, önerildiği gibi)

| # | Konu | Öneri | Öteki yol |
| --- | --- | --- | --- |
| **E1** | Edebiyat neye göre adlandırılır | Yazarın yazdığı **gelenek**, okurun rafta aradığı adla: "Türk edebiyatı", "Rus edebiyatı", "İngiliz edebiyatı", "Amerikan edebiyatı"… | Dile göre ("İngilizce edebiyat"): Orwell ile Asimov aynı sayfada olur; okur öyle aramaz. |
| **E2** | Tek yazarlı edebiyatlar | **Açılır** (altı tane: Latin Amerika, İtalyan, Polonya, Norveç, Kanada, Antik Yunan). Liste sayfası yazar ve kitap sayısını gösterir. | Yalnız iki ve daha çok yazarlı altı edebiyat; öteki altı yazar edebiyatsız kalır. |
| **E3** | Kurgu dışı yazarlar | Bilim, tarih ve yazılım kitaplarının yazarları **edebiyatsız** (17 yazar). Felsefe yazarları (Platon, Nietzsche, Camus) edebiyatlı: bu kitaplar edebiyat raflarında da durur. | Hepsine ülkesine göre edebiyat: "Amerikan edebiyatı" sayfasında Clean Code görünür. |
| **E4** | Biyografiler | **Karar (2026-12-02):** ilk metin Wikidata'dan (CC0) alınan olgularla kurulur; editör düzenleyebilir ve düzenlenmiş metin geçerlidir. Uygulama: veri migration'ı biyografiyi yalnız **boş** olan yazara yazar; düzenleme `PATCH /api/admin/authors/{id}`. Taslaklar aşağıda. | Yazar açılırken API'nin Wikidata'ya kendiliğinden sorması: ayrı iş (dış servis bağımlılığı; adla eşleme yanlış kişiyi getiriyor, aşağıdaki nota bak). |
| **E5** | Kafka | "Alman edebiyatı" (Almanca yazdı). Prag'lı olduğu açıklamada geçer. | Ayrı "Çek edebiyatı" ya da "Avusturya edebiyatı": tek yazarlı bir edebiyat daha. |

**Önerilen atama** (canlıdaki 50 yazar, 2026-12-02'de API'den okundu):

| Edebiyat | Yazarlar |
| --- | --- |
| Türk edebiyatı (9) | Ahmet Hamdi Tanpınar, Orhan Kemal, Orhan Pamuk, Oğuz Atay, Reşat Nuri Güntekin, Sabahattin Ali, Yakup Kadri Karaosmanoğlu, Yaşar Kemal, Yusuf Atılgan |
| İngiliz edebiyatı (6) | Agatha Christie, Aldous Huxley, Anthony Burgess, Douglas Adams, George Orwell, J. R. R. Tolkien |
| Amerikan edebiyatı (6) | Isaac Asimov, Frank Herbert, Jack London, Ray Bradbury, Ursula K. Le Guin, William Gibson |
| Rus edebiyatı (2) | Fyodor Dostoyevski, Lev Tolstoy |
| Fransız edebiyatı (2) | Albert Camus, Antoine de Saint-Exupéry |
| Alman edebiyatı (2) | Franz Kafka, Friedrich Nietzsche |
| Latin Amerika edebiyatı (1) | Gabriel García Márquez |
| İtalyan edebiyatı (1) | Umberto Eco |
| Polonya edebiyatı (1) | Stanisław Lem |
| Norveç edebiyatı (1) | Jostein Gaarder |
| Kanada edebiyatı (1) | Margaret Atwood |
| Antik Yunan edebiyatı (1) | Platon |
| Edebiyatsız (17) | Carl Sagan, Stephen Hawking, Daniel Kahneman, Jared Diamond, Yuval Noah Harari; Alan Donovan, Brian Kernighan, Andrew Hunt, David Thomas, Erich Gamma, Richard Helm, Ralph Johnson, John Vlissides, Frederick P. Brooks Jr., Katherine Cox-Buday, Martin Kleppmann, Robert C. Martin |

William Gibson ABD doğumlu, Kanada'da yaşıyor; Amerikan edebiyatına yazıldı (tartışılabilir).

**Biyografi taslakları** (E4; Wikidata'dan 2026-12-02'de okunan doğum ve ölüm yılı ile kısa tanım; aynı
gün onaylandı). Cümle yalnız o kayıttaki olgulardan kurulur; kayıtta olmayan bilgi eklenmez.

| Yazar | Wikidata | Biyografi |
| --- | --- | --- |
| Ahmet Hamdi Tanpınar | [Q401875](https://www.wikidata.org/wiki/Q401875) | Türk şair, romancı, deneme yazarı ve edebiyat tarihçisi (1901–1962). |
| Orhan Kemal | [Q739401](https://www.wikidata.org/wiki/Q739401) | Türk romancı (1914–1970). |
| Orhan Pamuk | [Q241248](https://www.wikidata.org/wiki/Q241248) | Nobel ödüllü Türk romancı (d. 1952). |
| Oğuz Atay | [Q982729](https://www.wikidata.org/wiki/Q982729) | Türk romancı (1934–1977). |
| Reşat Nuri Güntekin | [Q379595](https://www.wikidata.org/wiki/Q379595) | Türk yazar (1889–1956). |
| Sabahattin Ali | [Q982838](https://www.wikidata.org/wiki/Q982838) | Türk yazar ve gazeteci (1907–1948). |
| Yakup Kadri Karaosmanoğlu | [Q1151724](https://www.wikidata.org/wiki/Q1151724) | Türk yazar ve diplomat (1889–1974). |
| Yaşar Kemal | [Q327142](https://www.wikidata.org/wiki/Q327142) | Türk yazar ve şair (1923–2015). |
| Yusuf Atılgan | [Q2601955](https://www.wikidata.org/wiki/Q2601955) | Türk romancı (1921–1989). |
| Agatha Christie | [Q35064](https://www.wikidata.org/wiki/Q35064) | İngiliz polisiye yazarı (1890–1976). |
| Aldous Huxley | [Q81447](https://www.wikidata.org/wiki/Q81447) | İngiliz yazar ve filozof (1894–1963). |
| Anthony Burgess | [Q217619](https://www.wikidata.org/wiki/Q217619) | İngiliz yazar ve besteci (1917–1993). |
| Douglas Adams | [Q42](https://www.wikidata.org/wiki/Q42) | İngiliz bilim kurgu ve mizah yazarı (1952–2001). |
| George Orwell | [Q3335](https://www.wikidata.org/wiki/Q3335) | İngiliz yazar ve gazeteci (1903–1950). |
| J. R. R. Tolkien | [Q892](https://www.wikidata.org/wiki/Q892) | İngiliz yazar ve filolog (1892–1973). |
| Isaac Asimov | [Q34981](https://www.wikidata.org/wiki/Q34981) | Amerikalı yazar ve biyokimyacı (1920–1992). |
| Frank Herbert | [Q7934](https://www.wikidata.org/wiki/Q7934) | Amerikalı yazar (1920–1986). |
| Jack London | [Q45765](https://www.wikidata.org/wiki/Q45765) | Amerikalı yazar ve gazeteci (1876–1916). |
| Ray Bradbury | [Q40640](https://www.wikidata.org/wiki/Q40640) | Amerikalı yazar ve senarist (1920–2012). |
| Ursula K. Le Guin | [Q181659](https://www.wikidata.org/wiki/Q181659) | Amerikalı fantastik ve bilim kurgu yazarı (1929–2018). |
| William Gibson | [Q188987](https://www.wikidata.org/wiki/Q188987) | Amerikalı-Kanadalı spekülatif kurgu yazarı (d. 1948). |
| Fyodor Dostoyevski | [Q991](https://www.wikidata.org/wiki/Q991) | Rus romancı (1821–1881). |
| Lev Tolstoy | [Q7243](https://www.wikidata.org/wiki/Q7243) | Rus yazar (1828–1910). |
| Albert Camus | [Q34670](https://www.wikidata.org/wiki/Q34670) | Fransız yazar ve filozof (1913–1960). |
| Antoine de Saint-Exupéry | [Q2908](https://www.wikidata.org/wiki/Q2908) | Fransız yazar ve havacı (1900–1944). |
| Franz Kafka | [Q905](https://www.wikidata.org/wiki/Q905) | Praglı roman ve öykü yazarı (1883–1924). |
| Friedrich Nietzsche | [Q9358](https://www.wikidata.org/wiki/Q9358) | Alman filozof, filolog ve şair (1844–1900). |
| Gabriel García Márquez | [Q5878](https://www.wikidata.org/wiki/Q5878) | Nobel ödüllü Kolombiyalı yazar (1927–2014). |
| Umberto Eco | [Q12807](https://www.wikidata.org/wiki/Q12807) | İtalyan yazar ve filozof (1932–2016). |
| Stanisław Lem | [Q6530](https://www.wikidata.org/wiki/Q6530) | Polonyalı bilim kurgu yazarı (1921–2006). |
| Jostein Gaarder | [Q185548](https://www.wikidata.org/wiki/Q185548) | Norveçli yazar (d. 1952). |
| Margaret Atwood | [Q183492](https://www.wikidata.org/wiki/Q183492) | Kanadalı yazar ve şair (d. 1939). |
| Platon | [Q859](https://www.wikidata.org/wiki/Q859) | Antik Yunan filozofu (MÖ 427–347). |

Taslaklarda Wikidata'dan ayrılınan ya da dikkat isteyen yerler:

- **Tanımlar aynen kopyalanmadı.** Aldous Huxley'nin İngilizce tanımı okunduğu gün bozuktu ("viva el
  completo"); Türkçe tanımı kullanıldı. Wikidata herkesin düzenlediği bir kaynak: metin okunmadan
  alınmaz.
- **Yaşar Kemal:** Türkçe tanım "Türk yazar ve şair", İngilizce tanım "Kurdish writer and human rights
  activist". Taslak Türkçe tanımı izler.
- **Franz Kafka:** tanımlar "Bohemyalı" diyor; taslakta "Praglı". Almanca yazdığı Wikidata'dan
  okunmadı, o yüzden cümlede yok.
- **Platon:** doğum ve ölüm alanları MÖ 427 ve 347; Türkçe tanımda 348 yazıyor. Taslak alanları izler.
- **Adla eşleme güvenilmez** (kendiliğinden doldurmanın neden ayrı iş olduğu): edebiyatı olan 33
  yazarın hepsi doğru kayda gitti, ama yazılım kitaplarının yazarlarında ilk "insan" sonucu çoğunlukla
  başka biri çıktı (Andrew Hunt: 1790 doğumlu ressam; David Thomas: mücevher tasarımcısı; Ralph
  Johnson: müzisyen). Doğrusu yöneticinin Wikidata kimliğini vermesi.

### PR 1 — backend

1. **Migration `0022`:** `literatures (id, name, slug UNIQUE, description)`; ad katlanmış hâliyle
   benzersiz; `authors.literature_id` (`REFERENCES literatures ON DELETE SET NULL`, kısmi index).
2. **Migration `0023` (veri):** edebiyatlar, yazar atamaları, biyografiler; ad eşleşirse uygulanır
   (0009 ve 0012 kalıbı), Down yok. E1–E5 onayından sonra yazılır.
3. **Okuma uçları** (`internal/literatures`): `GET /api/literatures` (ad, adres, yazar ve kitap sayısı;
   yalnız yayında kitabı olan yazarlar sayılır, boş edebiyat listelenmez), `GET /api/literatures/{slug}`,
   `…/authors`, `…/books` (sayfalı, kararlı sıra). Yazar cevabına `literature {name, slug}` (yoksa `null`).
4. **Yönetici uçları:** `GET` / `POST` / `PATCH /api/admin/literatures`; yazarın edebiyatı `PATCH
   /api/admin/authors/{id}` ile (`literature_id`; `null` kaldırır).
5. **Ölçüm:** edebiyatın yazarları ve kitapları (yazar üzerinden birleştirme) 500 bin kitapta; 19A'daki
   "önce küme, sonra sırala" dersi baştan uygulanır.

### PR 2 — arayüz (PR 1 canlıda doğrulandıktan sonra)

6. `/literatures` (liste), `/literatures/:slug` (açıklama, yazarlar, kitaplar); üst menüden bağlantı;
   yazar sayfasında edebiyat bağlantısı; kitap sayfasında yazarın edebiyatı. Canlı kontrol senaryosuna
   edebiyat sayfası (salt okunur).

#### Adım 1 — kayıt (2026-12-02)

- **Yazıldı:** `backend/migrations/0022_literatures.sql`,
  `backend/internal/database/migrate_0022_integration_test.go`; sqlc yeniden üretildi (`db.Author`'a
  `LiteratureID`, yeni `db.Literature`; uygulama kodu henüz kullanmıyor).
- **Şema:** özet plandaki gibi; iki ekleme:
  - **Ad katlanmış hâliyle benzersiz** (`search_fold(name)` üzerinde benzersiz ifade index'i): "Rus
    Edebiyatı" ile "rus edebiyatı" iki kayıt olamaz. Yazarlardaki kuralın aynısı.
  - **Index kısmi** (`WHERE literature_id IS NOT NULL`): yazarların üçte biri edebiyatsız olacak;
    yabancı anahtar denetimi ve "edebiyatın yazarları" yalnız dolu satırlara bakar.
  - **Index sıralı** (adım 3'te eklendi; migration henüz hiçbir yere gitmemişti): `(literature_id,
    name, id)`. Edebiyatın yazar listesi index'ten sıralı okunur.
- **Geriye uyum:** yeni tablo ve boş bırakılabilen bir kolon. Canlıdaki (19A) kod `authors`'ı kolon
  adlarıyla okur ve yazar; test o kodun üç sorgusunu (yazar aç, kilitle, güncelle) 0022'den sonra
  çalıştırır: açılan yazar edebiyatsız, güncellenen yazarın edebiyat bağı yerinde.
- **Sınandı:**
  - `TestMigration0022Literatures`: var olan yazarlar edebiyatsız kalır; kısıtlar (aynı ad farklı
    harfle, aynı adres, kalıba uymayan adres, boş ad, olmayan edebiyat); canlı kodun sorguları;
    edebiyat silinince yazarı kalır ve edebiyatsız olur; Down tabloyu ve kolonu kaldırır, yazarlara ve
    kitap bağlarına dokunmaz.
  - **Mutasyon:** migration'a bilerek konan dört hatanın dördü yakalandı (`SET NULL` yok, ad index'i
    katlamasız, yabancı anahtar index'i yok, Down kolonu bırakıyor).
  - Backend 23 pakette yeşil (gerçek Postgres ve Redis), lint temiz.
- **Sınanmadı:** canlıdaki 50 yazarda kilit süresi (yerelde anlık; tablo küçük); CI'ın "Yükseltme" işi
  (`release` şemasına 0022; PR açılınca koşar).

#### Adım 2 — kayıt (2026-12-02; veri)

- **Yazıldı:** `backend/migrations/0023_demo_literatures.sql`,
  `backend/internal/database/migrate_0023_integration_test.go`, `backend/migrations/migrations_test.go`
  (`TestDemoLiteratures`); `Makefile` (`demo-seed`) ve `docs/DEPLOYMENT.md` (ilk kurulum).
- **İçerik:** 12 edebiyat (ad, adres, birer cümle açıklama), 33 yazarın ataması ve biyografisi;
  yukarıdaki tablolardaki gibi. Edebiyat açıklamalarını asistan yazdı ("Rusça yazan yazarların
  eserleri." düzeyinde); Kafka'nın Prag'lı olduğu Alman edebiyatının açıklamasında (E5).
- **Kurallar:**
  - Yazar adla bulunur (`author_names`, katlanmış yazım); yazar yoksa satır hiçbir şeyi etkilemez.
  - **Editörün yazdığına dokunulmaz (E4):** biyografi yalnız boşsa, edebiyat yalnız atanmamışsa
    yazılır.
  - Aynı adla ya da adresle bir edebiyat zaten varsa açılmaz; adresi farklıysa o edebiyatın yazarlarına
    da dokunulmaz.
  - Down yok; dosya yeniden çalıştırılabilir. `make demo-seed` ve ilk kurulum onu seed'den ve yazar
    taşımasından sonra yeniden çalıştırır (yazarlar ancak o zaman var).
- **Bu adımda bulunan eksik (19A'dan):** `docs/DEPLOYMENT.md`'nin ilk kurulum adımlarında yazar
  taşıması (`backfill_book_authors()`) yoktu; taze bir üretim kurulumunda demo kitaplar yazarsız
  kalırdı. `make demo-seed`'de vardı. Belgeye eklendi.
- **Sınandı:**
  - `TestMigration0023DemoLiteratures` (gerçek Postgres): eşleşen yazar (büyük harfle yazılmış adla
    da) bağlanır ve biyografisi dolar; listede olmayan yazara dokunulmaz; editörün biyografisi ve
    ataması kalır; aynı adlı edebiyat ikinci kez açılmaz; dosya yeniden çalıştırılınca sonradan
    eklenen yazar bağlanır, editörün sonradan yaptığı değişiklik kalır.
  - `TestDemoLiteratures` (dosya denetimi): 12 edebiyat, 33 yazar, her ad seed'de var, her edebiyatın
    yazarı var, Down yok.
  - **Mutasyon:** altı hatanın altısı yakalandı (dolu biyografinin üstüne yazma, atanmış edebiyatı
    değiştirme, çakışmada hata, seed'dekinden farklı yazar adı, olmayan edebiyat adresi, süzgeçsiz
    güncelleme). İlk denemede "dolu biyografinin üstüne yazma" yakalanmadı: testteki editör
    biyografisi edebiyatı atlanan bir yazardaydı. Test düzeltildi.
  - **Yerel demo katalog** (`make demo-seed`): 12 edebiyat, 32 yazar bağlı ve biyografili (Türk 9,
    İngiliz 6, Amerikan 5, Alman, Fransız ve Rus ikişer, altısı birer). Jack London yerelde yok:
    Martin Eden seed'de bekleyen öneri, yazar kaydı ancak onaylanınca açılır. Canlıda onaylı, orada
    33 beklenir.
- **Sınanmadı:** canlıdaki adların eşleşmesi (canlı veritabanına erişim yok; adlar 2026-12-02'de
  API'den okunanlarla aynı yazıldı). Yayından sonra `GET /api/literatures` ile sayılır: 12 edebiyat,
  toplam 33 yazar.

#### PR 1'de çıkanlar (PR [#151](https://github.com/mtgezgin/BookHub/pull/151), 2026-12-02)

CI'ın sekiz kontrolü ilk koşuda yeşil ("Yükseltme" dahil: `release` şemasına `0022` ve `0023`).
SonarCloud kapısı geçti, 15 yeni bulgu verdi:

- **Düzeltilen 8:**
  - Bilişsel karmaşıklık (3): `authors.Service.Update` (17 → ad değişimi `applyRename`'e taşındı),
    `TestServiceRealDB` (18 → alt testler adlı işlevlere), `TestDemoLiteratures` (21 → satır
    denetimleri iki yardımcıya).
  - `literatures.sql`: sıralama yönü açık yazıldı (`ASC`, 4 bulgu); `ListAllLiteratures` `SELECT *`
    yerine kolon adlarıyla (1 bulgu).
- **Gerekçeyle bırakılan 7** ("tekrarlanan metin için sabit tanımla"):
  - `0023_demo_literatures.sql` (6): edebiyat adresleri (`'turk-edebiyati'` 10 kez…). Dosya bir veri
    tablosu: her satır bir yazarın edebiyatını söyler, tekrar verinin kendisi. SQL'de sabit yok;
    gruplamak için dizi ya da JSON'a geçmek satırları okunmaz kılar ve `TestDemoLiteratures`'ın satır
    denetimini zorlaştırır. 0009 ve 0012'deki aynı kalıp.
  - `literatures.sql` (1): `'APPROVED'` dört sorguda. Her sqlc sorgusu kendi başına bir deyim;
    görünürlük kuralının her sorguda açıkça yazılması bilerek (19A'daki `authors.sql` gerekçesiyle
    aynı).

#### Adım 4 — kayıt (2026-12-02; yönetici uçları)

- **Yazıldı:** `backend/internal/literatures/service.go` ve entegrasyon testi,
  `backend/cmd/api/literatures_admin.go` ve testi; `authors.sql` (`UpdateAuthor`), `authors/service.go`,
  `cmd/api/authors_admin.go`, `audit` (`literature` varlık tipi), `router.go`, `main.go`;
  `backend/scripts/mvp_smoke.sh` (27 → 30 kontrol).
- **Uçlar** (yalnız yönetici):
  - `GET /api/admin/literatures` → `{items: [{id, name, slug, description}]}`; boş edebiyatlar da
    (seçim listesi; herkese açık liste onları göstermez). Özet planda yoktu: yazarı edebiyata bağlamak
    için kimliği bir yerden okumak gerekiyor.
  - `POST /api/admin/literatures` `{name, slug?, description?}` → 201. Adres verilmezse addan
    türetilir. Ad (katlanmış hâliyle) doluysa 409 `literature_exists`, adres doluysa 409
    `slug_conflict`. Türetilen adres doluysa numaralanmaz (yazarlardan farkı: edebiyat azdır, çakışma
    neredeyse her zaman aynı edebiyatın ikinci kez açılmasıdır).
  - `PATCH /api/admin/literatures/{id}`: kısmi güncelleme.
  - `PATCH /api/admin/authors/{id}` gövdesine `literature_id`: **üç durumlu**. Alan yok = dokunma,
    `null` = edebiyatsız, sayı = o edebiyat. Olmayan edebiyat 400. Yönetici yazar cevabına
    `literature_id` eklendi. Yazar açılırken (`POST`) verilemez: önce yazar, sonra atama.
- **Yok (bilerek):** edebiyat silme ucu. Spec'te yoktu; şema silmeye hazır (yazarlar edebiyatsız
  kalır), gerekince eklenir.
- **Denetim kaydı:** `literature.create`, `literature.update`; yazarın edebiyat değişimi
  `author.update` kaydının `fields` listesinde (`literature_id`).
- **Önbellek:** yönetici yazımları herkese açık listenin 60 sn'lik önbelleğini düşürmez. Yeni açılan ya
  da adı değişen edebiyat ve yeni atanan yazar listede en çok 60 sn gecikir. Yazar sayfasındaki
  edebiyat bağlantısı önbelleksizdir, hemen değişir.
- **Sınandı:**
  - Handler testleri: sözleşme alanları, geçersiz gövde servise ulaşmaz, hata haritası (409, 404, 400,
    500 sızıntısız), yönetici olmayan 403, girişsiz 401; `literature_id`'nin üç durumu ve geçersiz
    değerleri.
  - Entegrasyon (gerçek Postgres): ad katlanmış hâliyle benzersiz, adres çakışması, kısmi güncelleme,
    olmayan kayıt, denetim kaydı (başarısız yazım kayıt bırakmaz); yazarın edebiyatı atanır, başka alan
    güncellenirken kalır, `null` ile kalkar, olmayan edebiyatta hiçbir şey yazılmaz.
  - **Mutasyon:** iki hatanın ikisi yakalandı (edebiyatın her güncellemede yazılması; `null` ile
    "alan yok"un ayırt edilmemesi).
  - **`make smoke` yerelde 30/30:** yönetici edebiyat açar, yazarı bağlar, yazar sayfası edebiyatı
    taşır.
  - **Yerel demo katalogda uçlar** (çalışan API): `/api/literatures` 12 demo edebiyatı sayılarıyla
    veriyor; `…/turk-edebiyati/authors` ada göre 9 yazar; `/api/authors/franz-kafka` biyografi ve
    "Alman edebiyatı" bağlantısıyla.
  - Backend 24 pakette yeşil, lint temiz.
- **Sınanmadı:** arayüz (PR 2); CI'ın "Yükseltme" ve E2E işleri (PR açılınca).

#### Adım 3 ve 5 — kayıt (2026-12-02; okuma uçları ve ölçüm)

Adım 2 (veri) E1–E5 onayını bekliyor; uçlar veriye bağlı olmadığı için öne alındı. Ölçüm (adım 5)
sorguların biçimini belirlediği için aynı adımda yapıldı.

- **Yazıldı:** `backend/sql/queries/literatures.sql`, `backend/internal/literatures/` (repository ve
  entegrasyon testi), `backend/cmd/api/literatures.go` ve testi; `authors.sql` (`GetPublicAuthor`'a
  edebiyat), `cmd/api/authors.go`, `router.go`, `main.go`; migration `0022`'de index sıralı oldu.
- **Uçlar** (hepsi herkese açık):
  - `GET /api/literatures` → düz dizi (tür listesi gibi): `{id, name, slug, description, author_count,
    book_count}`; ada göre.
  - `GET /api/literatures/{slug}` → aynı nesne; yoksa ya da boşsa 404.
  - `GET /api/literatures/{slug}/authors?limit&offset` → `{items: [{id, name, slug, book_count}], total,
    limit, offset}`; ada göre. Toplam `author_count`.
  - `GET /api/literatures/{slug}/books?limit&offset` → katalogla aynı zarf; en yeni önce. Toplam
    `book_count`.
  - `GET /api/authors/{slug}` cevabına `literature: {name, slug}` eklendi; edebiyatsız yazarda `null`
    (alan her zaman var). Canlıdaki arayüz bilmediği alanı yok sayar.
- **Kurallar:**
  - Her sayı ve liste yalnız yayındaki kitaplara bakar. Yayında kitabı olan yazarı kalmamış edebiyat
    listelenmez, sayfası 404'tür (yazar sayfasındaki kuralın aynısı).
  - Ortak yazarlı kitap edebiyatta bir kez sayılır ve bir kez listelenir.
  - Liste ve sayımlar süreç içinde 60 sn tutulur. Yeni yayınlanan kitap edebiyatın kitap listesinde
    hemen görünür; sayılar ve yeni açılan edebiyat en çok 60 sn gecikir (katalog toplamındaki kararın
    aynısı, 16c).
- **Ölçüm** (500 bin kitap, 51.856 yazar; yazarlar yedi deneme edebiyatına dağıtıldı; hazırlanmış
  deyim, 8 koşu, ilki atılır, ortanca; `plan_cache_mode = force_custom_plan`):

  | Edebiyat | Kitaplar, yürüyen: ilk sayfa | 11. sayfa | Kitaplar, önce küme: ilk sayfa | 11. sayfa |
  | --- | --- | --- | --- | --- |
  | 136 bin kitap | 0,40 ms | 2,49 | 240,37 | 238,10 |
  | 73 bin | 0,50 | 6,65 | 207,22 | 203,15 |
  | 24 bin | 1,78 | 32,27 | 72,14 | 80,13 |
  | 4.287 | 19,74 | 11,44 | 14,12 | 14,19 |
  | 423 | 1,44 | 1,27 | 1,21 | 1,43 |
  | 119 | 0,46 | 0,41 | 0,40 | 0,42 |
  | 4 | 0,07 | 0,05 | 0,08 | 0,06 |

  - **Kitaplar: "yürüyen" biçim seçildi** (planlayıcı serbest; `EXISTS` ile). 19A'daki yazar
    sorgusunun tersi: edebiyat bir yazardan çok daha büyük olabiliyor ve kümeyi önce toplamak büyük
    edebiyatta 200–240 ms. Yürüyen biçimde ölçülen en kötü durum 32 ms.
  - **Sayımlar:** edebiyat başına ayrı sayım (LATERAL) bütün liste için 1.032 ms, tek edebiyat için
    46–404 ms. Tek gruplu sorgu 235–270 ms. Gruplu sorgu seçildi ve sonucu 60 sn önbellekte; tek
    edebiyatın sayfası da aynı listeden okunur (ayrı sorgu yok).
  - **Yazarlar:**

    | Edebiyat | Sayımla birlikte sırala | Önce sayfa, index'siz | Önce sayfa, sıralı index: ilk | 21. sayfa |
    | --- | --- | --- | --- | --- |
    | 15.599 yazar | 49,3 ms | 24,2 | 0,57 | 8,03 |
    | 7.800 | 25,3 | 16,9 | 0,52 | 1,89 |
    | 2.600 | 11,4 | 4,8 | 0,57 | 2,83 |
    | 520 | 5,7 | 4,6 | 0,98 | 2,82 |
    | 52 | 4,3 | 0,6 | 0,63 | 0,30 |

    "Önce sayfa" ve `(literature_id, name, id)` index'i seçildi.
- **Sınandı:**
  - Handler testleri (sahte repository): sözleşme alanları, boş dizi (`null` değil), kalıba uymayan
    adres sorgusuz 404, geçersiz sayfa parametresi 400, hata sızıntısı yok.
  - Entegrasyon (gerçek Postgres): sayılar (2 yazar, 2 kitap; ortak kitap bir kez), bekleyen ve
    arşivdeki kitap sayılmaz, yalnız bekleyen kitaplı yazar listede yok, boş edebiyat 404, sıra ve
    sayfalama, önbelleğin süresi; yazar sayfasında edebiyat (var, yok, edebiyat silinince).
  - **Mutasyon:** üretilmiş sorgulara bilerek konan dört hatanın dördü yakalandı (ortak kitap iki kez
    sayılır, liste bekleyen kitabı sayar, yazar sırası kimliğe göre, kitaplarda statü süzgeci yok).
  - Backend 24 pakette yeşil, lint temiz.
- **Sınanmadı / bilinen sınır:**
  - Genel plan (`plan_cache_mode = auto`) ölçülmedi; uygulama `force_custom_plan` ile çalışır.
  - Yürüyen kitap sorgusu planlayıcının satır tahminine dayanır. Ölçülen yedi boyutta doğru planı
    seçti; istatistikleri bayat bir veritabanında seçmeyebilir.
  - Önbellek süreç içi: iki API örneği 60 sn'ye kadar farklı sayı gösterebilir.
  - `make smoke` ve tarayıcı: uçların arayüzü yok (PR 2); smoke'a edebiyat adımı veriyle birlikte
    (adım 2) eklenecek.

#### PR 1 — canlıda sayım (2026-12-07)

PR #151 2026-12-03'te `main`'e girdi; sağlamlaştırma partisi araya girdiği için sayım arayüz işine
başlarken yapıldı (herkese açık API'den, salt okunur):

- `GET /api/literatures`: **12 edebiyat, toplam 33 yazar** (adım 2'de beklenen sayılar).
- `GET /api/literatures/rus-edebiyati/authors`: Fyodor Dostoyevski (2 kitap), Lev Tolstoy (1 kitap);
  `…/books` toplamı 3.
- `GET /api/authors/franz-kafka`: biyografi dolu, `literature` "Alman edebiyatı" (E5).

#### Adım 6 — kayıt (2026-12-07; arayüz, PR 2)

- **Yazıldı:** `pages/Literatures.tsx` (`/literatures`), `pages/Literature.tsx` (`/literatures/:slug`),
  veri katmanı (`types.ts`, `client.ts`, `queries.ts`), `components/AuthorLinks.tsx`
  (`AuthorLiteratures`), `Author.tsx`, `BookDetail.tsx`, `App.tsx`, `UserMenu.tsx`, `Home.tsx`,
  `usePaged.tsx` (`Pager`'a `label`); `e2e/literature.spec.ts`, `e2e-live/literature.spec.ts`.
- **Davranış:**
  - **Edebiyatlar listesi:** her edebiyat bir kart (ad, açıklama, "N yazar · M kitap"), kartın tamamı
    sayfasına bağlantı; sunucunun sırasıyla (ada göre). Sayfalama yok (liste kısa). Boş listede boş
    durum ekranı.
  - **Edebiyat sayfası:** ad, sayılar, açıklama (düz metin olarak basılır); yazarlar (ada göre, kitap
    sayılarıyla, 48'erli) ve kitaplar (en yeni önce, 24'erli). İki liste ayrı ayrı sayfalanır;
    sayfalayıcıların bölge adları farklı ("Yazar sayfaları", "Kitap sayfaları"). Listelerden biri
    başarısız olursa öteki çizilir. Olmayan edebiyat "Edebiyat bulunamadı" ekranı; o durumda listeler
    hiç istenmez.
  - **Yazar sayfası:** kitap sayısının yanında edebiyat bağlantısı; edebiyatsız yazarda (ya da eski
    API'de) yok.
  - **Kitap sayfası:** meta satırının sonunda yazarların edebiyatları (yazar sırasıyla, tekrarsız).
    Yardımcı içerik: yazar edebiyatsızsa ya da sorgu başarısızsa hiçbir şey çizilmez.
  - **Gezinti:** üst menüde "Edebiyatlar" (herkese açık). Dar ekranda okur için kullanıcı menüsünde;
    ziyaretçide üst çubuğa sığmadığı için gizli, yolu ana sayfadaki "edebiyatlara göz at" bağlantısı.
- **Taslaktan sapmalar / kararlar (asistanın; okunacak):**
  - **Kitabın edebiyatı için backend değişmedi.** Kitap cevabı yazarın edebiyatını taşımıyor; arayüz
    her yazarın kaydını ayrıca okur (`GET /api/authors/{slug}`; çoğu kitapta bir istek, yazar
    sayfasıyla aynı önbellek kaydı). Öteki yol: kitap detayındaki `authors` öğelerine `literature`
    eklemek (API değişikliği, ayrı PR).
  - **Sayfa numarası adreste değil** (yazar sayfasındaki gibi bileşen durumunda). Kriter 6'nın
    "paylaşılan adres aynı sayfayı açar" sözü edebiyatın adresi için doğru; ikinci sayfanın adresi
    paylaşılamaz. Demo katalogda hiçbir edebiyat tek sayfayı aşmıyor.
  - **Ana sayfaya bir cümle eklendi** (özet planda yoktu): dar ekrandaki ziyaretçinin tek yolu.
- **Sınandı:**
  - Arayüz birim testleri: 35 dosyada **582 test** yeşil (17 yeni: liste 4, edebiyat sayfası 8, yazar
    sayfası 1, kitap sayfası 2, menü 1, sayfalayıcı 1; kullanıcı menüsü testine bir iddia); typecheck
    temiz.
  - **Yerel E2E** (tam yığın, gerçek tarayıcı; `e2e/literature.spec.ts`, 2 test): menü → liste →
    "Rus edebiyatı" → yazarlar ve kitaplar (başka edebiyatın yazarı yok) → yenileme → yazar sayfası →
    edebiyata geri → kitap sayfası → edebiyata geri → olmayan adres. Liste ve edebiyat sayfasında axe
    (WCAG 2.1 A/AA) ihlalsiz. 360 px genişlikte: üst çubukta bağlantı gizli, ana sayfadaki bağlantı
    çalışıyor, yatay taşma yok.
  - **Canlı kontrol senaryosu** (`e2e-live/literature.spec.ts`; oturumsuz, salt okunur) yerel yığına
    karşı geçti: liste → ilk edebiyat → sayılar listelerle tutarlı → yenileme → ilk yazar → edebiyata
    geri → olmayan adres. Belirli bir edebiyat adına dayanmaz.
  - Gözle (ekran görüntüsü): liste ve edebiyat sayfası açık temada 1280 px, edebiyat sayfası koyu
    temada 390 px, kitap sayfasında edebiyat bağlantısı, dar ekranda ana sayfa.
- **Paket boyutu (gzip):** giriş paketi 109,94 → 112,00 kB (+2,06). Yaklaşık 1,0 kB'ı TanStack'in
  çoklu sorgu kancası (`useQueries`; kitabın yazarlarının edebiyatı için), kalanı iki sayfa. Stil
  dosyası 8,68 → 8,75 kB.
- **Sınanmadı:** tam E2E takımı yerelde (yalnız yeni senaryo ve iki canlı kontrol senaryosu koşuldu;
  tamamı CI'da koşar); iki sayfadan uzun bir edebiyat gerçek veriyle (birim testinde sınandı); ekran
  okuyucuyla gerçek kullanım; kullanıcı menüsündeki bağlantı gerçek tarayıcıda (birim testinde).
- **Yerelde görülen, bu işin dışında:** `make smoke`'un açtığı deneme edebiyatının adı yerel
  veritabanında bozuk harfle duruyor ("Smoke Edebiyat�…"); betik Windows'ta Türkçe harfi yanlış
  kodlamayla gönderiyor olabilir. Canlıya karşı koşmadığı için canlıda yok; incelenmedi.

## 🪜 19C — adımlar (daraltma; 2026-12-08'de ayrıntılandı, D1–D3 aynı gün onaylandı)

Yalnız backend: arayüzde yöneticinin kitap ekleme ya da düzeltme formu yok; `POST` ve
`PATCH /api/admin/books` uçlarını bugün yalnız testler ve `mvp_smoke.sh` çağırıyor.

### Kararlar (D1–D3; kullanıcı onayı 2026-12-08, önerildiği gibi)

- **D1 — Veritabanı güvencesi ertelenmiş kısıt tetikleyicisidir.** "Yayındaki (`APPROVED`) kitabın en
  az bir yazar kaydı var" kuralı işlem SONUNDA denetlenir; kitap ile yazarları aynı transaction'da
  yazılabilir (`SetBookAuthors` önce siler, sonra ekler).
- **D2 — `POST /api/admin/books` yalnız `author_ids` kabul eder.** Zorunlu, 1–20 pozitif kimlik
  (`PUT …/authors` ile aynı sınırlar). `author` alanı gövdeden çıkar; gönderen istek 400 alır
  (bilinmeyen alan). Olmayan kimlik, `PUT …/authors`'ın bugün verdiği yanıtı verir.
- **D3 — `PATCH /api/admin/books/{id}` `author` kabul etmez.** Yazar değişikliği yalnız
  `PUT /api/admin/books/{id}/authors` ile yapılır: ilişkiye tek yazma yolu kalır.

Okurun önerisi (`POST /api/books/suggestions`) **değişmez**: metin kalır, K3'teki gibi eşlenir.

### Başlangıç durumu (2026-12-08'de bakıldı)

- **Canlı:** yayındaki 53 kitabın 53'ünün yazar kaydı var (herkese açık API'den, salt okunur sayım).
  Taşımanın yeniden koşması canlıda bir şey değiştirmemeli; tetikleyici var olan veriye takılmaz.
- **Kuralı bugün çiğneyen yerler** (hepsi uygulama dışı; tetikleyici gelince kırılırlar):
  - `backend/scripts/demo_seed.sql` ve `perf_seed.sql`: yayındaki kitapları ekleyip COMMIT eder,
    taşıma ancak sonra çağrılır (`Makefile`, `demo-seed`).
  - `internal/testdb.CreateBook`: yazarsız `APPROVED` kitap açar; hemen her entegrasyon testi kullanır.
  - Tek tek testler: doğrudan `INSERT INTO books … 'APPROVED'` ya da `UPDATE books SET status`
    yazanlar (`moderation`, `books/search`, `database/schema` testleri) ve yayındaki kitabın
    yazarlarını silen `moderation/authors_integration_test.go`.
- **`authors.LinkOrCreate`** yalnız yöneticinin yazdığı metin için var (kitap ekleme ve düzeltme).
  D2 ve D3'ten sonra çağıranı kalmaz.

### Spec'ten sapma: taşıma fonksiyonu SİLİNMEZ

0021 ve 19A kayıtları "daraltma migration'ı `backfill_book_authors()`'ı çağırır, ardından siler"
diyordu. Silinmeyecek: demo ve yük testi verisi kitapları migration'lardan sonra, yazar METNİYLE
ekliyor; kuralı sağlamalarının tek yolu aynı fonksiyonu kendi transaction'larında çağırmak.
Uygulama kodu onu çağırmamaya devam eder.

### Adım 1 — migration `0024` (genişletme değil, KISIT)

1. `SELECT backfill_book_authors();` (bir kez daha; bağlı kitaba dokunmaz).
2. Ön denetim: yazarsız `APPROVED` kitap kaldıysa migration **hata verip durur** (kitap kimliklerini
   mesaja yazar). Deploy'un "Plan + migrate" işi kırılır, yeni sürüm yayınlanmaz, canlı eski kodla
   çalışmayı sürdürür. Sessizce düzeltme yok: yazarı çözülemeyen kitap insan kararıdır.
3. Denetim fonksiyonu + iki `CONSTRAINT TRIGGER … DEFERRABLE INITIALLY DEFERRED`:
   - `books`: `AFTER INSERT OR UPDATE OF status` — satır işlem sonunda hâlâ `APPROVED` ise yazarı olmalı.
   - `book_authors`: `AFTER DELETE` — kitap hâlâ var ve `APPROVED` ise en az bir yazarı kalmalı
     (kitap silinince ilişkiler `CASCADE` ile gider; kitap yoksa denetim geçer).
   Fonksiyon satırın İŞLEM SONUNDAKİ hâlini okur (tetikleyiciye gelen eski görüntüyü değil).
   Hata kodu ayırt edilebilir olur (özel `ERRCODE` ya da kısıt adı); servis onu `authors.ErrRequired`'a
   çevirir, yani yarışta bile 500 yerine 409 `authors_required`.
4. `ARCHIVED`, `PENDING`, `REJECTED` kitap kuralın dışında: arşivdeki kitap yazarsız kalabilir, geri
   yüklenirken (`APPROVED`) denetlenir.
5. Down: tetikleyiciler ve denetim fonksiyonu silinir; veri değişmez.
6. Kilit: `CREATE TRIGGER` iki tabloda kısa süreli `SHARE ROW EXCLUSIVE` alır; `lock_timeout = '5s'`.
   Geriye uyum: canlıdaki (eski) kod kuralı zaten uyguluyor (onayda `authors_required`, eklemede
   `LinkOrCreate`), migration ile yeni kodun yayını arasında kırılacak bir yol yok.

Test (`migrate_0024_integration_test.go`): yazarsız yayında kitap varken migration durur; sonrasında
yazarsız `APPROVED` ekleme, `PENDING → APPROVED` güncelleme ve son yazarı silme COMMIT'te reddedilir;
aynı işlemde "sil + ekle" ve "kitap + yazar birlikte" geçer; kitap silme geçer; arşivdeki kitap
yazarsız kalabilir; down sonrası kural kalkar.

### Adım 2 — yazma yolu ve uçlar

- `createBookRequest` ikiye ayrılır: öneri gövdesi (`author` metni, bugünkü gibi) ve yönetici gövdesi
  (`author_ids`). Yönetici yolunda kitap boş yazar metniyle açılır, `SetBookAuthors` ilişkiyi yazar ve
  metni yazar adlarından üretir (aynı transaction).
- `updateBookRequest` ve `books.UpdateParams`'tan `author` çıkar; denetim kaydının `changed`
  listesinden de.
- `authors.LinkOrCreate` ve testleri silinir (çağıranı kalmaz).
- Tetikleyici hatasının `ErrRequired`'a çevrilmesi (`database` paketindeki mevcut hata yardımcılarının
  yanında).
- Denetim kaydı: `book.create` ayrıntısına `author_ids` yazılır (`authors_created` artık oluşmaz).

### Adım 3 — kuralı çiğneyen yerlerin düzeltilmesi

- `demo_seed.sql`, `perf_seed.sql`: `SELECT backfill_book_authors()` COMMIT'ten önce, aynı
  transaction'da. `Makefile`'daki ayrı çağrı kalkar (0023'ün yeniden uygulanması kalır).
- `testdb.CreateBook`: `APPROVED` kitaba ortak bir test yazarı bağlar (tek transaction).
- Yukarıda sayılan testler kuralla uyumlu hâle gelir; kuralı bilerek çiğneyip davranış sınayanlar
  (yazarsız yayında kitap senaryoları) artık kurulamayacağı için ya `ARCHIVED`/`PENDING` üzerinden
  yeniden yazılır ya da tetikleyici testine taşınır. Hangi test neye dönüştü, adım kaydına yazılır.
- `mvp_smoke.sh`: yönetici kitap eklemeden önce yazar açar (`POST /api/admin/authors`), `author_ids`
  yollar.
- 0021'in yorumundaki "ardından fonksiyonu siler" ifadesine dokunulmaz (canlıya çıkmış migration
  değişmez); sapma bu spec'te ve 0024'ün yorumunda yazılıdır.

### Adım 4 — doğrulama ve yayın

- Yerelde: `make test`, entegrasyon testleri, `make smoke`, `make e2e` (tam takım: demo verisi yolu
  değişti). Ölçüm turu yok: okuma sorguları değişmiyor; tetikleyici yalnız kitap ekleme, statü
  değişimi ve yazar silmede tek satırlık `EXISTS` çalıştırır.
- Tek PR (`Refs #144`). Merge Deploy'u tetikler; migration canlıda bir kez koşar.
- Canlıda: `/health` sürümü, Live check üç senaryo, yayındaki 53 kitabın yazar sayımı (yukarıdaki
  salt okunur sayımın tekrarı). Yönetici uçları canlıda elle denenmez (canlıda elle hesap yok).
- Sonra: #144 kapanır (kullanıcı onayıyla), STATUS, ROADMAP ve FEATURE_REQUESTS'te CAT-05 notu güncellenir.

#### Adım 1–3 — kayıt (2026-12-08)

- **Migration `0024_approved_book_has_author.sql`** planlandığı gibi: taşıma, ön denetim (yazarsız
  yayında kitap varsa kimlikleriyle hata), denetim fonksiyonu ve iki ertelenmiş kısıt tetikleyicisi.
  Hata `23514`, kısıt adı `books_approved_has_author`.
  - Plana ek: `book_authors` tetikleyicisi `UPDATE OF book_id`'yi de izler (bağı başka kitaba taşımak
    da kitabı yazarsız bırakır; uygulama bunu yapmıyor, kural yine de kapalı).
  - `books` tetikleyicisinde `WHEN (NEW.status = 'APPROVED')`: yayına girmeyen satır için denetim
    kuyruğa girmez (öneri, ret, arşivleme).
- **Uçlar (D2, D3):** `adminCreateBookRequest` (`author_ids`; yazar dışı alanların kuralları öneri
  gövdesiyle ortak), `updateBookRequest`'ten `author` çıktı. `author` gönderen istek iki uçta da 400
  `invalid_json` (bilinmeyen alan). Olmayan kimlik 400 `unknown_author`, boş liste 400
  `validation_error`.
- **Servis:** `CreateApproved(ctx, actor, params, authorIDs)`; kitap boş yazar metniyle açılır,
  `SetBookAuthors` bağlar ve metni üretir. `Update` yazarlara dokunmaz. `authors.LinkOrCreate` silindi.
  Denetim kaydı: `book.create` ayrıntısında `author_ids` (`authors_created` artık oluşmaz).
- **Kural ihlalinin çevirisi:** `database.CheckViolation` + `authors.RuleErr`. Hata COMMIT'te, yani
  `database.WithTx`'in dönüşünde gelir; `create`, statü geçişi ve `SetAuthors` dönüşlerini `RuleErr`'den
  geçirir (409 `authors_required`). Uygulamanın kendi denetimi (`requireAuthors`) yerinde; bu son hat.
- **Yapılmayan:** `UpdateBookDetails` sorgusundaki `author` parametresi kaldırılmadı (yerelde `sqlc`
  kurulu değil; üretilen kod elle değiştirilmez). Servis alanı her zaman boş geçer; sorgudan
  çıkarmak küçük bir takip işi.
- **Kuralı çiğneyen yerler:**
  - `demo_seed.sql`, `perf_seed.sql`: taşıma kendi transaction'larında, COMMIT'ten önce.
    `Makefile`'daki ayrı çağrı kalktı.
  - `testdb.CreateBook`: yayındaki kitabı ortak bir test yazarına (`test-yazari`) aynı işlemde bağlar.
    Yeni yardımcılar: `CreateBookBy` (kitap + verilen yazarlar) ve `WithAuthor` (uygulamanın
    `Create` yoluyla ya da ham `UPDATE` ile yayına alan testler için).
  - Dönüşen testler: `authors` ve `literatures` depo testleri (`CreateBook` + `link` → `CreateBookBy`);
    `books`, `editions`, `cmd/api` testlerinde `repo.Create` → `WithAuthor` içinde; "yazar kaydı
    olmayan kitap" senaryosu bekleyen kitaba taşındı; `TestAdminWritesCreateAuthorsRealDB` →
    `TestCreateApprovedLinksAuthorsRealDB`; `TestLinkRulesRealDB` yalnız `LinkKnown`'ı sınar; yeni
    `TestRuleErrRealDB`, `TestAdminPatchRejectsAuthor` ve `TestHandleCreateBook`'ta sekiz yeni satır.
  - `mvp_smoke.sh`: yazar açar, yazar metniyle eklemenin 400 olduğunu ve `author_ids` ile 201'i sınar.
- **Yerelde bulunan, koddan olmayan:** yerel `bookhub_test` veritabanında `backfill_book_authors`
  yoktu (0021'in geliştirme sırasındaki eski bir hâliyle kurulmuş); veritabanı silinip yeniden
  kuruldu. CI her koşuda sıfırdan kurar; canlıda 0021 `main`'deki dosyadan uygulandı. Fonksiyon
  canlıda yoksa 0024 "Plan + migrate"te durur ve hiçbir şey değişmez.
- **Sonuçlar (yerel):** `go test -race ./...` (Postgres + Redis ile) yeşil; `golangci-lint` 0 bulgu;
  `make e2e` 24/24; `make smoke` 33/33; `make authors-check` `0|0`; `perf_seed.sql` atılabilir bir
  kopyada 12,6 sn'de yüklendi (18.000 yayında kitabın hepsi bağlı). Frontend değişmedi.

#### PR'da çıkanlar (PR [#170](https://github.com/mtgezgin/BookHub/pull/170), 2026-12-08)

- **CI'da tek test düştü** (`TestPublicChangeHookRealDB`): "Yazar" adlı bir öneriyi onaylıyor ve o adın
  kayıtlı olmasına güveniyordu; kaydı başka bir testin yönetici eklemesi (`LinkOrCreate`) açıyordu.
  Yerelde önceki koşulardan kalan kayıt yüzünden görünmedi. Test artık kendi açtığı yazarla öneriyor.
  Ders: test düzeneği değişince takım SIFIRDAN kurulmuş veritabanında da koşulur (CI'ın koşulu).

## ⚠️ Önemli noktalar

- `books.author` ile `book_authors` ayrışırsa arama ile yazar sayfası farklı şeyler gösterir. Tek
  yazma yolu (adım 3) ve ikisini karşılaştıran bir test bunun güvencesi; `make` hedefi olarak bir
  tutarlılık sorgusu da eklenir.
- Yazar silme: kitabı olan yazar silinemez (`ON DELETE RESTRICT`).
- Yazar sayfası onaylanmamış kitabı ve yalnız onaylanmamış kitabı olan yazarı göstermez.
- Yazar biyografisi düz metindir; React öğesi olarak çizilir (ham HTML yasağı, CLAUDE.md).

## 🧪 Doğrulama (başarı ölçütleri)

1. Yayındaki her kitap en az bir yazar kaydına bağlı (canlıda sayımla doğrulanır: yazar sayfalarındaki
   kitap toplamı ile katalog toplamı, ortak yazarlılar hesaba katılarak).
2. Ortak yazarlı kitap her yazarının sayfasında görünür; adlar kapaktaki sırayla yazılır.
3. Yazar sayfası yayında olmayan kitabı göstermez.
4. Arama yazar adını eskisi gibi bulur ("dostoyevski", "orhan kemal").
5. Okur var olan bir yazarı farklı büyük/küçük harfle önerirse aynı kayda bağlanır; olmayan yazar
   yönetici çözmeden onaylanamaz.
6. Edebiyat sayfası yazarları ve kitapları kararlı sayfalamayla listeler; paylaşılan adres aynı
   sayfayı açar.
7. Yazar ve edebiyat sorguları 500 bin kitapta index kullanır; süreler spec'e yazılır.
8. Yeni sayfalarda axe ihlali yok; klavyeyle gezilebilir.

## ✅ Tamamlanma

### 19A — yayın ve canlı doğrulama (2026-12-02)

- **Yayın:** PR [#149](https://github.com/mtgezgin/BookHub/pull/149) `main`'e girdi (`eaf753b`). CI ve Deploy yeşil; Deploy migration `0021`'i şifreli
  yedekten sonra uyguladı ve `release`'i ilerletti. Web 12:24, API 12:25 UTC'de yeni sürümü sunmaya
  başladı (web: paketin `last-modified` tarihi; API: `/api/books/1` cevabında `authors`).
- **Canlı sayım** (herkese açık API'den, salt okunur; kabul kriteri 1 ve 2):
  - Katalogdaki 53 kitabın hepsi en az bir yazar kaydına bağlı; yazarsız kitap 0.
  - 50 yazar, 58 kitap–yazar bağı (50 tek yazarlı kitap + ortak yazarlı üç kitabın 2 + 2 + 4 yazarı).
  - Her kitabın `author` metni, `authors` adlarının kapak sırasıyla birleşimine eşit (fark 0).
  - 50 yazar sayfasının her biri: `book_count` ve kitap listesi katalogla aynı; sayfalardaki kitap
    toplamı 58.
- **Arama** (kriter 4): "dostoyevski" 2, "orhan kemal" 1 sonuç.
- **Live check yeşil** ([koşu](https://github.com/mtgezgin/BookHub/actions/runs/46880912662)): inceleme senaryosu ve yazar senaryosu (kitap → yazar
  sayfası → yenileme → kitap → olmayan yazar adresi); geçici hesaplar silindi.
- **Doğrulanamayan:**
  - `api` loglarında yayından sonra yeni `ERROR` satırı olup olmadığı (Northflank paneli; asistanın
    erişimi yok).
  - Moderasyondaki yazar çözme diyaloğu canlıda (canlı kontrol senaryosunda yok; yerel E2E'de ve CI'da
    yeşil). Kriter 5'in canlıdaki kanıtı bu yüzden yalnız testlerdir.
  - Kriter 8 (axe) canlıda ölçülmedi; yerel E2E'de yazar sayfası ve diyalog ihlalsiz.
- **Açık kalan:** #144 kapanmadı; 19B (edebiyatlar) ve 19C (daraltma) aynı issue'da. 19A ile yeni
  kodun yayını arasında eski kodla yayına alınmış kitap yok (sayım: yazarsız 0).

### 19C — yayın ve canlı doğrulama (2026-12-08)

- PR [#170](https://github.com/mtgezgin/BookHub/pull/170) `main`'e girdi (`101d9fc`).
  [Deploy](https://github.com/mtgezgin/BookHub/actions/runs/48151426593) üç işiyle yeşil: "Plan + migrate"
  yeni migration olarak yalnız `0024_approved_book_has_author.sql`'i saydı ve uyguladı (ön denetim
  takılmadı; taşıma fonksiyonu canlıda vardı), sonra Release ve Verify live.
- **Sürüm:** `/health` ve `/version.txt` `101d9fc`; `release` = `main` = `101d9fc`.
- **Live check yeşil** ([koşu](https://github.com/mtgezgin/BookHub/actions/runs/48152018085)): yazar, edebiyat
  ve inceleme senaryoları.
- **Sayım** (herkese açık API'den, salt okunur): yayındaki 53 kitabın 53'ünün yazar kaydı var
  (yayından önceki sayımla aynı; kriter 1).
- **Doğrulanamayan:** yönetici uçlarının yeni gövdesi canlıda elle denenmedi (canlıda elle hesap
  açılmaz); kanıtı CI'daki handler ve entegrasyon testleri ile E2E işindeki `mvp_smoke.sh`.
  `api` loglarında yayından sonra `ERROR` olup olmadığına bakılmadı (panel, kullanıcıda).
- **Takip:** `UpdateBookDetails` sorgusundaki kullanılmayan `author` parametresi (`sqlc` ile
  yeniden üretim gerekir). #144'ün kapatılması kullanıcı onayıyla.
