#!/usr/bin/env bash
# checks_test.sh — scripts/checks.sh'teki kuralların testleri. Her senaryo geçici bir git deposu
# kurar; her kural için "yakalamalı" ve "geçmeli" durumu denenir. CI (Kurallar işi) de koşar.
#
# Kullanım (repo kökünden):  scripts/checks_test.sh
set -euo pipefail

CHECKS="$(cd "$(dirname "$0")" && pwd)/checks.sh"
PASS=0
FAIL=0
WORK="$(mktemp -d)"
trap 'rm -rf "$WORK"' EXIT

ok() { PASS=$((PASS + 1)); echo "  ✓ $1"; }
bad() { FAIL=$((FAIL + 1)); echo "  ✗ $1"; }

# Birçok senaryonun beklediği kural mesajları (checks.sh'taki fail metinlerinin parçaları) ve örnek
# dosyalarda tekrar eden satırlar. Tek yerde durur: metin değişirse bütün senaryolar birlikte güncellenir.
readonly MSG_RELEASED="canlıya çıkmış migration"
readonly MSG_NUMBER_TAKEN="numarası kullanılmış"
readonly MSG_SKIP_FLAG="atlama bayrağı"
readonly MSG_RAW_HTML="arayüz ham HTML basıyor"
readonly NGINX_SERVER='server {'
readonly GO_PACKAGE='package telemetry'

# expect <pass | fail:<beklenen mesaj parçası>> <ad> <komut...>: komutu çalıştırır. "fail" yalnız sıfır
# olmayan çıkış değil, kuralın kendi mesajını da ister: çöken betik ya da başka bir kural geçmez.
expect() {
	local want="$1" name="$2"
	shift 2
	local out code=0
	out="$("$@" 2>&1)" || code=$?
	if [[ "$want" == pass && "$code" -eq 0 ]] ||
		[[ "$want" == fail:* && "$code" -ne 0 && "$out" == *"${want#fail:}"* ]]; then
		ok "$name"
	else
		bad "$name (beklenen $want, çıkış $code)"
		printf '%s\n' "$out" | sed 's/^/      /'
	fi
}

# Taze bir depo: release'te bir migration, go.mod ile Dockerfile aynı Go sürümünde.
new_repo() {
	local dir="$WORK/$1"
	mkdir -p "$dir"
	cd "$dir"
	git init -q -b main
	git config user.email test@example.com
	git config user.name test
	mkdir -p backend/migrations
	printf 'module x\n\ngo 1.27.2\n' >backend/go.mod
	printf 'FROM golang:1.27.2-alpine@sha256:abc AS build\n' >backend/Dockerfile
	printf -- '-- +goose Up\nCREATE TABLE a (id int);\n' >backend/migrations/0001_a.sql
	printf 'örnek\n' >README.md
	git add -A
	git commit -qm "ilk"
	git update-ref refs/remotes/origin/release HEAD
}

staged() { "$CHECKS" staged; }

echo "▶ yasak yollar"
new_repo forbidden
printf 'JWT_SECRET=x\n' >.env
git add -f .env
expect fail:"yasak yol" ".env commit'e giremez" staged
git rm -q --cached .env
printf 'A=1\n' >.env.local
git add -f .env.local
expect fail:"yasak yol" ".env.local da giremez" staged
git rm -q --cached .env.local
printf 'A=1\n' >.env.example
git add .env.example
expect pass ".env.example girebilir" staged
git reset -q
mkdir -p supabase
printf 'x\n' >supabase/config.toml
git add supabase/config.toml
expect fail:"yasak yol" "supabase/ klasörü giremez" staged

