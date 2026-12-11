# BookHub — proje kuralları

Bu dosya her Claude oturumunda ve AI review kapısında okunur. Kısa tutulur; ayrıntılar
bağlantılardaki dokümanlarda. Bir kural bir olaydan ya da incelemeden doğduysa yanına kaynağı
yazılır — kuralın "neden"i silinmesin.

## Proje

- Öğrenme projesi: Go API (chi, pgx, sqlc, goose, slog) + React/Vite + NGINX; Postgres + Redis.
- Canlı: Northflank'ta iki servis — `web` (NGINX + React, public) ve `api` (Go, **private**,
  port 8080). Veri: Supabase Postgres (session pooler) ve Upstash Redis. Ayrıntı:
  [docs/DEPLOYMENT.md](docs/DEPLOYMENT.md).
- Önce okunacaklar: [STATUS](docs/STATUS.md) (neredeyiz), [PROJECT_MAP](docs/PROJECT_MAP.md)
  (neyin ne olduğu), [GO_CONVENTIONS](docs/GO_CONVENTIONS.md) (nasıl yazıyoruz),
  [PROCESS](docs/PROCESS.md) (bir iş nasıl ilerliyor).

## Kullanıcıyla çalışma biçimi

- Kullanıcı öğreniyor: önce kavram ("hangi problemi çözüyor"), sonra küçük deney, en son
  üretim kodu — [LEARNING_PLAN §2](docs/LEARNING_PLAN.md).
- Üretim kodunu asistan yazabilir; kullanıcı okuyup onaylamadan **commit edilmez**, kullanıcı
  istemeden **push edilmez**.
