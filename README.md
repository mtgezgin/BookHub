# 📚 BookHub

**Canlı:** https://p01--web--4x2qb6s8vg5j.code.run

> **Demo:** gerçek kullanıcıya açık bir hizmet değil. Kayıt olursan başka bir yerde kullandığın
> parolayı kullanma; e-posta adresi doğrulanmaz ve veriler her an silinebilir.

Kitap kataloğu, kişisel kitaplık ve okur topluluğu: katalogda ararsın, yazarları ve edebiyatları
gezersin; okuduklarını ve ilerlemeni takip eder, inceleme yazar, 1–10 puan verirsin. Kullanıcılar kitap
önerir, admin onaylar; "en iyiler" listesi basit ortalamayla değil **ağırlıklı (Bayes) puanla**
sıralanır.

| Ana sayfa | Kitap sayfası | Yazar sayfası |
|---|---|---|
| ![Ana sayfa: arama, tür süzgeci ve en sevilenler](docs/images/home.png) | ![Kitap sayfası: yazar, edebiyat, puan dağılımı, incelemeler](docs/images/book.png) | ![Yazar sayfası: kısa tanıtım ve kitapları](docs/images/author.png) |

Asıl amaç ürün değil **öğrenme**: TypeScript geçmişinden gelen biri için backend teknolojilerini
*neden var oldukları* üzerinden, Go ile, baştan sona bir üretim yığını kurarak öğrenmek. Kod
içindeki Türkçe yorumlar "neden böyle"yi anlatır; her faz bir kavram öğretir.

## Özellikler

- **Katalog:** Türkçe duyarlı arama (başlık/yazar; "ince memed" "İnce Memed"i bulur) ve yazarken arama,
  tür süzgeci, sıralama, sayfalama; kitap detayı, tür etiketleri. Eser ve baskı ayrımı: kitap sayfasında
  "Diğer baskılar". Sorgular 500 bin kitapta ölçülerek tasarlandı (milisaniyenin altında liste).
- **Yazarlar ve edebiyatlar:** her yazarın kendi sayfası (tanıtım, kitapları); yazarlar yazdıkları geleneğe
  göre edebiyatlara bağlanır (Türk, Rus, İngiliz edebiyatı…) ve edebiyat sayfasından gezilir. Yayındaki her
  kitabın en az bir yazar kaydı vardır; bunu veritabanı zorunlu kılar.
- **Kişisel kitaplık:** dört durumla gizli kitaplık (okumak istiyorum, şu an okuyorum, okudum, yarım bıraktım),
  kartlarda durum rozeti, süzgeçleri adreste duran "Kitaplığım" sayfası.
- **Okuma takibi:** tek tıkla okumaya başla; ilerlemeyi sayfa ya da yüzdeyle gir, bitir, yarım bırak, sonra
  sürdür; okuma geçmişi düzeltilebilir. İki sekmeden aynı anda yapılan güncelleme sessizce ezilmez
  (sürüm numarası, 409).
- **Okuma özeti ve kişisel ana sayfa:** giriş yapan okurun ana sayfasında "Şu an okuyorum" şeridi (tek
  alanla ilerleme, tek tıkla bitirme); Kitaplığım'da yıllık özet: biten okuma ve farklı kitap sayısı, aylara
  göre dağılım, o yıl bitenler.
- **İncelemeler:** kitap başına tek, düzenlenebilir, zengin metinli inceleme; spoiler işaretli metin okur
  açana kadar sayfada hiç yer almaz. Admin incelemeyi gizleyebilir.
- **Kimlik:** kayıt/giriş, JWT (HS256, algoritma sabitli) + tek kullanımlık, döndürülen refresh
  token **httpOnly çerezte** (`SameSite=Strict`, `Secure`); token **ailesi** + yeniden kullanım
  (reuse) tespiti ve mutlak oturum tavanı; parola değişimi tüm cihazları düşürür; USER/ADMIN
  rolleri; bcrypt (cost 12); zamanlama eşitlemeli giriş.