echo "▶ migration dokunulmazlığı"
new_repo migrations
printf 'ALTER TABLE a ADD b int;\n' >>backend/migrations/0001_a.sql
git add backend/migrations/0001_a.sql
expect fail:"$MSG_RELEASED" "release'teki migration değiştirilemez" staged
git checkout -q -- . && git reset -q --hard HEAD
git rm -q backend/migrations/0001_a.sql
expect fail:"$MSG_RELEASED" "release'teki migration silinemez" staged
git reset -q --hard HEAD
git mv backend/migrations/0001_a.sql backend/migrations/0001_b.sql
expect fail:"$MSG_RELEASED" "release'teki migration yeniden adlandırılamaz" staged
git reset -q --hard HEAD
printf -- '-- +goose Up\nCREATE TABLE c (id int);\n' >backend/migrations/0002_c.sql
git add backend/migrations/0002_c.sql
expect pass "yeni migration eklenebilir" staged
git commit -qm "0002"
printf 'CREATE INDEX i ON c (id);\n' >>backend/migrations/0002_c.sql
git add backend/migrations/0002_c.sql
expect pass "henüz release'te olmayan migration düzeltilebilir" staged
git reset -q --hard HEAD
printf -- '-- +goose Up\nCREATE TABLE e (id int);\n' >backend/migrations/0001_e.sql
git add backend/migrations/0001_e.sql
expect fail:"$MSG_NUMBER_TAKEN" "canlıdaki bir migration numarası yeniden kullanılamaz" staged
git rm -q --cached backend/migrations/0001_e.sql && rm backend/migrations/0001_e.sql
printf -- '-- +goose Up\nCREATE TABLE e (id int);\n' >backend/migrations/001_e.sql
git add backend/migrations/001_e.sql
expect fail:"$MSG_NUMBER_TAKEN" "baştaki sıfırlar numarayı değiştirmez (001 = 0001)" staged
git rm -q --cached backend/migrations/001_e.sql && rm backend/migrations/001_e.sql
mkdir -p backend/draft
printf -- '-- +goose Up\nCREATE TABLE g (id int);\n' >backend/draft/0001_g.sql
git add backend/draft/0001_g.sql && git commit -qm "taslak"
git mv backend/draft/0001_g.sql backend/migrations/0001_g.sql
expect fail:"$MSG_NUMBER_TAKEN" "migrations/ klasörüne taşınan dosyanın numarası da denetlenir" staged

new_repo unreleased
git checkout -q -b feature
git checkout -q main
printf -- '-- +goose Up\nCREATE TABLE x (id int);\n' >backend/migrations/0002_x.sql
git add backend/migrations/0002_x.sql && git commit -qm "0002 main'de, henüz yayında değil"
git update-ref refs/remotes/origin/main HEAD
git checkout -q feature
printf -- '-- +goose Up\nCREATE TABLE y (id int);\n' >backend/migrations/0002_y.sql
git add backend/migrations/0002_y.sql
expect fail:"$MSG_NUMBER_TAKEN" "main'de olup henüz yayınlanmamış numara da kullanılamaz" staged
git rm -q --cached backend/migrations/0002_y.sql && rm backend/migrations/0002_y.sql
printf -- '-- +goose Up\nCREATE TABLE p (id int);\n' >backend/migrations/0009_p.sql
printf -- '-- +goose Up\nCREATE TABLE q (id int);\n' >backend/migrations/0009_q.sql
git add backend/migrations/0009_p.sql backend/migrations/0009_q.sql
expect fail:"$MSG_NUMBER_TAKEN" "aynı dalda aynı numaralı iki yeni migration durur" staged
git rm -q --cached backend/migrations/0009_p.sql backend/migrations/0009_q.sql
rm backend/migrations/0009_p.sql backend/migrations/0009_q.sql
git checkout -q main
git mv backend/migrations/0002_x.sql backend/migrations/0002_x_yeni_ad.sql
expect pass "main'de olup yayınlanmamış migration yeniden adlandırılabilir" staged

echo "▶ main'den birleştirme"
new_repo mergemain
git checkout -q -b feature
printf 'özellik\n' >feature.txt && git add feature.txt && git commit -qm "özellik"
git checkout -q main
printf -- '-- +goose Up\nCREATE TABLE f (id int);\n' >backend/migrations/0002_f.sql
git add backend/migrations/0002_f.sql && git commit -qm "0002"
git update-ref refs/remotes/origin/release HEAD
git checkout -q feature
git merge -q --no-commit --no-ff main >/dev/null 2>&1
expect pass "main'den gelen, canlıdaki migration birleştirmeyi durdurmaz" staged
printf 'ALTER TABLE f ADD b int;\n' >>backend/migrations/0002_f.sql
git add backend/migrations/0002_f.sql
expect fail:"$MSG_RELEASED" "birleştirmede canlıdaki migration değiştirilemez" staged
git merge --abort