- Titizlik riske göre ayarlanır (kullanıcı kararı, 2026-12-02;
  [PROCESS §3](docs/PROCESS.md#titizlik-riske-göre)): şema ya da veri taşıyan iş tam yoldan geçer
  (canlıdaki kodla uyum testi, ölçüm, bilerek bozma denemesi, adım adım onay). Yalnız arayüz ya da yalnız
  belge değişen işte ölçüm ve bozma turu yapılmaz; iş bütün olarak yazılır, tek onayla commit edilir.
  Güvenlik kuralları ve CI her işte aynıdır; oturuma, yetkiye ya da yayın yoluna dokunan iş tam yoldan geçer.
- Uygulama kodu için çoklu ajan iş akışı kullanılmaz; inceleme ve araştırma için serbest.
- Kullanıcı bir kavram sorduğunda açıklamadan sonra `/not` ile öğrenme notuna eklemeyi öner.
- Sırlar asistana verilmez: canlı değerleri kullanıcı parola yöneticisinden (Bitwarden) doğrudan
  panele/secret'a aktarır (`gh secret set …` değeri ekranda göstermeden sorar). Okunabilir kopyalar
  yalnız Bitwarden ve Northflank paneli; GitHub sırları geri okunamaz. (2026-11-23'e kadar macOS
  Keychain'di; kullanıcının artık Mac'i yok.)
- Commit kimliği kişisel hesaptır (repo-yerel `user.email`); iş hesabı kullanılmaz.

## Kod kuralları

- Identifier'lar İngilizce; yorum, log ve hata mesajları, test senaryosu adları Türkçe
  ([GO_CONVENTIONS §9](docs/GO_CONVENTIONS.md)).
- Katmanlar: handler → service → repository. Service yalnız gerçek iş mantığı olan yerde var
  (auth, moderasyon, puan); düz CRUD'a boş bir service katmanı eklenmez (§4).
- SQL yalnız sqlc ile (`backend/sql/queries` → `internal/db`); ORM yok, sorgu metni string
  birleştirmeyle kurulmaz (§6).
- Config yalnız env'den (12-factor), açılışta doğrulanır; dotenv paketi yok. Yeni değişken:
  `internal/config` + `.env.example` + DEPLOYMENT.md'deki tablo, üçü birlikte.
- Hata zarfı her yerde `{"error":{"code","message"}}`; ham hata istemciye gitmez.
- Arama: belge de sorgu da `search_fold`'dan geçer ([0014](backend/migrations/0014_book_search.sql)); metin
  araması `ILIKE` ya da `lower()` ile yazılmaz (Türkçe harfler veritabanının yerel ayarına göre değişir;
  [Faz 16b](docs/phases/phase-16b-search.md)).

## Güvenlik — review'da engelleyici

- Sır commit'lenmez. `.env` git dışı; `.env.example`'da yalnız herkese açık dev değerleri.
- Refresh çerezi `HttpOnly` + `Secure` + `SameSite=Strict` + `Path=/api/auth`; gevşetilmez.
- CSRF koruması (`http.CrossOriginProtection`) kaldırılmaz ya da atlanmaz. NGINX, API'ye Host'u
  portuyla iletir: `proxy_set_header Host $api_host;` (`$api_host` bir map; varsayılanı
  `$http_host`, yalnız Host hiç gelmezse `$host` — default.conf). Varsayılan dal `$host` yapılmaz.
- `X-Real-IP`'ye yalnız `TRUSTED_PROXIES`'ten gelen bağlantıda güvenilir.
- Loglar: parola, token, çerez, istek gövdesi ve e-posta hiçbir katmanda loglanmaz. Uygulama
  logu (`requestLogger`) yolu **sorgusuz** yazar. Ziyaretçi IP'si kötüye kullanım incelemesi
  için bilerek loglanır; canlıda yalnız NGINX logunun `X-Forwarded-For` alanında durur (API'nin
  `remote`'u orada NGINX'in iç adresi, çünkü `TRUSTED_PROXIES` boş —
  [DEPLOYMENT §5](docs/DEPLOYMENT.md)). NGINX'in erişim logu da yolu sorgusuz ve
  referrer'sız yazar (`log_format bookhub`, [default.conf](frontend/nginx/default.conf)); varsayılan biçime
  (`main`) dönülmez, kural `scripts/checks.sh`'ta ([öğrenme notu #11](docs/learning-notes/infra-and-devops.md)).
- İzler (OpenTelemetry) için de aynı kural: span'ler üçüncü bir tarafa gider; sorgu dizesi, başlık,
  gövde, SQL argümanı ve Redis anahtarı taşımaz. HTTP span'i yalnız method, rota kalıbı ve durum
  kodunu yazar ([observe.go](backend/cmd/api/observe.go)); veritabanı ve Redis donatması
  [internal/telemetry](backend/internal/telemetry/telemetry.go)'de tek yerde kurulur. Veriyi kendiliğinden
  yazan dört kütüphane seçeneği `scripts/checks.sh`'ta yasaklı (`check_telemetry_privacy`).
- İstek gövdeleri ayrı DTO + `DisallowUnknownFields` ile okunur (mass assignment yok); kaynak
  sahipliği servis ya da SQL katmanında kontrol edilir (IDOR yok).
- bcrypt cost ≥ 12; JWT algoritması sabit (HS256), `iss`/`aud`/`exp` doğrulanır.
- Arayüz ham HTML basmaz: `frontend/src` içinde `dangerouslySetInnerHTML`, `innerHTML`/`outerHTML` ataması
  ve `insertAdjacentHTML` kullanılmaz (`scripts/checks.sh` `check_raw_html`). Kullanıcının yazdığı metin
  (inceleme, yorum, görünen ad) React öğesi olarak çizilir; zengin metin de öyle
  ([ReviewDoc.tsx](frontend/src/components/ReviewDoc.tsx), [#135](https://github.com/mtgezgin/BookHub/issues/135)).
- CI/CD: `secrets.PROD_DATABASE_URL` yalnız deploy.yml'in migration adımında (aynı adımda
  migration öncesi şifreli yedek alınır) ve live-check.yml'in geçici hesap açan ve silen iki adımında
  kullanılır (yalnız `main`; Playwright adımına verilmez); `secrets.BACKUP_DATABASE_URL` yalnız backup.yml'de, `backup`
  ortamında (yalnız `main`). Bu sırlar başka bir iş akışına ya da işe eklenmez; `secrets: inherit` yok
  (`scripts/checks.sh` `check_secret_scope`). Yedek yalnız şifreli saklanır; gizli anahtar repoya ve
  GitHub'a girmez ([DEPLOYMENT](docs/DEPLOYMENT.md) "Yedek"). deploy.yml'in `if:` koşulu (başarılı + push + main + ci.yml +
  aynı depo) ve `permissions`'ı gevşetilmez; `pull_request_target` eklenmez; olay verisi `run:` içine
  `${{ }}` ile yazılmaz. CI işlerini atlatan bir değişiklik (`if: false`, `continue-on-error`)
  engelleyicidir. Action'lar commit SHA'sıyla sabitlenir, etiketle (`@v7`) çağrılmaz
  (`scripts/checks.sh` `check_action_pinning`; Dependabot SHA'yı ve sürüm yorumunu günceller).

## Veritabanı ve migration

- Migration'lar `backend/migrations` altında (goose, binary'ye gömülü). Canlıda
  `AUTO_MIGRATE=false`.
- Canlıya migration'ı yalnız Deploy iş akışı ([deploy.yml](.github/workflows/deploy.yml))
  uygular, yeni kod çıkmadan **önce**. Elle `manage migrate` yalnız acil durumda ve yalnız
  `main`'e girmiş, CI'ı yeşil bir commit'ten (normalde `origin/release`) çalıştırılır;
  merge edilmemiş bir daldan asla.
- Her migration **o an canlıda çalışan kodla geriye uyumlu** olmalı: önce genişlet → yayınla →
  sonra daralt. Daraltma (kolon/tablo silme, yeniden adlandırma) ayrı bir PR'dır ve ancak önceki
  genişletme yayını canlıda doğrulandıktan sonra merge edilir. Uyumsuz migration engelleyicidir.
- Canlıya çıkmış bir migration dosyası **değiştirilmez, silinmez, numarası yeniden
  kullanılmaz**; düzeltme yeni bir migration'dır. Neden: goose sürümü numarasıyla takip eder ve
  uygulanmış dosyanın yeni hâlini canlıya hiç uygulamaz (deploy.yml bu durumda durur).
- Repoya `supabase/` klasörü eklenmez: Supabase'in GitHub entegrasyonu açık ve o klasörü
  canlı veritabanına uygulayabilir. Şemanın tek kaynağı goose migration'larıdır.
- **Kabul edilmiş risk:** canlı API Supabase'e sahip (owner) kullanıcıyla bağlanıyor; ayrı,
  kısıtlı bir kullanıcı açılmayacak (kullanıcı kararı, 2026-10-05 —
  [REVIEW_FEEDBACK F05](docs/REVIEW_FEEDBACK.md)). Review'da yeniden engelleyici açılmaz.

## Altyapı

- `frontend/nginx/api-proxy.conf`'ta `proxy_pass http://api:8080;` sonuna `/` eklenmez: dosya
  regex bir location'da da include edildiği için NGINX hiç açılmaz. Northflank'ta API servisinin
  adı tam olarak `api`.
- `make smoke` ve `make e2e` veritabanına test verisi bırakır; **canlıya karşı çalıştırılmaz**.
  Tek istisna **Live check** iş akışıdır ([live-check.yml](.github/workflows/live-check.yml),
  `frontend/e2e-live/`; kullanıcı kararı, 2026-11-28: demo aşamasında yayın doğrulaması otomatik):
  her koşu rastgele parolalı geçici bir okur ve yönetici açar, bitince ikisini de siler
  (`scripts/live-check.sh`); geriye yalnız audit satırı kalır. Girişli doğrulama da buradan yapılır
  (kullanıcı kararı, 2026-12-11): okurun ve yöneticinin akışları bu iki geçici hesapla, ayrı senaryolarda
  sınanır; canlıda elle "bir bak" adımı bırakılmaz. `e2e-live/`'a **kalıcı kayıt bırakan** bir senaryo
  eklenmez: senaryo yazdığını kendi siler ya da yazdığı satır hesapla birlikte silinir (`users`'a
  `ON DELETE CASCADE`). Yöneticinin kataloğa yazan işlemleri (yazar, edebiyat, kitap, öneri onayı)
  hesapla silinmez; bunlar canlıda sınanmaz, yerel E2E'de sınanır, canlıda gerekirse kullanıcı elle
  yapar. Gerçek kullanıcılar gelince bu istisna yeniden değerlendirilir.
- Lokal: `make app-up` (http://localhost:3000), kapatmak `make down`. Testler: `make test`,
  `make test-db`, `make web-test`, `make e2e`.

## Süreç

Ayrıntı: [docs/PROCESS.md](docs/PROCESS.md).

- Her iş bir issue ile başlar (şablon: problem; Ready'den önce kapsam içi/dışı ve numaralı
  kabul kriterleri).
- Issue açarken: `gh issue create` YAML issue form'larını görmez (`-T` "no templates found"
  verir; cli/cli#5865). Kullanıcı açacaksa
  `https://github.com/mtgezgin/BookHub/issues/new?template=feature.yml` (ya da `bug.yml` /
  `incident.yml`) bağlantısını ver. Asistan açacaksa gövdeyi şablondaki başlıklarla yaz
  (`### Bağlam / problem`, `### Kapsam içi`, `### Kapsam dışı`, `### Kabul kriterleri` …) ve
  şablonun etiketlerini elle ekle: özellik `--label feature --label <P0|P1|P2>`, bug
  `--label bug --label needs-triage`, olay `--label incident`.
- Dal → PR (şablon) → CI yeşil → `main`. PR issue'ya `Refs #…` ile bağlanır; `Closes/Fixes`
  kullanılmaz (issue merge anında kapanırdı). Issue, yayından sonraki doğrulamayla elle kapanır.
- `main`'de CI yeşil bitince Deploy iş akışı (gerekirse migration uygular ve) `release` dalını
  o commit'e ilerletir; Northflank yalnız `release`'i yayınlar. `release`'e elle push edilmez.
- Commit mesajlarında `[skip ci]`, `[ci skip]`, `[no ci]`, `[skip nf]` gibi atlama bayrakları
  kullanılmaz: Northflank, aynı push'taki tek bir bayraklı commit yüzünden bütün yayını atlar.
- Makinenin denetleyebildiği kurallar `scripts/checks.sh`'ta (git kancaları + CI'da **Kurallar** işi,
  `rules.yml`). Bu dosyaya denetlenebilir bir kural eklenince betiğe ve `scripts/checks_test.sh`'a da
  eklenir; Kurallar kırmızıyken PR birleştirilmez.
- Yayından sonra doğrulama yapılır; doğrulanamayan her şey PR'da ya da issue'da açıkça yazılır.
- Canlıdaki bir olay "önleme kuralı" bulunmadan kapanmaz: bir test, bir alarm ya da bu dosyaya
  eklenen bir kural.