- **Moderasyon:** öneri → PENDING → onay/red/arşiv (durum makinesi), her karar aynı transaction'da
  append-only denetim kaydına.
- **Puan ve yorum:** 1–10 puan (kullanıcı başına bir, `ON CONFLICT`) ve puan dağılımı; ortalama/sayı her
  yazımda kaynaktan türetilir. Kısa yorumlar (yalnız admin siler, yumuşak silme).
- **Sıralama:** `WR = v/(v+m)·R + m/(v+m)·C` sorgu anında; Redis cache (~8.8× verim).
- **Koruma:** IP başına rate limit (Redis ile çok kopyada paylaşılan), güvenilen proxy'den gerçek
  IP, cross-origin yazma isteklerinin reddi (CSRF), CSP ve güvenlik başlıkları, root olmayan
  konteynerler, imaj ve bağımlılık açık taraması (Trivy, Dependabot, bağımlılık incelemesi).
- **İşletme:** testlere bağlı yayın (yalnız CI'ın test ettiği commit canlıya çıkar, migration'lar
  yeni koddan önce; yayından sonra canlı sürüm doğrulanır ve canlı senaryolar kendiliğinden koşar),
  sağlık kontrolleri, şifreli veritabanı yedeği, istek başına süre bütçesi, erişim logunda veritabanı ve
  Redis süresi, OpenTelemetry iz ve metrikleri (yerelde Grafana + Prometheus, canlıda Grafana Cloud ve
  e-postayla bildiren iki alarm kuralı).

## Yığın

| Katman | Teknoloji |
|---|---|
| API | Go 1.27 · chi · pgx/v5 · sqlc (ORM yok) · goose · slog · OpenTelemetry |
| Veri | PostgreSQL (yerelde 16; canlıda Supabase) · Redis 7 (canlıda Upstash) |
| Web | React 19 · TypeScript · Vite · react-router |
| Altyapı | Docker (distroless) · Docker Compose · NGINX · Kubernetes (kind) · GitHub Actions · Northflank |
| Kalite | Go testleri (gerçek Postgres/Redis) · vitest · Playwright · golangci-lint · SonarCloud · Trivy |

```
tarayıcı ──▶ NGINX (statik frontend, /api proxy, CSP) ──▶ Go API ──▶ PostgreSQL
                                                              └──────────▶ Redis (cache, rate limit)
```

## Hızlı başlangıç

Gerekenler: Docker Desktop, Go 1.27+, Node 26+ (yalnız frontend geliştirmek için), `make`.

```bash
cp .env.example .env            # dev değerleri; JWT_SECRET'ı prod'da mutlaka değiştir
make app-up                     # her şey konteynerde → http://localhost:3000
make demo-seed                  # örnek katalog (klasikler, puanlar, yorumlar)
make admin EMAIL=sen@ornek.com  # ilk admin (parola gizli sorulur)
make smoke                      # MVP tanımını uçtan uca doğrula
```

Geliştirme döngüsü (API host'ta, hızlı):

```bash
make up          # yalnız Postgres + Redis
make run         # API → http://localhost:8080
make web         # frontend → http://localhost:5173 (/api → 8080)
make test-db     # Go testleri (Postgres + Redis entegrasyonu dahil)
make web-test    # frontend tip kontrolü + testler
make e2e         # uçtan uca: gerçek tarayıcı (Playwright) + gerçek yığın
make scan        # yayınlanan imajları bilinen açıklara karşı tara (Trivy)
make help        # tüm hedefler
```

`make e2e` yığını kendisi kaldırır, demo veriyi basar ve bu koşuya özel bir admin açar.
Tarayıcıyı bir kereliğine indir: `cd frontend && npm run e2e:browsers`.

Git kancaları (commit ve push öncesi repo kuralları, bir kez):
`git config core.hooksPath .githooks`, sonra araçlar: macOS'ta
`brew install gitleaks shellcheck actionlint sqlc golangci-lint`; Windows'ta winget (Go, gitleaks,
golangci-lint) ve Git Bash. gitleaks zorunlu; diğerleri yoksa o kontrol yerelde atlanır, CI'daki
**Kurallar** işi yine denetler ([PROCESS](docs/PROCESS.md)).

