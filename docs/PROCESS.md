# BookHub — Geliştirme süreci

> **Amaç:** bir işin fikirden canlıya **kanıtlı** geçmesi. Profesyonel bir ürün ekibinin akışından
> tek kişilik bir projeye uyarlandı: her aşamanın girişi ve çıkışı yazılı, her aşama geride bir
> kanıt bırakıyor (kabul kriteri, test, PR tablosu, yayın kaydı, doğrulama notu).
>
> Kurallar kısa hâliyle [CLAUDE.md](../CLAUDE.md)'de; bu doküman "neden" ve "nasıl" kısmı.

## 1. Bir işin yolculuğu

```
Backlog → Ready → In Progress → In Review → Testing → Released → Done
```

| Statü | Ne demek | Bir sonrakine geçmek için |
|---|---|---|
| **Backlog** | Issue açıldı; yalnız problem yazılı olabilir. Panoya kendiliğinden düşer (§9). | Hazır tanımı (§2) karşılanır, "Hazır mı?" kutuları işaretlenir. |
| **Ready** | Problem, kapsam ve kabul kriterleri net; öncelik etiketi var. | İşe başlanır, dal açılır. |
| **In Progress** | `feat/<issue>-kisa-ad` ya da `fix/<issue>-kisa-ad` dalında kod ve testler yazılıyor. Push'ta kapılar çalışır (aşağıdaki not). | PR açılır (şablon dolu, issue'ya `Refs #…`). |
| **In Review** | CI çalışıyor; AI review bulguları ya çözülüyor ya gerekçesiyle kabul ediliyor. Kullanıcı kodu okuyor ve "neden böyle"yi cevaplayabiliyor. | CI yeşil, bulgular kapandı. |
| **Testing** | Kabul kriterleri doğrulanıyor: otomatik testler, gerekiyorsa lokal tam yığında (`make app-up`) manuel adımlar. Sonuçlar PR'daki tabloya. | Her kriter doğrulandı ya da "doğrulanamadı" diye gerekçesiyle yazıldı → merge. Issue açık kalır. |
| **Released** | main'de CI ve Deploy yeşil bitti; `release` bu commit'te, Northflank yayınladı. | Yayından sonra doğrulama (§6). |
| **Done** | Doğrulandı; sonuç issue'ya yazıldı ve issue elle kapatıldı. | — |

**Push kapıları nerede çalışır:** Repo kancaları `.githooks/` altında (`git config core.hooksPath
.githooks` gerekir; sır taraması için `gitleaks` zorunlu):
- **pre-commit:** `scripts/checks.sh staged` (sır, `.env`/`supabase/`, canlıya çıkmış migration,
  Go sürüm kayması, sqlc ve `go mod tidy`, actionlint ve shellcheck, frontend tipleri) + gofmt/vet.
- **commit-msg:** mesajda `[skip …]` türü atlama bayrağı yok.
- **pre-push:** golangci-lint + `go test -race` + (frontend değiştiyse) vitest.

