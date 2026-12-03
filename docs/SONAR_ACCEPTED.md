# Sonar'da gerekçeyle kabul edilen bulgular

SonarCloud'un `main`'de gösterdiği bulgulardan **kodla düzeltilmeyenler** ve nedenleri bu dosyada durur.
Kural (2026-11-25): Sonar bulgusu her zaman düzeltilir; düzeltilmeyecekse gerekçesi açıkça yazılır.
Gerekçeler tek tek PR'lara dağılmaz, burada toplanır
([#125](https://github.com/mtgezgin/BookHub/issues/125), kabul kriteri 3).

Panelde "Accepted" işaretlemek kullanıcı işidir; asistanın Sonar'da kendi yazma yetkisi yoktur. 2026-12-03'teki
işaretleme ve dışlama, kullanıcının isteğiyle ve tarayıcıdaki oturumuyla yapıldı.
`.sonarcloud.properties` bulgu yoksaymayı desteklemez.

## Durum (2026-12-03)

- Kaynak: `main`'in 2026-12-02 analizi. 221 açık bulgu, hepsi kod kokusu (hata 0, güvenlik açığı 0).
- #125 işi bunların 177'sini kodla düzeltir. Kalan 44 aşağıda, altı grupta.
- Birleştirmeden sonra panelde `main` için bu 44 bulgunun kalması beklenir: `typescript:S6819` 13,
  `typescript:S6845` 1, `typescript:S6853` 1, `plsql:S1192` 26, `plsql:S1138` 2, `plsql:SelectStarCheck` 1.
  Başka bir bulgu görünürse bu listede yoktur; ayrıca ele alınır.
- **Birleştirmeden sonra (2026-12-03, `main`'in `29e4eea` analizi): 51 açık bulgu.** 44'ü bu listedekiler;
  7'si arada birleşen Faz 19B ile gelen yeni `plsql:S1192` bulguları (§5). Panelde yapılanlar:
  - `plsql:S1192` için dışlama kuruldu: "Ignore Issues on Multiple Criteria", kural `plsql:S1192`, yol
    `backend/**/*.sql`. Ayar bir sonraki analizde uygulanır; o analize kadar 33 bulgu açık görünür.
  - Öbür 18 bulgu (grup 1-4 ve 6) tablodaki gerekçeyle "Accepted" işaretlendi.
- Faz 17A-1'de gerekçesi yazılan 12 bulgunun ([spec](phases/phase-17-reading-reviews.md)) 6'sı test
  karmaşıklığıydı; #125 işinde kodla düzeldi. Kalan 6'sı (`library.sql`'de 5, raf kontrolünün grubu 1)
  bu listenin içindedir.

## Gruplar

Panelde toplu işaretleme için: Issues sayfasında kurala göre süz, grubun bulgularını seç, "Bulk Change" ile
"Accept" de ve son sütundaki cümleyi açıklamaya yapıştır.

| # | Kural | Adet | Yer | Panele yazılacak gerekçe |
|---|---|---|---|---|
| 1 | `typescript:S6819` (`role="status"`) | 4 | yükleniyor iskeletleri | İskelet kabı blok öğeler içerir; `<output>` yalnız metin düzeyinde içerik alır. |
| 2 | `typescript:S6819` (`role="group"`) | 9 | süzgeç ve sıralama düğme grupları, raf kontrolü | Form alanı grubu değil, aç/kapa düğme grubu; `<fieldset>` anlamca uymuyor. |
| 3 | `typescript:S6845` | 1 | `EditionStrip.tsx` | Kaydırılabilir bölge; klavyeyle kaydırmanın tek yolu odaklanabilmesi. |
| 4 | `typescript:S6853` | 1 | `ui/label.tsx` | Sarmalayan etiket bileşeni; denetim her kullanımda içine konur. Yanlış pozitif. |
| 5 | `plsql:S1192` | 26 | migration'lar (9), sqlc sorguları (17) | SQL dosyasında sabit yok; canlıya çıkmış migration değiştirilmez. |
| 6 | `plsql:S1138`, `plsql:SelectStarCheck` | 3 | migration'lar (2), `books.sql` (1) | Canlıya çıkmış migration değiştirilmez; `books.sql`'deki EXISTS ölçülerek seçildi. |

Satır numaraları #125 işi birleştikten sonraki hâle göredir.

## 1. `role="status"` taşıyan yükleniyor iskeletleri (4)

Sonar `<output>` öneriyor. Dört yer de sayfa yüklenirken gösterilen iskeletin kabıdır:

- `frontend/src/pages/Author.tsx:42`
- `frontend/src/pages/BookDetail.tsx:68`
- `frontend/src/pages/Home.tsx:230`
- `frontend/src/pages/Library.tsx:152`

Neden değişmedi: kabın içinde blok düzeyinde öğeler var (`Skeleton` bir `<div>`; ana sayfada ve kitaplıkta
kart ızgarası). HTML'de `<output>` yalnız metin düzeyinde içerik alabilir; kap `<output>` yapılırsa geçersiz
HTML olur. `role="status"` ARIA'da durum bildirimi için tanımlı roldür; kabın adı (`aria-label`)
"… yükleniyor"dur.

Aynı kuralın tek satırlık metin taşıyan örneği (ana sayfadaki arama ipucu) `<output>`'a çevrildi; orada
öneri doğruydu.

## 2. `role="group"` taşıyan düğme grupları (9)

Sonar `<fieldset>`, `<details>`, `<optgroup>` ya da `<address>` öneriyor.

- `frontend/src/components/ShelfControl.tsx:144` (Kitaplık)
- `frontend/src/pages/BookDetail.tsx:42` (puan yıldızları)
- `frontend/src/pages/Home.tsx:36` (Sıralama), `:187` (Türler)
- `frontend/src/pages/Library.tsx:101` (Durum), `:123` (Türler), `:131` (Puanım), `:138` (Sıralama)
- `frontend/src/pages/admin/Moderation.tsx:107` (Durum)

Neden değişmedi: `<fieldset>` bir formun alanlarını gruplar. Buradaki sekiz grubun içinde form alanı yok;
her biri seçili olanı `aria-pressed` ile bildiren düğmelerden oluşur (süzgeç, sıralama, puan). Raf
kontrolünün grubunda durum satırı, ilerleme çubuğu, düğmeler ve paneller var. Önerilen öbür üç öğe bu işle
ilgisizdir. `role="group"` ile grubun adı bu yapı için geçerli ARIA'dır; uçtan uca testler grupları bu rolle
ve adla bulur. Karar ilk kez Faz 17A-1'de raf kontrolü için yazıldı; dokuz grup aynı biçimdedir.

Gerçek form alanı grubunda `<fieldset>` kullanılıyor: `frontend/src/components/ShelfForms.tsx` (birim seçimi).

## 3. `tabIndex` etkileşimsiz öğede (1)

- `frontend/src/components/EditionStrip.tsx:22`

"Diğer baskılar" listesi dar ekranda yatay kayar (`overflow-x-auto`) ve içinde odaklanabilecek bağlantı
yoktur. Liste odaklanamazsa klavye kullanıcısı sığmayan baskıları göremez. `tabIndex={0}` bunu sağlar;
listenin adı (`aria-labelledby`) ve odak halkası vardır. Kaydırılabilir bölgenin klavyeyle erişilebilir
olması erişilebilirlik gereğidir; kural bu durumu ayırt etmiyor.

## 4. Etiket denetime bağlı değil (1)

- `frontend/src/components/ui/label.tsx:6`

`Label`, `<label>` öğesini saran ortak bileşendir. Denetim (`Input`, `Textarea`, `select`) her kullanımda
etiketin **içine** konur; tarayıcı bu yapıda ikisini kendiliğinden bağlar. Sonar bileşenin tanımına tek
başına bakıyor, içine ne konduğunu görmüyor. Yanlış pozitif. Kullanım yerleri: `Auth.tsx`, `Suggest.tsx`,
`ShelfForms.tsx`, `ReadingHistory.tsx`, `ReviewSection.tsx`, `admin/Moderation.tsx`.

## 5. Tekrarlanan metni sabite çevir, `plsql:S1192` (26)

Sonar bu dosyaları PL/SQL diye okuyor. Düz SQL dosyasında sabit tanımlanamaz.

**Canlıya çıkmış migration'lar (9).** Canlıya çıkmış migration dosyası değiştirilmez (CLAUDE.md).

- `backend/migrations/0003_moderation.sql:10` iki bulgu: `'PENDING'`, `'REJECTED'` (durum değerleri: kısıtlar,
  index ve geri alma adımı)
- `backend/migrations/0012_demo_editions.sql:34`, `:35`, `:39`, `:42`, `:44`, `:52` altı bulgu: demo verideki
  yayınevi ve yazar adları
- `backend/migrations/0014_book_search.sql:67` bir bulgu: `'simple'` (metin arama yapılandırmasının adı)

**sqlc sorgu dosyaları (17).** Her sorgu bağımsız bir deyimdir; dosyada ortak sabit yoktur.

- Parametre adları (13): `sqlc.arg('user_id')` içindeki metin bir değer değil, sqlc'nin Go alanına çevirdiği
  addır. `authors.sql:33` (`author_id`), `:82` (`book_id`); `books.sql:47` (`limit`, `offset`), `:57`
  (`genre_id`); `comments.sql:10` (`book_id`); `editions.sql:19` (`cover_url`), `:20` (`page_count`);
  `library.sql:33` (`user_id`), `:34` (`status`), `:74` (`edition_id`), `:78` (`book_id`); `users.sql:62`
  (`user_id`).
- Değerler (4): `'APPROVED'` (`books.sql:23`, `library.sql:27`, `ratings.sql:15`) ve `'relevance'`
  (`books.sql:153`). Yayındaki kitabın durum değeri ve sıralama seçeneğinin adı; her sorguda açık yazılır.

Dosyalar `backend/sql/queries/` altındadır.

**Sonradan gelenler (7).** Faz 19B (#151) bu iş sürerken birleşti ve aynı kuraldan yedi bulgu getirdi:
`backend/migrations/0023_demo_literatures.sql:26`-`:31` altı bulgu (demo verideki edebiyat adları) ve
`backend/sql/queries/literatures.sql:21` bir bulgu (`'APPROVED'`). Gerekçe aynı; toplam 33.

**Karar (kullanıcı, 2026-12-03): panelde dışlama.** Her yeni sorgu ve her yeni migration aynı bulguyu yeniden
ürettiği için tek tek "Accepted" yerine kural dışlandı: Administration → General Settings → Analysis Scope →
"Ignore Issues on Multiple Criteria", kural `plsql:S1192`, yol `backend/**/*.sql`. Ayarın otomatik analizde
uygulandığı, kurulduktan sonraki ilk `main` analizinde doğrulanır; uygulanmazsa 33 bulgu "Accepted" işaretlenir.

Denenmeyen seçenek: sqlc'nin `@ad` kısaltması parametre adlarındaki bulguları kaynağında kaldırabilir. Bütün
sorgu dosyalarının yazımını değiştirir, `sqlc.narg` için karşılığı yoktur ve Sonar'ın bu yazımı nasıl
okuyacağı ancak bir PR analizinde görülür.

## 6. EXISTS ve `SELECT *` (3)

- `backend/migrations/0013_drop_book_cover_pages.sql:17`, `plsql:S1138` ("EXISTS kullanma"). Canlıya çıkmış
  migration; bir kez çalışan veri taşıma adımı. Değiştirilmez.
- `backend/migrations/0004_comments_ratings.sql:52`, `plsql:SelectStarCheck`. `visible_comments` görünümünün
  tanımı; canlıya çıkmış migration, değiştirilmez. Postgres `*`'ı görünüm kurulurken kolon listesine açar;
  tabloya sonradan eklenen kolon görünüme kendiliğinden girmez.
- `backend/sql/queries/books.sql:117`, `plsql:S1138`. `CountBooksInGenre` tür süzgecini EXISTS ile yazar.
  Bu biçim ölçülerek seçildi (aynı dosyadaki açıklama: kimlikle ve koşulsuz yazılan EXISTS'te planlayıcı
  türün seyrek ya da yaygın olmasına göre yol seçer; 0,7–2,9 ms). Liste sorguları aynı koşulu aynı biçimde
  kullanır; sayım ile liste aynı kümeyi görür. Kural PL/SQL (Oracle) kural setinden gelir.

Aynı kuralların değiştirilebilen iki örneği düzeltildi: `genres.sql`'de `SELECT *` yerine kolon listesi ve
`ORDER BY name ASC`.