Gözlemlenebilirlik (yerel): `make obs-up` → Grafana http://localhost:3002, Prometheus http://localhost:9090.

Kubernetes (yerel kind kümesi): `make k8s-up` → `make k8s-port` → http://localhost:3001.

## API özeti

| Uç | Kim |
|---|---|
| `GET /api/books` · `/api/books/{id}` (baskıları ve yazarlarıyla) · `/api/books/top-rated` · `/api/genres` | herkes |
| `GET /api/authors/{slug}` · `/api/authors/{slug}/books` | herkes |
| `GET /api/literatures` · `/api/literatures/{slug}` · `…/authors` · `…/books` | herkes |
| `GET\|POST /api/admin/authors` · `PATCH /api/admin/authors/{id}` · `PUT /api/admin/books/{id}/authors` | admin |
| `GET\|POST /api/admin/literatures` · `PATCH /api/admin/literatures/{id}` | admin |
| `GET /api/books/{id}/comments` · `/reviews` · `/ratings/summary` | herkes |
| `POST /api/auth/register\|login\|refresh\|logout` · `GET /api/auth/me` | — / giriş |
| `POST /api/auth/password` (parola değiştir; diğer tüm oturumları kapatır) | giriş |
| `POST /api/books/suggestions` (kapak adresi kabul edilmez) · `POST /api/books/{id}/comments` · `GET/PUT/DELETE /api/books/{id}/rating` · `GET/PUT/DELETE /api/books/{id}/review` | giriş |
| `GET /api/me/library` (süzgeçli) · `GET /api/me/library/statuses` (toplu) · `PUT/DELETE /api/me/library/{id}` · `GET /api/me/reading-stats?year=` (yıllık okuma özeti) | giriş |
| `GET /api/me/books/{id}/shelf` · `POST …/shelf/want\|start\|finish\|abandon\|postpone\|mark-read\|remove` · `PATCH …/shelf/reading` (sürümlü) · `PATCH/DELETE /api/me/reading-log/{id}` | giriş |
| `/api/admin/books…` (kuyruk, approve/reject/restore, PATCH, DELETE=arşiv, audit) · `POST /api/admin/books/{id}/editions` · `PATCH/DELETE /api/admin/editions/{id}` · `POST …/editions/{id}/primary` · `/api/admin/genres…` · `DELETE /api/admin/comments/{id}` · `POST /api/admin/reviews/{id}/hide\|unhide` | admin |

Hata zarfı her yerde aynı: `{"error":{"code":"…","message":"…"}}`; her cevapta `X-Request-Id`.

## Dokümanlar

- [docs/STATUS.md](docs/STATUS.md) — neredeyiz (oturum devri)
- [docs/ROADMAP.md](docs/ROADMAP.md) — hangi sırayla ve neden
- [docs/PROJECT_MAP.md](docs/PROJECT_MAP.md) — neyin ne olduğu (dosya haritası, istek yolculuğu)
- [docs/phases/](docs/phases/) — faz rehberleri ve spec'ler · [docs/learning-notes/](docs/learning-notes/) — kavram notları
- [docs/REVIEW_FEEDBACK.md](docs/REVIEW_FEEDBACK.md) — inceleme bulguları ve çözüm kayıtları (canlı backlog)
- [docs/WHY_GO_VS_TS.md](docs/WHY_GO_VS_TS.md) — Go vs TS: ölçülmüş, dürüst karşılaştırma
- [docs/DEPLOYMENT.md](docs/DEPLOYMENT.md) — canlı kurulum (Northflank + Supabase + Upstash) ve yayın akışı
- [docs/PROCESS.md](docs/PROCESS.md) — geliştirme süreci: issue → PR → testlere bağlı yayın → doğrulama
- [CLAUDE.md](CLAUDE.md) — proje kuralları (AI oturumları ve review kapısı için)
- [docs/PROJECT_BRIEF.md](docs/PROJECT_BRIEF.md) — ürün tanımı ve yol haritası

## Lisans

[MIT](LICENSE)