new_repo mergeconflict
git checkout -q -b feature
printf -- '-- +goose Up\nCREATE TABLE f (id int, v2 int);\n' >backend/migrations/0002_f.sql
git add backend/migrations/0002_f.sql && git commit -qm "0002 v2 (dalda kalan)"
git checkout -q main
printf -- '-- +goose Up\nCREATE TABLE f (id int);\n' >backend/migrations/0002_f.sql
git add backend/migrations/0002_f.sql && git commit -qm "0002 v1 (yayında)"
git update-ref refs/remotes/origin/release HEAD
git checkout -q feature
git merge -q --no-commit --no-ff main >/dev/null 2>&1 || true
git checkout -q --theirs backend/migrations/0002_f.sql && git add backend/migrations/0002_f.sql
expect pass "çakışma canlıdaki hâle çözülünce commit geçer" staged
git merge --abort

echo "▶ migration sırası"
new_repo order
printf -- '-- +goose Up\nCREATE TABLE c (id int);\n' >backend/migrations/0003_c.sql
git add backend/migrations/0003_c.sql && git commit -qm "0003 main'de"
git update-ref refs/remotes/origin/main HEAD
git checkout -q -b dal
printf -- '-- +goose Up\nCREATE TABLE z (id int);\n' >backend/migrations/0002_z.sql
git add backend/migrations/0002_z.sql
expect fail:"numarası sıra dışı" "main'deki en büyük numaradan küçük yeni migration durur" staged
git rm -q --cached backend/migrations/0002_z.sql && rm backend/migrations/0002_z.sql
printf -- '-- +goose Up\nCREATE TABLE z (id int);\n' >backend/migrations/0004_z.sql
printf -- '-- +goose Up\nCREATE TABLE w (id int);\n' >backend/migrations/0005_w.sql
git add backend/migrations
expect pass "en büyük numaradan büyük (ve art arda) yeni migration'lar geçer" staged

echo "▶ commit mesajı atlama bayrakları"
new_repo commitmsg
msg="$WORK/msg"
printf 'fix: bir şey [skip ci]\n' >"$msg"
expect fail:"$MSG_SKIP_FLAG" "[skip ci] reddedilir" "$CHECKS" commit-msg "$msg"
printf 'fix: bir şey\n\nAyrıntı [Skip NF]\n' >"$msg"
expect fail:"$MSG_SKIP_FLAG" "gövdedeki [Skip NF] büyük/küçük harf fark etmeden reddedilir" "$CHECKS" commit-msg "$msg"
printf 'docs: skip ci bayrağını anlat (köşeli parantezsiz)\n' >"$msg"
expect pass "köşeli parantezsiz söz geçer" "$CHECKS" commit-msg "$msg"
printf 'fix: bir şey\n#24 [skip ci]\n' >"$msg"
expect fail:"$MSG_SKIP_FLAG" "# ile başlayan satır da taranır (git commit -m onu silmez)" "$CHECKS" commit-msg "$msg"
printf 'docs: kural notu\n# ------------------------ >8 ------------------------\n+bir satır [skip ci]\n' >"$msg"
expect pass "git commit -v: makas çizgisinin altındaki diff sayılmaz" "$CHECKS" commit-msg "$msg"
printf 'fix: bir şey\n\n\nskip-checks: true\n' >"$msg"
expect fail:"$MSG_SKIP_FLAG" "GitHub'ın skip-checks satırı reddedilir" "$CHECKS" commit-msg "$msg"
{ printf 'fix: bir şey [skip ci]\n'; head -c 200000 /dev/zero | tr '\0' 'a' | fold -w 80; } >"$msg"
expect fail:"$MSG_SKIP_FLAG" "uzun mesajda da baştaki bayrak bulunur (SIGPIPE yok)" "$CHECKS" commit-msg "$msg"

echo "▶ Go sürüm kayması"
new_repo goversion
expect pass "go.mod ile Dockerfile aynı yama" staged
printf 'module x\n\ngo 1.27.3\n' >backend/go.mod
git add backend/go.mod
expect fail:"Go sürümü ayrışmış" "go.mod ile Dockerfile ayrışırsa durur" staged
printf 'FROM golang:1.27.3-alpine@sha256:def AS build\n' >backend/Dockerfile
git add backend/Dockerfile
expect pass "ikisi birlikte yükselince geçer" staged
printf 'FROM --platform=linux/amd64 golang:1.27.3-bookworm AS build\n' >backend/Dockerfile
git add backend/Dockerfile
expect pass "farklı imaj türü ve --platform da okunur" staged
printf 'FROM golang:latest AS build\n' >backend/Dockerfile
git add backend/Dockerfile
expect fail:"golang:<sürüm> satırı bulunamadı" "sürüm okunamazsa kontrol sessizce kapanmaz" staged

