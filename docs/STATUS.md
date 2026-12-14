# BookHub — Durum & Devir (STATUS)

> **Yeni bir konuşma bunu İLK okusun.** Nerede olduğumuzu, kararları ve sıradaki adımı özetler.
> Yalnız GÜNCEL durumu taşır; bir fazda ne yapıldığı [phases/](phases/) belgelerinde, sıra
> [ROADMAP.md](ROADMAP.md)'de. "Neyin ne olduğu" için: [PROJECT_MAP.md](PROJECT_MAP.md).

**Son güncelleme (2026-12-07):** Faz 1–16d canlıda · repo public (MIT) · canlı veritabanının şifreli
yedeği canlıda · **Faz 17 (okuma takibi ve inceleme) ve 17C (zengin metinli inceleme) canlıda** · **Faz 19A (yazar kaydı ve yazar sayfası) canlıda** ([Sıradaki](#sıradaki)). MVP (Faz 1–7, brief §15;
`backend/scripts/mvp_smoke.sh`) + altyapı rayı (Docker, React, CI/CD, NGINX, Kubernetes) + oturum
sertleştirme (Faz 13) + ürün fazları 14–16d.

- **Canlıda (2026-10-04'ten beri):** Northflank (`web` public, `api` private) + Supabase (Frankfurt) +
  Upstash — https://p01--web--4x2qb6s8vg5j.code.run · [DEPLOYMENT.md](DEPLOYMENT.md).
- **Süreç:** issue/PR şablonları, testlere bağlı yayın (`release` dalı + Deploy iş akışı; `main`'e her
  merge = yayın), [CLAUDE.md](../CLAUDE.md) kuralları, makinenin denetlediği kurallar (`scripts/checks.sh`:
  git kancaları + CI'da Kurallar) · [PROCESS.md](PROCESS.md).
- **`main` koruması (2026-11-19):** değişiklik yalnız PR'la; **8 zorunlu kontrol**: Kurallar, Backend,
  Frontend, E2E, Yükseltme, İmaj taraması (Trivy), Bağımlılık incelemesi, SonarCloud. Birleşen dal
  kendiliğinden silinir. Secret scanning, push protection ve Dependabot güvenlik uyarıları açık.
- **Yol haritası:** hedef "üretim kalitesinde demo"; sıra ve gerekçe [ROADMAP.md](ROADMAP.md)'de. Site bugün
  **demo**: kayıt ekranında ve README'de uyarı var ([#64](https://github.com/mtgezgin/BookHub/issues/64)).
  **Sıradaki hedef kapalı beta** (kullanıcı kararı, 2026-12-13; [PRODUCT_REVIEW](PRODUCT_REVIEW.md) §8):
  davet, beta kapısı karşılanınca.
- **İkinci inceleme (2026-11-17):** [REVIEW_FEEDBACK](REVIEW_FEEDBACK.md) F20–F40. Düzeltmeler Faz 17'den
  önce partiler hâlinde (kullanıcı kararı): A, B, index'ler, arayüz sağlamlığı, yayın güveni canlıda
  (PR #90–#95, 2026-11-18); katalog sorguları Faz 16c olarak canlıda (PR #102, 2026-11-19); kapak
  önerisi (PR #104) ve CI iyileştirmeleri (PR #109) canlıda; arayüz veri katmanı Faz 16d olarak canlıda
  (PR #112, 2026-11-22); şifreli yedek canlıda (PR #101, 2026-11-23).
- **Canlı izleme:** her yayında Deploy'un **Verify live** işi iki servisin `release`'teki commit'i
  bildirmesini bekler ve **Live check** ardından kendiliğinden koşar (REVIEW_FEEDBACK F22, 2026-12-05);
  Live check girişli akışları da geçici bir okur ve yöneticiyle sınar (okuma şeridi ve özet, inceleme,
  moderasyon ekranı, rol sınırı; F41, [#180](https://github.com/mtgezgin/BookHub/issues/180), 2026-12-11);
  günde bir erişilebilirlik (`uptime.yml`, #63; GitHub koşuyu saatlerce geç başlatabiliyor), haftalık
  imaj taraması (`scan.yml`, #48), her PR'da bağımlılık incelemesi. Süreli Trivy istisnası yok
  ([#106](https://github.com/mtgezgin/BookHub/issues/106)). Northflank sağlık kontrolleri
  tanımlı (2026-12-09); hata izleme henüz yok · [PROCESS §7](PROCESS.md).
- **Gözlemlenebilirlik (2026-11-18):** API OpenTelemetry ile iz ve metrik üretiyor; yerelde
  `make obs-up` (Grafana :3002, Prometheus :9090). **Canlıda açık (2026-12-02'den beri):** API izleri ve metrikleri doğrudan Grafana Cloud'a gönderiyor
  ([#96](https://github.com/mtgezgin/BookHub/issues/96); kullanıcı kurdu, 2026-12-07'de panellerden doğrulandı:
  izlerde HTTP, sorgu ve Redis adımları, pano veri gösteriyor, bellek etkisi yaklaşık +2 MiB). Alarm (2026-12-09): Grafana'da iki kural,
  e-postayla bildirir · [PROCESS §7](PROCESS.md).
- **Bekleyen operasyon işleri:** sağlamlaştırma partisinden kalanlar
  ([#152](https://github.com/mtgezgin/BookHub/issues/152), [Sıradaki](#sıradaki)). Şifreli yedek haftalık
  koşuyor ([#100](https://github.com/mtgezgin/BookHub/issues/100) kapandı); yayını geri alma bir kez
  denendi, adımları ve süreleri [PROCESS §5](PROCESS.md)'te (2026-12-06).
- **MCP sunucusu (2026-11-11):** `backend/cmd/mcp`, kataloğu bir modele altı salt okunur araçla açar; API'nin
  istemcisidir, imaja girmez ([#52](https://github.com/mtgezgin/BookHub/issues/52)) · [PROJECT_MAP](PROJECT_MAP.md).
- **Kubernetes öğrenimi ertelendi (kullanıcı kararı, 2026-11-09):** önce özellikler. `make k8s-up`'ın
  Windows düzeltmesi hazır ([#67](https://github.com/mtgezgin/BookHub/issues/67)).

> **Ortam notu (macOS):** Kabukta `go` bulunamazsa `export PATH="/opt/homebrew/bin:$HOME/go/bin:$PATH"`
> — git hook'ları da `go: command not found` ile bu yüzden patlıyor.
>
> **Ortam notu (Windows, 2026-11):** araçlar winget ile (Go, gitleaks, golangci-lint, kind, kubectl,
> make); kabuk Git Bash. Git Bash `/api/yok` gibi `/` ile başlayan argümanları Windows yoluna
> çeviriyor: `gh`'ye böyle bir değer verirken `MSYS_NO_PATHCONV=1` kullan. Yerel `.env` şablonla
> aynı; canlı sırlar yerelde tutulmaz.

---

> **Öğrenme modu (20 Eylül 2026'da yeniden kuruldu):** teori önce, minik deney, sonra kod —
> ayrıntı ve sonraki oturumun başlangıç noktası: [LEARNING_PLAN.md](LEARNING_PLAN.md).

## Faz durumu

| Faz | Konu | Durum |
|---|---|---|
| 0 | Repo + git | ✅ |
| 1 | Minimal Go API (/health, config, graceful shutdown, CI, hook'lar) | ✅ |
| 2 | Postgres + kitap/tür CRUD + many-to-many | ✅ |
| 3 | Auth + roller (JWT, bcrypt, refresh token, admin guard) | ✅ |
| 4 | Öneri + moderasyon (state machine, audit log) | ✅ |
| 5 | Yorum + puan (ON CONFLICT, tx-içi agregat, eşzamanlılık) | ✅ |
| 6 | Ağırlıklı puan (Bayesian, top-rated) | ✅ |
| 7 | Redis cache + rate limit + yük testi — **MVP sonu** | ✅ |
| 8 | Docker imajı + compose (`app` profili) | ✅ |
| 9 | Frontend (React + Vite) | ✅ |
| 10 | CI/CD (servis konteynerleri, E2E, release) | ✅ (canlı: Northflank, 2026-10-04) |
| 11 | NGINX (tek origin, CSP, güvenilen proxy) | ✅ |
| 12 | Kubernetes (kind'da doğrulandı) | ✅ |
| 13 | Oturum sertleştirme (httpOnly çerez, token ailesi + reuse, CSRF, parola değişimi, Playwright) | ✅ |
| 14 | Arayüz yeniden tasarımı (tasarım token'ları, shadcn/ui bileşenleri, erişilebilirlik, katalog sıralaması) | ✅ (canlı, gerçek kapaklar dahil) |
| 15 | Kişisel kitaplık (durum, Kitaplığım sayfası, kart rozetleri; migration 0010) | ✅ (canlı 2026-10-25) |
| 16 | Eser ve baskı (`editions`, "Diğer baskılar" şeridi; migration 0011–0013, genişlet → daralt) | ✅ (canlı 2026-11-15) |
| 16b | Türkçe duyarlı arama ve yazarken arama (migration 0014) | ✅ (canlı 2026-11-18) |
| 16c | Katalog sorguları: tür süzgeci, sayım, derin sayfa (500 bin kitapta ölçüldü) | ✅ (canlı 2026-11-19) |
| 16d | Arayüz veri katmanı: TanStack Query | ✅ (canlı 2026-11-22) |
| 17 | Okuma takibi ve inceleme (raf ve ilerleme, okuma kısıtları, incelemeler; migration 0016–0018) | ✅ (canlı 2026-11-26; canlı doğrulama 2026-11-27) |
| 17C | Zengin metinli inceleme ve seçici spoiler (belge olarak saklama, `internal/richtext`, Tiptap düzenleyicisi; migration 0019 genişletme, 0020 daraltma) | ✅ (canlı 2026-11-28; daraltma canlı 2026-11-30, #141) |
| 19A | Yazar kaydı (genişletme): `authors`, `author_names`, `book_authors` (migration 0021), yazar sayfası, kitapta yazar bağlantıları, moderasyonda yazar çözme | ✅ (canlı 2026-12-02, #144) |
| 19B | Edebiyatlar: `literatures`, `authors.literature_id` (migration 0022), demo verisi (0023: 12 edebiyat, 33 yazar), okuma ve yönetici uçları; arayüz (liste, edebiyat sayfası, yazar ve kitap sayfasından bağlantı) | ✅ (backend canlı 2026-12-03, #151; arayüz canlı 2026-12-07, #168) |
| 19C | Daraltma: yayındaki kitabın yazar kaydı veritabanı kuralı (migration 0024, ertelenmiş kısıt tetikleyicileri); yönetici kitap uçları yalnız `author_ids` alır | ✅ (canlı 2026-12-08, #170) |
| 20 | Okuma özeti ve kişisel ana sayfa: `GET /api/me/reading-stats` (yıllık sayılar, aylara göre dağılım, o yıl bitenler), Kitaplığım'da "Özet" sekmesi, ana sayfada "Şu an okuyorum" şeridi (hızlı ilerleme, bitirme). Migration yok | ✅ (backend canlı 2026-12-10, #177; arayüz canlı 2026-12-10, #178) |

Bir fazın uçları, kararları, ölçümleri ve commit'leri kendi belgesinde: [phases/](phases/).
MVP tanımı `backend/scripts/mvp_smoke.sh` ile doğrulanır (30 kontrol).

## Sıradaki

Sıra tek yerde: [ROADMAP.md](ROADMAP.md). Kısaca:

1. **Sağlamlaştırma partisi — bitmek üzere** (kullanıcı kararı, 2026-12-02;
   [#152](https://github.com/mtgezgin/BookHub/issues/152)). Biten: web imajı resmi `nginx`'e taşındı (#106),
   yayın doğrulaması (F22), geri alma provası (F39), Sonar borcu (#125), belge temizliği. Erişilebilirlik
   kontrolünü sıklaştırmaktan vazgeçildi (kullanıcı kararı, 2026-12-06). Telemetri canlıda
   ([#96](https://github.com/mtgezgin/BookHub/issues/96)) ve `api` loglarına bakıldı (2026-12-07: son 7 günde
   `ERROR` yok). Northflank sağlık kontrolleri 2026-12-09'da panelden tanımlandı (`api` → `/health`,
   `web` → `/healthz`; readiness ve liveness, HTTP, port 8080); dördü de geçiyor. Partide açık iş kalmadı.
2. **Ürün hattı (sürüyor; sıra 2026-12-08'de değişti, [ROADMAP](ROADMAP.md) § Kararlar):** yazarlar ve edebiyatlar tamam (19A–19C canlıda,
   [spec](phases/phase-19-authors-literatures.md)). Vitrin tamam (README, meta açıklama, GitHub;
   2026-12-09, PR #173). Okuma özeti ve kişisel ana sayfa canlıda (Faz 20, 2026-12-10,
   [#175](https://github.com/mtgezgin/BookHub/issues/175), [spec](phases/phase-20-reading-summary.md); issue
   2026-12-11'de kapandı: girişli akış ve klavye adımı Live check'in okur senaryosuyla doğrulandı). Sıra 2026-12-13'te yeniden değişti (kapalı beta kararı): küçük arayüz paketi
   ([#185](https://github.com/mtgezgin/BookHub/issues/185); **canlıda 2026-12-14**, PR #189) → beta kapısı (özel alan adı kullanıcıda) → katalogun ilk dalgası
   (CAT-06) → davet. Beta sırasında 17D ([#146](https://github.com/mtgezgin/BookHub/issues/146)) ve notlar geri bildirime göre;
   SOC-04 + VIS-01 açık kayda yakın.
3. **Teknik hat, parti dışında (zamanı açık):** CodeQL ve SonarCloud'da test kapsamı (CI öğrenme adımları),
   `PROD_DATABASE_URL`'i bir GitHub ortamına taşımak, Supabase Security Advisor'ın 7 `search_path` uyarısı
   (ROADMAP teknik hat), [REVIEW_FEEDBACK.md](REVIEW_FEEDBACK.md)'deki öteki açık bulgular.
4. **Kural:** yeni fikir önce [FEATURE_REQUESTS.md](FEATURE_REQUESTS.md)'e yazılır. Issue yalnız
   "Şimdi" fazı ve teknik hat için açılır ([ROADMAP § Kurallar](ROADMAP.md#kurallar)).

## Ortam / gerçekler

- **Go toolchain:** macOS 1.27.1 (Homebrew), Windows 1.27.0 (winget; 2026-11-19'da bakıldı); `go.mod` daha yenisini isteyince Go o sürümü kendisi indirir · `go.mod`: `go 1.27.4` (Docker derleme imajıyla aynı yama, #75; 1.27.2 CVE-2026-111943 yüzünden bırakıldı, #47) · module `github.com/mtgezgin/bookhub/backend`.
- CLI'lar `~/go/bin`: goose v3.27.2, sqlc v1.31.1. golangci-lint v2.14.0 Homebrew'dan (CI'da da v2.14.0
  pinli); `~/go/bin`'deki eski v1.64.8 PATH'te arkada kalıyor.
- Docker Desktop + `docker compose up -d` → Postgres 16 (`127.0.0.1:5432`) + Redis 7 (`127.0.0.1:6380` — 6379 başka projenin). Veri named volume'da.
- Tüm uygulama: `make app-up` → http://localhost:3000 · Kubernetes: `make k8s-up` / `make k8s-down` (kind).
- Canlı: Northflank, `release` dalından yayınlanıyor; `release`'i yalnız Deploy iş akışı ilerletir — [PROCESS.md](PROCESS.md) §5.
- `.env` = `.env.example` kopyası (dotenv YOK: `set -a; source .env; set +a` ile yükle).
- Testler: `go test -race ./...` (DB'siz, CI gibi) · `TEST_DATABASE_URL="$DATABASE_URL" go test -race ./...` (DB'li).
- Commit kimliği: repo-yerel `user.email`, GitHub'ın noreply adresi
  (`…@users.noreply.github.com`). Repo public; yeni commit'lere kişisel e-posta yazılmaz. Eski
  commit'lerdeki adres, public yapılırken bilerek bırakıldı (2026-11-09).
- **Git kancaları** (`.githooks/`): pre-commit `scripts/checks.sh staged` + gofmt/vet; commit-msg atlama
  bayrağı; pre-push golangci-lint + `go test -race` + (frontend değiştiyse) vitest. Mac'teki Claude Code
  kurulumunda ayrıca güvenlik incelemesi, review paneli ve kapsam eklenti kancaları vardı; bu Windows
  makinesinde kurulu değil (2026-11-19'da bakıldı).
- **Windows'ta eksik araçlar:** `actionlint` ve `shellcheck` kurulu değil; kancalar bu kontrolleri atlar
  ve CI'daki Kurallar denetler. Yerelde Docker'la koşulur: `rhysd/actionlint:1.7.12`,
  `koalaman/shellcheck:stable`. `checks_test.sh`'ı CI'daki gibi koşmak için actionlint'i Docker'da çağıran
  küçük bir sarmalayıcı PATH'e konur.

## Kilit kararlar (yeniden tartışma — [PROJECT_BRIEF.md](PROJECT_BRIEF.md) §7 & §18)

- dev = lokal Docker, prod = Supabase/Upstash; geçiş yalnızca `DATABASE_URL`/`REDIS_URL` ile.
- sqlc + pgx, ORM yok. Identifier'lar İngilizce, yorum/mesajlar Türkçe (GO_CONVENTIONS §9).
- Ratings: `UNIQUE(user_id,book_id)` + `ON CONFLICT`, tx-içi agregat; `weighted_score` query-time.
- Service katmanı yalnızca gerçek iş mantığı olan yerde (auth, moderasyon, puan).

## Doküman haritası

- [ROADMAP.md](ROADMAP.md) — "hangi sırayla ve neden?" (Faz 15+ ve teknik hat).
- [PROJECT_MAP.md](PROJECT_MAP.md) — "neyin ne olduğu" (dosya dosya, istek yolculuğu, araçlar).
- [PROJECT_BRIEF.md](PROJECT_BRIEF.md) — ürün + ilk roadmap (§11, Faz 1–12) + kararlar (§18, §19).
- [phases/](phases/) — faz rehberleri · [GO_CONVENTIONS.md](GO_CONVENTIONS.md) · [WHY_GO_VS_TS.md](WHY_GO_VS_TS.md)
- [learning-notes/](learning-notes/) — sorulan kavramların kalıcı notları (`/not` skill'i ekler).
- **Canlı backlog'lar:** [REVIEW_FEEDBACK.md](REVIEW_FEEDBACK.md) — inceleme bulguları + çözüm
  kayıtları (kutuyu ancak kabul kriteri doğrulanınca işaretle) · [FEATURE_REQUESTS.md](FEATURE_REQUESTS.md)
  — ürün/özellik istekleri (senin sahipliğinde; ajanlar buraya kendiliğinden yazmaz).