Kuralların tek kaynağı `scripts/checks.sh`, testleri `scripts/checks_test.sh`. Aynı betiği CI'da
**Kurallar** iş akışı (`rules.yml`) her push ve PR'da, yol filtresi olmadan çalıştırır: kancayı
atlayan bir commit de orada yakalanır. Yeni bir kural eklenirken testi de eklenir. Repo public
olduğundan (2026-11-09) `main` dal korumasıyla korunuyor: değişiklik yalnız PR'la girer. **Zorunlu
kontroller (2026-11-19):** Kurallar, Backend (Go), Frontend (React), E2E, Yükseltme, İmaj taraması
(Trivy), Bağımlılık incelemesi ve SonarCloud; biri yeşil değilse PR birleştirilemez (head commit'inde
atlama bayrağı olan PR'da GitHub iş akışlarını hiç başlatmaz, kontroller bekler kalır). CI PR'da yol
süzgeci olmadan koşar: hiç koşmayan bir zorunlu kontrol PR'ı sonsuza kadar bekletirdi. Bir kontrolün
adı değişirse dal korumasındaki ad da değişmeli. Birleşen dal kendiliğinden silinir.
Koruma yöneticiye uygulanmıyor (`enforce_admins` kapalı): repo sahibi isterse atlayabilir, kural
olarak atlamaz. Güvenlik incelemesi, AI review paneli ve test coverage Claude Code eklenti
kancalarıydı (Mac kurulumu); bu Windows makinesinde kurulu değil (2026-11-19'da bakıldı).
GitHub'daki asıl güvenlik ağı CI'dır.

İş bir yerde takılırsa issue'ya nedenini yaz ve bulunduğu sütunda bırak; sessizce bekleyen
iş, kaybolmuş iştir.

## 2. Hazır tanımı (Definition of Ready)

Bir iş ancak şunlar yazılıysa **Ready** olur. Özellik şablonunun en altındaki "Hazır mı?"
kutuları bunların listesidir; Ready'ye alırken issue düzenlenip işaretlenir.

- Problem, çözümden bağımsız: kim etkileniyor, bugün ne oluyor, neden önemli.
- **Kapsam içi** ve **kapsam dışı**. Kapsamın kaymasını en iyi "kapsam dışı" önler.
- **Numaralı, test edilebilir kabul kriterleri** ("X yapılınca Y olur"). Belirsiz bir kriter
  ("hızlı olsun") kriter değildir; ölçüsüyle yazılır.
- Bağımlılıklar; açık sorular ya cevaplandı ya kapsam dışına alındı (`[?]` ile işaretli kalmaz).
- Öncelik etiketi: `P0` / `P1` / `P2`.
- Migration gerekiyorsa geriye uyumluluk planı (§5).

## 3. Bitti tanımı (Definition of Done)

- Her kabul kriteri bir teste ya da yazılı bir manuel adıma eşlendi (PR'daki tablo).
- CI ve Kurallar yeşil (backend, frontend, imaj taraması, E2E, Kurallar). Push kapıları koştu ya da koşmadıkları PR'da
  yazılı (§1'deki not).
- Doğrulanamayan her şey PR'da yazılı: neden, ne zaman, nasıl doğrulanacak.
- Yayınlandı ve yayından sonra doğrulandı (§6).
- Gerekirse DEPLOYMENT, STATUS ve öğrenme notları güncel.

### Titizlik riske göre

Her iş aynı ağırlıkta doğrulanmaz (kullanıcı kararı, 2026-12-02). Neden: 53 kitaplık bir katalogda bir
arayüz değişikliğini şema değişikliğiyle aynı turlardan geçirmek, emeği riskin olmadığı yere harcıyordu.

| İş | Örnek | Doğrulama |
|---|---|---|
| **Şema ya da veri taşıyan** | migration, veri taşıması, daraltma | Tam yol: canlıdaki kodun sorguları yeni şemada sınanır, yeni sorgu biçimi büyük veride ölçülür, test bilerek bozulup hatayı yakaladığı görülür; adım adım onay. |
| **Yalnız arayüz ya da yalnız belge** | sayfa, bileşen, stil, doküman | Testler ve CI. Ölçüm ve bozma turu yapılmaz; iş bütün olarak yazılır, tek onayla commit edilir. |
| **Arada kalan** | şemaya dokunmayan API davranışı | Bugünkü yol: testler, CI, adım adım onay; ölçüm yalnız yeni bir sorgu biçimi varsa. |

Bu kural neyi gevşetmez:

- CI'ın zorunlu kontrolleri, `scripts/checks.sh` kuralları ve [CLAUDE.md](../CLAUDE.md)'deki güvenlik
  engelleyicileri her işte geçerlidir.
- Oturuma, yetkiye ya da yayın yoluna (`deploy.yml`, Dockerfile, NGINX) dokunan iş, dosyası ne olursa
  olsun tam yoldan geçer.
- Commit, push ve merge onayları değişmez.

## 4. Bug triage

Bug şablonuyla açılan her kayıt `needs-triage` etiketiyle gelir. Triage'da kayda **tek bir
karar** yorumu yazılır ve etiket kaldırılır:

| Karar | Yorumda ne olmalı |
|---|---|
| **Doğrulandı** | Öncelik (değişmese bile) ve hangi eksene dayandığı: kullanıcıya etkisi, sıklığı, ciddiyeti. |
| **Tekrar üretilemedi** | Kaç deneme, hangi koşullar değiştirildi, bildirenden ne gerekiyor. Kayıt açık kalır. |
| **Tasarım gereği** | Dayandığı spesifikasyon. Spesifikasyon şüpheliyse ayrı bir özellik isteği açılır. |
| **Yapılandırma** | Hangi ayar, doğru değeri ne. |
| **Aslında özellik isteği** | Özellik şablonuyla yeniden açılır, bu kayıt kapanır. |
| **Tekrar / zaten düzeltildi** | Kapsayan kayıt ya da düzelten commit ve yayın. |

Her kararda ortam ve commit, atılan adımlar, gözlenen ile beklenen ve **en az bir kanıt**
bulunur: ekran görüntüsü, log satırı ya da `X-Request-Id`. Kanıtsız "bug değil" deyip kapatılmaz.

Bir düzeltme PR'ı şu sırayla anlatılır: **kök neden** (mekanizma + kanıt) → **düzeltme** →
**doğrulandı** → **doğrulanamadı** → **yayından sonra takip** (ör. geçici çözümün kaldırılması).

## 5. Yayın akışı

```
dal → PR → CI (PR) → merge → main → CI (main) ──yeşil──▶ Deploy iş akışı
                                                         ├─ plan: yeni migration varsa
                                                         │    manage migrate (canlı veritabanı)
                                                         └─ release: release dalını bu commit'e ilerlet
                                                                    │
                                                                    ▼
                                                   Northflank: release'i derle ve yayınla
```

**Neden böyle:** "main'e push = canlı" olsaydı testleri kırmızı bir commit de canlıya çıkardı.
Northflank artık yalnız `release` dalını izliyor; o dalı da yalnız Deploy iş akışı
([.github/workflows/deploy.yml](../.github/workflows/deploy.yml)) ve yalnız CI'ın test ettiği
commit'e ilerletiyor. Sırla çalışan migration işi salt-okunur, dalı ilerleten iş ise repo kodu
çalıştırmıyor.

- **Migration önce gelir.** Yeni şema, eski kod hâlâ canlıdayken uygulanır. Bu yüzden her
  migration o an canlıda çalışan kodla **geriye uyumlu** olmalı: önce genişlet (yeni kolon,
  varsayılanıyla) → yayınla (kod yeni kolonu kullanır) → sonra daralt (eski kolon ayrı bir PR'da,
  genişletme yayını canlıda doğrulandıktan sonra silinir). Migration başarısız olursa `release`
  ilerlemez.
- **Canlıya çıkmış migration dosyası değişmez.** goose sürümü numarasıyla takip eder; uygulanmış
  bir dosyanın yeni hâli canlıya hiç gitmez. Deploy, değişen, silinen ya da yeniden adlandırılan
  bir migration dosyası görürse durur. Düzeltme her zaman yeni bir migration'dır.
  Bir migration, canlıdaki `goose_db_version` tablosuna yazıldığı anda canlıya çıkmış sayılır;
  release adımı düşmüş olsa bile. `release` ilerlemediği için Deploy'un koruması o dosyayı hâlâ
  "yeni" görür ve değiştirilmiş hâlini durdurmaz, ama goose onu bir daha uygulamaz.
  Migrate adımı hata verirse log durduğu sürümü yazar (`partial migration error (…,version:N)`);
  o koşuda N'den önceki yeni dosyalar tabloya yazılmıştır. N yazılmamıştır ve bir sonraki Deploy
  onu **ilk iş yeniden çalıştırır**. Yanına eklenen bir onarım migration'ının sırası hiç gelmez;
  N'yi geçmenin tek yolu N'yi düzeltmektir (hiç yazılmadığı için değiştirilebilir):
  - Normal bir migration kendi transaction'ıyla birlikte geri alınmıştır. Dosyayı düzelt, yeniden
    gönder.
  - `-- +goose NO TRANSACTION` işaretli bir migration yarıda kalmış olabilir; ilk adımları canlıda
    duruyor olabilir. N'yi bu yarım hâlin üstünde yeniden çalışabilecek şekilde düzelt ya da yarım
    kalanı bir sonraki Deploy'dan önce elle temizle; elle temizlik canlı veritabanına doğrudan
    dokunmaktır, yalnız acil durumda ve yapılan issue'ya yazılarak. Dikkat: yarıda kalan
    `CREATE INDEX CONCURRENTLY` geçersiz (INVALID) bir index bırakır; `IF NOT EXISTS` onu var
    sayıp atlar ve index geçersiz kalır. Doğrusu önce `DROP INDEX CONCURRENTLY IF EXISTS`, sonra
    yeniden oluşturmak. Böyle bir migration yalnız gerçekten gereken ifadeleri içerir.
- **`release`'e elle push edilmez.** `release` force push ve silmeye karşı korumalı (2026-11-09).
  Normal push açık kalmak zorunda, çünkü Deploy iş akışı dalı ileri sarıyor; kişisel repoda
  "yalnız şu push edebilir" kısıtı yok. Elle push'u engelleyen şey bu kural.
- Bekleyen yayınlar iptal edilmez, sırayla koşar. Release'in zaten kapsadığı bir commit'in
  koşusu "zaten yayında" diye atlanır.
- Yalnız doküman değişen commit'ler CI'ı tetiklemez; bir sonraki yeşil CI'ın commit'iyle
  birlikte `release`'e girerler.
- Dependabot PR'ı merge edilince de aynı yol işler: CI → Deploy → canlı.
- **Bir koşu başarısız olursa:** sebep CI'daysa (flaky test) Deploy'u değil **CI'ı** yeniden
  koştur; CI yeşil bitince Deploy kendiliğinden tetiklenir. Deploy'un kendisi düştüyse
  Actions → Deploy → **Re-run jobs**.
- **"main'de daha yeni bir iş akışı değişikliği var" notu:** GitHub, iş akışı dosyası değiştiren
  bir commit'i Actions token'ıyla `release`'e taşımayı main'in ucu farklıysa reddediyor. Deploy
  bu durumu Plan'da (main o arada ilerlediyse Release adımında) yakalar ve o commit'i atlar;
  main'in ucundaki commit'in kendi Deploy'u onu da kapsayarak yayına çıkarır. Yeniden denemek
  işe yaramaz, gerek de yoktur. Ucun CI'ı kırmızıysa yayın, main'deki bir sonraki yeşil CI'a
  kadar bekler.
- **CI, değişiklikle ilgisiz bir güvenlik açığı yüzünden kırmızıysa** (ör. temel imajda yeni bir
  CVE): yayın kapısı bunun için var, `release`'e elle push edilmez. Temel imaj digest'ini
  güncelleyen bir PR aç (`make scan` ile doğrula). Upstream'de düzeltilmiş imaj yoksa CVE
  kimliği, issue bağlantısı ve bitiş tarihi yazılı, süreli bir `.trivyignore` girdisi PR'la
  eklenir (ci.yml'deki Trivy adımlarının bu dosyayı okuduğunu da doğrula).
- **Geri dönüş:** bozuk commit `git revert` ile geri alınır; revert de aynı yoldan geçer.
  Commit bir migration içeriyorsa migration dosyası **korunur**, şema gerekiyorsa yeni bir ileri
  migration'la düzeltilir:
  ```bash
  git revert --no-commit <commit> && git checkout HEAD -- backend/migrations && git commit
  # PR bir merge commit'iyle girdiyse ana hattı seç (-m 1):
  git revert --no-commit -m 1 <merge-commit> && git checkout HEAD -- backend/migrations && git commit
  ```
  Acil durumda Northflank panelinde servisi önceki bir build'e döndürme seçeneklerine bak;
  kalıcı düzeltme yine revert'le yapılır.

  Adımlar ve süreler, 2026-12-06 provasından (PR #161 bilerek bozuk yayın, PR #162 revert'i;
  [#152](https://github.com/mtgezgin/BookHub/issues/152)):

  | Adım | Süre |
  |---|---|
  | Revert commit'i, push (kancalar dahil), PR, CI'ın yeşil bitmesi | 6 dk 39 sn |
  | Merge → `main` CI'ı → Deploy'un başlaması | 4 dk 52 sn |
  | Deploy'un başlaması → iki servis de revert commit'ini bildiriyor | 1 dk 18 sn |
  | → **Verify live** yeşil (üç ardışık eşleşme) | 43 sn |
  | → **Live check** yeşil (kendiliğinden) | 1 dk 22 sn |

  Karar anından canlının dönmesine yaklaşık 13 dakika, Live check'in yeşiline 15 dakika; merge
  onayını bekleme süresi buna dahil değil. Doğrulama §6'daki gibidir: `/health` ve `/version.txt`
  revert'in merge commit'ini bildirir.

  Provada görülenler: Northflank, derlemesi düşen servisin **eski sürümünü çalışır bırakır**
  (site açık kaldı); öteki servis yeni sürüme geçer, yani iki servis bir süre ayrı commit'te çalışır.
  Deploy'un Verify live işi 30 dakika sonra kırmızı biter ve Live check incelemeyi atlar. Revert
  Northflank'ta her iki servisi yeniden derletir; `git diff <önceki-yayın> HEAD` boşsa canlı
  önceki koda dönmüştür.

## 6. Yayından sonra doğrulama

Yalnız okuma yapan kontroller. `make smoke` ve `make e2e` canlıya karşı **çalıştırılmaz**,
çünkü veritabanına test verisi bırakırlar. Tek istisna aşağıdaki **Live check**.

- [ ] Deploy'un **Verify live** işi yeşil: iki servis de `release`'teki commit'i bildirdi
      (`/health` cevabındaki `commit` ve `/version.txt`). Kırmızıysa Northflank derlemesine bakılır;
      yeni migration uygulandıysa eski kod yeni şemayla çalışıyordur.
- [ ] Northflank'ta `api` ve `web` **Running**, yeniden başlatma yok.
- [ ] Ana sayfa açılıyor; katalog ve "En iyiler" geliyor.
- [ ] Değişen akış canlıda denendi: girişli akışın `frontend/e2e-live/`'da senaryosu var (okur ya da
      yönetici) ve Live check onu yeşil geçti. Elle bakmak yalnız senaryoya dökülemeyen işler için
      (ör. yöneticinin kataloğa yazan işlemleri; canlıda otomatik sınanmaz, [CLAUDE.md](../CLAUDE.md)).
- [ ] **Live check** yeşil (elle: `gh workflow run live-check.yml`, sonuç `gh run watch`).
      Kurulum gerektirmez: her koşu
      rastgele parolalı geçici bir okur ve yönetici açar, inceleme yazar, ziyaretçi olarak spoiler
      parçasına bakar, gizler, geri açar, siler ve iki hesabı da siler; geriye yalnız audit satırı
      kalır. Okur ayrıca ana sayfadaki şeritte klavyeyle ilerler, kitabı bitirir ve okuma özetinde
      sayının arttığını görür (satırlar hesapla birlikte silinir). Yönetici moderasyon kuyruğunun dört
      durumunu açar (hiçbir düğmeye basmaz); okurun `/admin`'e ve yönetici API'sine giremediği
      doğrulanır. Ziyaretçi senaryoları salt okunur
      (yazar, edebiyat, girişsiz okuma özeti). Her yayından
      sonra kendiliğinden koşar: Deploy'un Verify live işi başarıyla bittiyse başlar, yani eski sürümü
      sınamaz. Elle de başlatılabilir.
- [ ] `api` loglarında yayından sonra yeni `ERROR` satırı yok (Northflank → api → Logs).
- [ ] Sonuç issue'ya yazıldı (doğrulanamayan bir şey varsa nedeni ve takibiyle) ve issue elle
      kapatıldı → pano **Done**.

## 7. Olay (incident) döngüsü

1. **Etkiyi durdur:** revert ya da geçici çözüm. Sır sızıntısı ya da oturum çalınması
   şüphesinde: sırrı döndür ve oturumları iptal et ([DEPLOYMENT.md](DEPLOYMENT.md) §2,
   "Herkesi anında çıkarmak").
2. Olay şablonuyla bir issue: etki, zaman çizelgesi, nasıl fark edildiği, kök neden.
3. Her aksiyon ayrı bir issue.
4. **Önleme kuralı:** bu hata *sınıfını* bir daha ne yakalayacak? Yeni bir test, bir alarm ya da
   [CLAUDE.md](../CLAUDE.md)'ye eklenen bir review kuralı. Önleme kuralı yazılmadan olay
   kapanmaz.

Hedef, olayları kullanıcıdan önce kendi izlememizin bulması. Bugün canlıda iki izleme var; ikisi de
kırmızı koşuyu GitHub'ın iş akışı hata e-postasıyla bildirir:

- **Erişilebilirlik:** [uptime.yml](../.github/workflows/uptime.yml) her gün 06:17 UTC'de `/healthz`,
  `/health` ve `/api/books?limit=1`'i yoklar ([#63](https://github.com/mtgezgin/BookHub/issues/63)).
  Hangi ucun kırıldığı katmanı söyler: `/healthz` → web servisi; `/health` → API; yalnız
  `/api/books` → veritabanı (Supabase duraklamış olabilir: panelden *Restore*). Kırmızı bir
  koşu bir olaydır: yukarıdaki döngü işler. Bilinen sınır: GitHub zamanlanmış koşuyu saatlerce geç
  başlatabiliyor (ölçülen en uzun boşluk 31 saat), yani bir kesinti bir günden geç fark edilebilir.
  Sıklaştırmaktan vazgeçildi (kullanıcı kararı, 2026-12-06,
  [#152](https://github.com/mtgezgin/BookHub/issues/152)).
- **İmaj açıkları:** [scan.yml](../.github/workflows/scan.yml) her pazartesi 06:00 UTC'de
  `release`'i derleyip Trivy ile tarar ([#48](https://github.com/mtgezgin/BookHub/issues/48)).
  Elle koşu: Actions → "Haftalık imaj taraması" → Run workflow (`ref` boşsa `release`). Kırmızı
  koşu önce logla ayrılır: Trivy veritabanının indirilememesi bir açık değildir; düzeltmesi olan
  bir açık ise bug olarak ele alınır (taban imaj ya da bağımlılık güncellemesi).

- **Bağımlılık açıkları:** Dependabot güvenlik uyarıları açık (2026-11-19); her PR'da **Bağımlılık
  incelemesi** eklenen paketi HIGH/CRITICAL açığa karşı denetler. Trivy imajı tarar ama web imajında
  npm paketlerinin listesi yok: frontend bağımlılıklarının açığını bu ikisi yakalar.
- **Süreli istisnalar:** `.trivyignore`'daki her girdi bir issue'ya ve bitiş tarihine (`exp:`) bağlı.
  Bugün istisna yok. Bitiş tarihi geçince tarama yeniden kırmızı olur: istisna ya uzatılır
  (gerekçesiyle) ya da imaj güncellenir. Örnek: nginx 1.30.6'nın istisnası uzatılmadı, web imajı resmi
  `nginx` imajına taşındı (#106).

Northflank sağlık kontrolleri tanımlı (2026-12-09, [DEPLOYMENT §5](DEPLOYMENT.md)). Hata izleme (Sentry ya
da benzeri) henüz yok.

**Alarm (2026-12-09, Grafana Cloud).** Klasör `BookHub`, grup `bookhub-api` (1 dakikada bir), iki kural;
ikisi de `team=bookhub` etiketiyle `bookhub-email` bildirim noktasına (hesabın giriş adresi) gider:

- `BookHub API 5xx`: son 10 dakikada 3 ya da daha çok 5xx yanıt. Oran değil sayı, çünkü trafik çok az
  (oran kuralının en az istek koşulu 7 günde yalnız 8 kez sağlanıyordu). `increase()` yeni doğan serinin
  ilk örneğini saymaz; yeni başlamış pod'da kural bir hata geç ateşleyebilir.
- `BookHub API veri kesildi`: 10 dakikadır HTTP metriği yok ve bu 5 dakika sürdü (servis kapalı ya da
  telemetri kopuk). Uygulama trafik yokken de 60 saniyede bir metrik gönderir.

Varsayılan bildirim politikası boş alıcıda bırakıldı; Grafana'nın otomatik kuralları e-posta üretmez.
`asserts_up` uyarısı Grafana eklentisinin kendi sinyalidir, hep ateşlidir, sorun değildir. Kurallar
panelde durur, depoda tanımlı değildir. Deneme bildirimi gelen
kutusuna ulaştı (2026-12-09). Doğrulanmayan: gerçek bir uyarının ateşleyip e-posta ürettiği ve ücretsiz
plana düşünce (2026-12-17) kuralların çalışmayı sürdürdüğü.
Canlı telemetri (Grafana Cloud) açık (2026-12-07, [#96](https://github.com/mtgezgin/BookHub/issues/96)).

## 8. Etiketler

| Etiket | Ne zaman |
|---|---|
| `feature` | Yeni davranış ya da iyileştirme |
| `bug` + `needs-triage` | Beklenmeyen davranış; triage kararı bekliyor |
| `incident` | Canlıda olay |
| `security` | Güvenlik işi ya da bulgusu |
| `tech-debt` | Teknik borç |
| `research` | Araştırma; çıktısı bir karar |
| `P0` / `P1` / `P2` | Öncelik: olmazsa olmaz / önemli / iyi olur |

## 9. Bir kerelik kurulum

Sıra önemli: `release` dalı, Northflank ona çevrilmeden ve yeni bir şey push edilmeden önce
**şu an canlıda olan commit'te** oluşmalı. Northflank `release`'e çevrildikten sonraki ilk push,
artık doğrudan değil Deploy üzerinden yayına çıkar.

0. **Ön koşul — CI yeşil olmalı.** Push edilecek değişiklik CI'dan geçmezse Deploy hiç çalışmaz.
   (Kurulum sırasında temel NGINX imajındaki bir CVE Trivy işini kırmızıya çevirmişti; aynı
   değişiklik setindeki digest güncellemesi bunu kapatıyor, `make scan` ile doğrulandı.)
1. `scripts/setup-github.sh` — etiketleri ve `release` dalını oluşturur.
2. Northflank: `api` ve `web` servislerinin derlendiği dalı `main` → `release` yap (Build options).
   İstersen aynı yerde commit mesajı atlama bayraklarını kapat.
3. Migration'lar için GitHub secret'ı (komut değeri sorar, ekranda görünmez; değer Bitwarden'daki
   `BookHub canlı veritabanı adresi` notundan):
   ```bash
   gh secret set PROD_DATABASE_URL --repo mtgezgin/BookHub
   ```
4. (İsteğe bağlı, çift sigorta) GitHub → Settings → General → Issues: "Auto-close issues with
   merged linked pull requests" kapalı.
5. Değişiklikleri commit'le ve push et. CI yeşil → Deploy yeşil → Northflank yayınlar → §6.
6. Pano: GitHub → Projects → New project → **Board**. Status sütunlarını §1'deki statüler yap.
   Workflows: **Auto-add to project** (repo BookHub, filtre `is:issue is:open`) ve
   **Item added to project → Status: Backlog**. Mevcut açık issue'lar bir kez elle eklenir.
   (`gh` ile yapmak için önce `gh auth refresh -s project` gerekir.)