echo "▶ NGINX erişim logu"
new_repo nginxlog
expect pass "default.conf yoksa kural uygulanmaz" staged
mkdir -p frontend/nginx
nginx_conf() { printf '%s\n' "$@" >frontend/nginx/default.conf && git add frontend/nginx/default.conf; }
good_format="log_format bookhub '\$remote_addr [\$time_local] \"\$request_method \$request_path \$server_protocol\" '"
good_format2="                   '\$status \"\$http_user_agent\" rt=\$request_time';"
nginx_conf "$good_format" "$good_format2" "$NGINX_SERVER" '    access_log /var/log/nginx/access.log bookhub; # sorgusuz' '    location = /healthz { access_log off; }' '}'
expect pass "sorgusuz biçim ve onu kullanan access_log geçer (\$request_method, \$request_time serbest)" staged
nginx_conf "$NGINX_SERVER" '    listen 8080;' '}'
expect fail:"log_format bookhub" "özel biçim tanımlı değilse durur" staged
nginx_conf "log_format bookhub '\$remote_addr \"\$request\" \$status';" "$NGINX_SERVER" '    access_log /var/log/nginx/access.log bookhub;' '}'
expect fail:"sorgu dizesini ya da referrer" "biçimde \$request varsa durur" staged
nginx_conf "log_format bookhub '\$remote_addr \"\$request_method \$request_uri\" \$status';" "$NGINX_SERVER" '    access_log /var/log/nginx/access.log bookhub;' '}'
expect fail:"sorgu dizesini ya da referrer" "biçimde \$request_uri varsa durur" staged
nginx_conf "log_format bookhub '\$remote_addr \$status '" "                   '\"\$http_referer\"';" "$NGINX_SERVER" '    access_log /var/log/nginx/access.log bookhub;' '}'
expect fail:"sorgu dizesini ya da referrer" "ikinci satırdaki \$http_referer de yakalanır" staged
nginx_conf "$good_format" "$good_format2" "$NGINX_SERVER" '    access_log /var/log/nginx/access.log main;' '}'
expect fail:"biçimini kullanmayan" "varsayılan (main) biçimle loglayan access_log durur" staged
nginx_conf "$good_format" "$good_format2" "$NGINX_SERVER" '    listen 8080;' '}'
expect fail:"access_log … bookhub;" "biçim tanımlı ama kullanılmıyorsa durur" staged

echo "▶ telemetri gizliliği"
new_repo telemetry
mkdir -p backend/internal/telemetry backend/cmd/api
# go_file <yol> <satırlar…>: dosyayı yazar ve stage'ler.
go_file() {
	local path="$1"
	shift
	printf '%s\n' "$@" >"$path" && git add "$path"
}
go_file backend/internal/telemetry/telemetry.go "$GO_PACKAGE" 'var _ = redisotel.WithDBStatement(false)'
expect pass "istek verisi yazmayan kurulum geçer" staged
go_file backend/cmd/api/router.go 'package main' 'import "go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"'
expect fail:"telemetri istek verisi taşıyabilir" "otelhttp (yolu ve sorgu dizesini yazar) durur" staged
go_file backend/cmd/api/router.go 'package main'
go_file backend/internal/telemetry/telemetry.go "$GO_PACKAGE" 'var _ = otelpgx.WithIncludeQueryParameters()'
expect fail:"telemetri istek verisi taşıyabilir" "SQL argümanlarını yazan seçenek durur" staged
go_file backend/internal/telemetry/telemetry.go "$GO_PACKAGE" 'var _ = redisotel.WithDBStatement(true)'
expect fail:"telemetri istek verisi taşıyabilir" "Redis komutunu anahtarıyla yazan seçenek durur" staged
go_file backend/internal/telemetry/telemetry.go "$GO_PACKAGE"
go_file backend/internal/telemetry/telemetry_test.go "$GO_PACKAGE" '// otelhttp burada yalnız bir test açıklamasında geçiyor'
expect pass "test dosyaları kuralın dışındadır" staged

echo "▶ ham HTML"
new_repo rawhtml
mkdir -p frontend/src/components frontend/e2e
# ts_file <yol> <satırlar…>: dosyayı yazar ve stage'ler.
ts_file() {
	local path="$1"
	shift
	printf '%s\n' "$@" >"$path" && git add "$path"
}
ts_file frontend/src/components/ReviewDoc.tsx '// dangerouslySetInnerHTML yok: metin her zaman metin olarak basılır' 'export const A = () => <p>{"<b>metin</b>"}</p>;'
ts_file frontend/src/components/a.test.tsx 'expect(el.innerHTML).toBe("");' 'const same = el.innerHTML === other.innerHTML;'
expect pass "yorumda anmak ve innerHTML okumak serbest" staged
ts_file frontend/src/components/Bad.tsx 'export const B = ({ html }) => <div dangerouslySetInnerHTML={{ __html: html }} />;'
expect fail:"$MSG_RAW_HTML" "dangerouslySetInnerHTML durur" staged
ts_file frontend/src/components/Bad.tsx 'export const props = { dangerouslySetInnerHTML: { __html: "<i>x</i>" } };'
expect fail:"$MSG_RAW_HTML" "nesne özelliği olarak da durur" staged
ts_file frontend/src/components/Bad.tsx 'export const B = (el: HTMLElement, s: string) => { el.innerHTML = s; };'
expect fail:"$MSG_RAW_HTML" "innerHTML ataması durur" staged
ts_file frontend/src/components/Bad.tsx 'export const B = (el: HTMLElement, s: string) => { el.innerHTML += s; };'
expect fail:"$MSG_RAW_HTML" "innerHTML'e ekleme durur" staged
ts_file frontend/src/components/Bad.tsx 'export const B = (el: HTMLElement, s: string) => el.insertAdjacentHTML("beforeend", s);'
expect fail:"$MSG_RAW_HTML" "insertAdjacentHTML durur" staged
ts_file frontend/src/components/Bad.tsx 'export const B = 1;'
ts_file frontend/e2e/a.spec.ts 'await page.evaluate(() => { document.body.innerHTML = ""; });'
expect pass "kural yalnız frontend/src içindir" staged

echo "▶ action sabitleme"
new_repo pinning
mkdir -p .github/workflows .github/actions/yerel
# Örnekler GEÇERLİ iş akışı olmalı: CI'da actionlint kurulu ve değişen iş akışlarını da denetliyor.
printf 'name: yerel\ndescription: test\nruns:\n  using: composite\n  steps:\n    - run: "true"\n      shell: bash\n' >.github/actions/yerel/action.yml
git add .github/actions/yerel/action.yml
wf() { printf 'on: push\njobs:\n  a:\n    runs-on: ubuntu-latest\n    steps:\n      - run: "true"\n%s\n' "$1" >.github/workflows/a.yml && git add .github/workflows/a.yml; }
wf '      - uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1'
expect pass "SHA ile sabitlenmiş action geçer" staged
wf '      - uses: actions/checkout@v7'
expect fail:"action commit SHA'sıyla sabitlenmeli" "etiketle çağrılan action durur" staged
wf '        uses: "actions/setup-go@main"'
expect fail:"action commit SHA'sıyla sabitlenmeli" "dal adıyla (tırnaklı) çağrılan action durur" staged
wf '      - uses: ./.github/actions/yerel'
expect pass "yerel action kuralın dışındadır" staged
wf '      # uses: actions/checkout@v7 (yalnız yorum)'
expect pass "yorum satırı kuralın dışındadır" staged

echo "▶ sır kapsamı"
# shellcheck disable=SC2016 # bu bölümdeki ${{ }} iş akışı sözdizimi; kabukta açılmamalı
{
new_repo secretscope
mkdir -p .github/workflows
# Örnekler GEÇERLİ iş akışı (yukarıdaki not): sır bir adımın env'inde.
# wfs <iş akışı dosyası> <sır adı>: sırrı bir adımın env'inde kullanan iş akışını yazar ve stage'ler.
wfs() {
	local path=".github/workflows/$1" secret="$2"
	printf 'on: push\njobs:\n  a:\n    runs-on: ubuntu-latest\n    steps:\n      - run: "true"\n        env:\n          X: ${{ secrets.%s }}\n' "$secret" >"$path" && git add "$path"
}
wfs deploy.yml PROD_DATABASE_URL
wfs backup.yml BACKUP_DATABASE_URL
wfs live-check.yml PROD_DATABASE_URL
expect pass "sırlar kendi iş akışlarında kullanılabilir" staged
wfs ci.yml PROD_DATABASE_URL
expect fail:"yalnız deploy.yml ve live-check.yml" "canlı veritabanı sırrı başka iş akışında durur" staged
wfs ci.yml BACKUP_DATABASE_URL
expect fail:"yalnız backup.yml" "yedek sırrı başka iş akışında durur" staged
printf 'on: push\njobs:\n  a:\n    uses: ./.github/workflows/r.yml\n    secrets: inherit\n' >.github/workflows/ci.yml && git add .github/workflows/ci.yml
expect fail:"secrets: inherit" "sırları toptan devretmek durur" staged
wfs ci.yml GITHUB_TOKEN
expect pass "başka sırlar bu kuralın konusu değil" staged
}

echo "▶ sır taraması"
if command -v gitleaks >/dev/null 2>&1; then
	new_repo secrets
	# Gerçek görünümlü ama sahte bir GitHub token'ı (her koşuda rastgele).
	printf 'token = "ghp_%s"\n' "$(LC_ALL=C tr -dc 'A-Za-z0-9' </dev/urandom | head -c 36)" >config.txt
	git add config.txt
	expect fail:"gitleaks sır buldu" "sır içeren dosya commit'e giremez" staged
	git reset -q && rm config.txt
	printf 'merhaba\n' >notes.txt
	git add notes.txt
	expect pass "sırsız dosya geçer" staged
else
	bad "gitleaks kurulu değil: sır taraması test edilemedi (kur: brew install gitleaks)"
fi

echo "▶ silinen betik"
new_repo deleted
mkdir -p scripts
printf '#!/usr/bin/env bash\necho eski\n' >scripts/old.sh
git add scripts/old.sh && git commit -qm "betik"
git rm -q scripts/old.sh
expect pass "silinen .sh dosyası commit'i durdurmaz" staged
git reset -q --hard HEAD
git mv scripts/old.sh scripts/old.txt
expect pass "adı .sh olmaktan çıkan dosya commit'i durdurmaz" staged

echo "▶ aralık (CI) modu"
new_repo range
base="$(git rev-parse HEAD)"
printf 'a\n' >a.txt && git add a.txt && git commit -qm "feat: a [ci skip]"
expect fail:"$MSG_SKIP_FLAG" "aralıktaki bir commit mesajında bayrak varsa durur" "$CHECKS" range "$base" HEAD
new_repo range2
base="$(git rev-parse HEAD)"
printf 'ALTER TABLE a ADD b int;\n' >>backend/migrations/0001_a.sql
git add -A && git commit -qm "fix: migration'ı düzelt"
expect fail:"$MSG_RELEASED" "aralıkta release'teki migration değişmişse durur" "$CHECKS" range "$base" HEAD
new_repo range3
base="$(git rev-parse HEAD)"
printf -- '-- +goose Up\nCREATE TABLE d (id int);\n' >backend/migrations/0002_d.sql
git add -A && git commit -qm "feat: yeni tablo"
expect pass "temiz bir aralık geçer" "$CHECKS" range "$base" HEAD
new_repo range4
base="$(git rev-parse HEAD)"
git checkout -q -b feature
git checkout -q main
printf -- '-- +goose Up\nCREATE TABLE h (id int);\n' >backend/migrations/0002_h.sql
git add backend/migrations/0002_h.sql && git commit -qm "0002 yayında"
git update-ref refs/remotes/origin/release HEAD
git checkout -q feature
printf -- '-- +goose Up\nCREATE TABLE h (id int);\n' >backend/migrations/0002_h.sql
git add backend/migrations/0002_h.sql && git commit -qm "aynı dosya dalda da var"
expect pass "aralıkta canlıdakiyle aynı migration geçer" "$CHECKS" range main feature
printf 'ALTER TABLE h ADD b int;\n' >>backend/migrations/0002_h.sql
git add backend/migrations/0002_h.sql && git commit -qm "dalda değişti"
expect fail:"$MSG_RELEASED" "aralıkta canlıdakinden farklı migration durur" "$CHECKS" range main feature
git checkout -q --orphan yetim
git commit -q -m "ortak atası olmayan dal"
expect fail:"merge base" "aralığın ortak atası yoksa kontrol sessizce geçmez" "$CHECKS" range main yetim
new_repo range5
base="$(git rev-parse HEAD)"
printf 'b\n' >b.txt && git add b.txt && git commit -q --cleanup=verbatim -m "feat: b" -m "#24 [skip ci]"
expect fail:"$MSG_SKIP_FLAG" "aralıkta # ile başlayan commit satırı da taranır" "$CHECKS" range "$base" HEAD

echo
echo "$PASS geçti, $FAIL kaldı"
[[ "$FAIL" -eq 0 ]]
