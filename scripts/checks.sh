#!/usr/bin/env bash
# checks.sh — CLAUDE.md'deki kuralların makinenin denetlediği hâli. Git kancaları ve CI (Kurallar
# iş akışı) AYNI betiği çağırır: kural tek yerde yaşar, yerel ile CI ayrışmaz. Her kuralın testi
# scripts/checks_test.sh'ta.
#
# Kullanım (repo kökünden):
#   scripts/checks.sh staged              # pre-commit: commit'e hazırlanan dosyalar
#   scripts/checks.sh commit-msg <dosya>  # commit-msg kancası
#   scripts/checks.sh push                # pre-push: frontend değiştiyse vitest
#   scripts/checks.sh range <base> <head> # CI: bir aralıktaki commit'ler
#
# Araç yoksa: yerelde gitleaks ZORUNLU (sır kuralı), diğerleri uyarıp atlar; CI'da (range) hepsi
# zorunlu — orada kurulu olmaları iş akışının sorumluluğu.
#
# staged modunda yol, migration, Go sürümü ve sır kuralları index'e (commit'e girecek hâle) bakar;
# araç kontrolleri (sqlc, go mod tidy, lint, tsc) çalışma ağacında koşar. Kısmen stage'lenmiş bir
# değişiklikte kesin sonucu CI verir.
set -euo pipefail

MODE="${1:-}"
ROOT="$(git rev-parse --show-toplevel)"
cd "$ROOT"

ERRORS=0
fail() {
	ERRORS=$((ERRORS + 1))
	echo "✗ $1" >&2
}
warn() { echo "⚠ $1" >&2; }

# bad_mode: MODE'a göre dallanan yerlerin varsayılan dalı. Betiğin sonundaki case bu yerlere yalnız
# staged ve range'de gelir. Başka bir kipte gelinirse boş çıktı "kural uygulanmadı" demek olurdu
# (ör. file_at boş dönünce Go sürümü kuralı sessizce atlanır); sessiz kalmak yerine dur.
bad_mode() {
	echo "checks.sh: '$MODE' kipinde staged/range'e özgü bir denetim çağrıldı" >&2
	exit 2
}

# need <araç>: araç varsa 0. Yoksa CI'da hata, yerelde uyarı (1 döner, kontrol atlanır).
need() {
	local tool="$1"
	command -v "$tool" >/dev/null 2>&1 && return 0
	if [[ "$MODE" == range ]]; then
		fail "$tool kurulu değil (CI'da zorunlu)"
	else
		warn "$tool kurulu değil; bu kontrol atlandı (CI yine denetler). Kur: brew install $tool"
	fi
	return 1
}

# Değişen dosyalar "DURUM<TAB>yol[<TAB>yeni-yol]" biçiminde (yeniden adlandırmada iki yol). staged ve
# range modunda bir kez CHANGES'e alınır: git diff düşerse (ör. ortak ata yok) set -e betiği durdurur;
# süreç ikamesi (< <(…)) hatayı yutardı.
changes() {
	case "$MODE" in
	staged) git diff --cached --name-status -M ;;
	# Üç nokta: PR'da base, dal açıldıktan sonra ilerlemiş main olabilir; yalnız dalın KENDİ
	# değişiklikleri (ortak ata → head) denetlenir.
	range) git diff --name-status -M "$BASE...$HEAD" ;;
	*) bad_mode ;;
	esac
}

# blob_at <yol>: denetlenen hâlin blob kimliği (staged'de index, range'de HEAD).
blob_at() {
	local path="$1"
	case "$MODE" in
	staged) git rev-parse -q --verify ":$path" || true ;;
	range) git rev-parse -q --verify "$HEAD:$path" || true ;;
	*) bad_mode ;;
	esac
}

# tree_files <klasör/>: denetlenen ağaçtaki dosyalar (staged'de index, range'de HEAD).
tree_files() {
	local dir="$1"
	case "$MODE" in
	staged) git ls-files -- "$dir" ;;
	range) git ls-tree -r --name-only "$HEAD" -- "$dir" ;;
	*) bad_mode ;;
	esac
}

# file_at <yol>: denetlenen hâl — staged'de index, range'de HEAD, ikisi de yoksa boş.
file_at() {
	local path="$1"
	case "$MODE" in
	staged) git show ":$path" 2>/dev/null || true ;;
	range) git show "$HEAD:$path" 2>/dev/null || true ;;
	*) bad_mode ;;
	esac
}

# Kural: .env ve supabase/ repoya girmez (CLAUDE.md "Güvenlik" ve "Veritabanı").
check_forbidden_paths() {
	local status path new
	while IFS=$'\t' read -r status path new; do
		[[ "$status" == D* ]] && continue
		[[ -n "${new:-}" ]] && path="$new"
		if [[ "$path" == supabase/* || "$path" == */supabase/* ]]; then
			fail "yasak yol: $path — Supabase'in GitHub entegrasyonu supabase/ klasörünü canlı veritabanına uygulayabilir"
		fi
		local base="${path##*/}"
		if [[ "$base" == .env || ("$base" == .env.* && "$base" != .env.example) ]]; then
			fail "yasak yol: $path — sırlar repoya girmez; yalnız .env.example (herkese açık dev değerleri)"
		fi
	done <<<"$CHANGES"
}

# Kural: canlıya çıkmış (release'teki) migration değişmez, silinmez, yeniden adlandırılmaz ve
# numarası yeniden kullanılmaz (goose sürümü numarayla takip eder; 001 ile 0001 aynı sürümdür).
check_migrations() {
	if ! git rev-parse --verify -q origin/release >/dev/null; then
		if [[ "$MODE" == range ]]; then
			fail "origin/release yok: migration dokunulmazlığı denetlenemedi (CI release dalını çekmeli)"
		else
			warn "origin/release yok; migration dokunulmazlığı atlandı (git fetch origin release)"
		fi
		return
	fi
	# Kullanılmış numaralar ("numara yol"): canlıdakiler, main'e girmiş ama henüz yayınlanmamışlar ve
	# denetlenen ağacın kendisindekiler. Bu değişikliğin sildiği ya da taşıdığı yollar sayılmaz.
	local taken gone status path new
	gone="$(awk -F'\t' '$1 ~ /^[DR]/ {print $2}' <<<"$CHANGES")"
	taken="$({
		for ref in origin/release origin/main; do
			if git rev-parse --verify -q "$ref" >/dev/null; then git ls-tree --name-only "$ref" backend/migrations/; fi
		done
		tree_files backend/migrations/
	} | { grep -vxF -e "${gone:-/}" || true; } | sed -nE 's|^(backend/migrations/([0-9]+)_[^/]*\.sql)$|\2 \1|p' | sort -u)"
	while IFS=$'\t' read -r status path new; do
		case "$status" in
		R*)
			if [[ "$path" == backend/migrations/*.sql ]] && released "$path"; then
				fail "canlıya çıkmış migration değişmez: $path (R) — düzeltme yeni bir migration'dır"
			fi
			if [[ "$new" == backend/migrations/*.sql ]]; then check_added_migration "$new" "$taken"; fi
			;;
		D*)
			if [[ "$path" == backend/migrations/*.sql ]] && released "$path"; then
				fail "canlıya çıkmış migration değişmez: $path (D) — düzeltme yeni bir migration'dır"
			fi
			;;
		A*)
			if [[ "$path" == backend/migrations/*.sql ]]; then check_added_migration "$path" "$taken"; fi
			;;
		*)
			# Değişen dosya canlıdakiyle birebir aynıysa sorun yok: main'i birleştirirken çakışma canlıdaki
			# hâle çözülmüş olabilir.
			if [[ "$path" == backend/migrations/*.sql ]] && released "$path" && ! same_as_release "$path"; then
				fail "canlıya çıkmış migration değişmez: $path (${status:0:1}) — düzeltme yeni bir migration'dır"
			fi
			;;
		esac
	done <<<"$CHANGES"
}

# released <yol>: dosya canlıda (origin/release'te) var mı.
released() {
	local path="$1"
	git cat-file -e "origin/release:$path" 2>/dev/null
}

# same_as_release <yol>: denetlenen hâl canlıdakiyle birebir aynı mı.
same_as_release() {
	local path="$1"
	[[ "$(blob_at "$path")" == "$(git rev-parse "origin/release:$path")" ]]
}

# check_added_migration <yol> <kullanılmış numaralar>: dala yeni gelen (eklenen ya da taşınan) dosya.
check_added_migration() {
	local path="$1" taken="$2"
	if released "$path"; then
		# main'i dala birleştirirken canlıdaki dosya da "eklenmiş" görünür: numara zaten onun; yalnız
		# içerik canlıdakiyle aynı kalmalı.
		if ! same_as_release "$path"; then
			fail "canlıya çıkmış migration değişmez: $path — düzeltme yeni bir migration'dır"
		fi
	else
		check_migration_number "$path" "$taken"
		check_migration_order "$path"
	fi
}

# check_migration_order <yol>: yeni migration'ın numarası main'deki ve canlıdaki EN BÜYÜK numaradan
# büyük olmalı (REVIEW_FEEDBACK F38). goose sırasız migration'ı reddeder: 0015 yayınlandıktan sonra
# birleşen bir 0014 canlıya uygulanamaz ve yayın durur. Dosya zaten main'deyse (main'i dala
# birleştirirken "eklenmiş" görünür) numara onundur; denetlenmez.
check_migration_order() {
	local path="$1"
	local name="${path##*/}" num max=0 ref n gone
	num="${name%%_*}"
	[[ "$num" =~ ^[0-9]+$ ]] || return 0
	if git cat-file -e "origin/main:$path" 2>/dev/null; then return 0; fi
	# Bu değişikliğin sildiği ya da taşıdığı yollar sayılmaz: main'deki yayınlanmamış bir migration'ı
	# yeniden adlandırmak, kendi eski adıyla yarışmasın.
	gone="$(awk -F'	' '$1 ~ /^[DR]/ {print $2}' <<<"$CHANGES")"
	for ref in origin/release origin/main; do
		git rev-parse --verify -q "$ref" >/dev/null || continue
		while read -r n; do
			if [[ -n "$n" ]] && ((10#$n > max)); then max=$((10#$n)); fi
		done < <(git ls-tree --name-only "$ref" backend/migrations/ | { grep -vxF -e "${gone:-/}" || true; } | sed -nE 's|^backend/migrations/([0-9]+)_[^/]*\.sql$|\1|p')
	done
	if ((10#$num <= max)); then
		fail "migration numarası sıra dışı: $path ($num) — main ve canlıdaki en büyük numara $max; daha büyük bir numara al (goose sırasız migration'ı reddeder)"
	fi
}

# check_migration_number <yol> <"numara yol" satırları>: numara başka bir dosyada kullanılmış mı (aynı
# yoldaki dosya kendisidir; main'i birleştirirken gelir).
check_migration_number() {
	local path="$1" taken="$2"
	local name="${path##*/}" num n p
	num="${name%%_*}"
	[[ "$num" =~ ^[0-9]+$ ]] || return 0
	while read -r n p; do
		if [[ -n "$n" && "$p" != "$path" ]] && ((10#$n == 10#$num)); then
			fail "migration numarası kullanılmış: $path ($num, $p) — yeni bir numara al"
			return
		fi
	done <<<"$taken"
}

# Kural: commit mesajında atlama bayrağı olmaz; Northflank aynı push'taki tek bir bayrak yüzünden
# bütün yayını atlar. GitHub ayrıca "skip-checks: true" satırıyla kontrolleri atlar.
#
# check_commit_message <dosya> [raw]: '#' ile başlayan satırlar da taranır: editörde git onları atar
# ama `git commit -m`/`-F` atmaz. Yalnız `git commit -v`'nin makas çizgisinden sonrası (diff) mesaj
# değildir; git onu kancadan SONRA keser. raw (range modu): mesajlar commit'lenmiş hâliyle gelir.
SKIP_FLAGS='\[(skip ci|ci skip|no ci|skip actions|actions skip|skip nf|nf skip|northflank skip|skip northflank)\]|^skip-checks: ?true'
check_commit_message() {
	local hit
	# grep -q DEĞİL: ilk eşleşmede çıkınca öndeki komut SIGPIPE alır, pipefail eşleşmeyi yok sayar.
	if [[ "${2:-}" == raw ]]; then
		hit="$(grep -oiE "$SKIP_FLAGS" "$1" | sed -n 1p || true)"
	else
		hit="$(sed '/^# -\{24\} >8 -\{24\}$/,$d' "$1" | grep -oiE "$SKIP_FLAGS" | sed -n 1p || true)"
	fi
	if [[ -n "$hit" ]]; then
		fail "commit mesajında atlama bayrağı var ($hit) — Northflank yayını atlar"
	fi
}

# Kural: go.mod ile Dockerfile'daki Go sürümü aynı yamadadır (CI ve Deploy go.mod'dan, canlı binary
# imajdan derlenir; ayrışırlarsa test edilen ile çıkan farklı Go olur).
check_go_version() {
	local mod dockerfile docker
	mod="$(file_at backend/go.mod | sed -nE 's/^go ([0-9.]+)$/\1/p')"
	dockerfile="$(file_at backend/Dockerfile)"
	[[ -z "$mod" || -z "$dockerfile" ]] && return
	docker="$(sed -nE 's/^FROM (--[^ ]+ +)*golang:([0-9.]+)[-@ ].*/\2/p' <<<"$dockerfile" | sed -n 1p)"
	if [[ -z "$docker" ]]; then
		fail "backend/Dockerfile'da golang:<sürüm> satırı bulunamadı; Go sürüm kayması denetlenemedi (biçim değiştiyse scripts/checks.sh'ı güncelle)"
		return
	fi
	if [[ "$mod" != "$docker" ]]; then
		fail "Go sürümü ayrışmış: go.mod $mod, Dockerfile golang:$docker — ikisini birlikte güncelle"
	fi
}

# Kural: NGINX erişim logu sorgu dizesini ve referrer'ı yazmaz (CLAUDE.md "Güvenlik": arama terimleri
# kişisel veri olabilir; API'nin logu da yolu sorgusuz yazar). default.conf kendi biçimini
# (log_format bookhub) tanımlar ve yalnız onu kullanır; biçimde sorguyu taşıyan değişken bulunmaz.
# NGINX'in varsayılan biçimi (main) "$request" ve "$http_referer" yazar.
check_nginx_log() {
	local conf fmt other
	conf="$(file_at frontend/nginx/default.conf)"
	[[ -z "$conf" ]] && return
	# Biçim tanımı birkaç satıra yayılabilir: "log_format bookhub" satırından ';' ile biten satıra kadar.
	fmt="$(sed -n '/^[[:space:]]*log_format[[:space:]]\{1,\}bookhub[[:space:]]/,/;[[:space:]]*$/p' <<<"$conf")"
	if [[ -z "$fmt" ]]; then
		fail "frontend/nginx/default.conf: 'log_format bookhub' yok — NGINX'in varsayılan biçimi sorgu dizesini ve referrer'ı loglar"
		return
	fi
	# $request_method, $request_time gibi adlar serbest: eşleşme değişken adının TAMAMINA bakar.
	# shellcheck disable=SC2016 # desen NGINX değişken adlarını ($request …) düz metin olarak arar; açılmamalı
	if grep -Eq '\$(request|request_uri|args|query_string|http_referer|arg_[a-z0-9_]+)([^a-z0-9_]|$)' <<<"$fmt"; then
		fail "frontend/nginx/default.conf: 'log_format bookhub' sorgu dizesini ya da referrer'ı taşıyan bir değişken içeriyor"
	fi
	other="$(grep -E '^[[:space:]]*access_log[[:space:]]' <<<"$conf" | grep -vE 'access_log[[:space:]]+off;|[[:space:]]bookhub;' || true)"
	if [[ -n "$other" ]]; then
		fail "frontend/nginx/default.conf: 'bookhub' biçimini kullanmayan bir access_log satırı var"
	fi
	if ! grep -Eq '^[[:space:]]*access_log[[:space:]]+[^;]*[[:space:]]bookhub;' <<<"$conf"; then
		fail "frontend/nginx/default.conf: 'access_log … bookhub;' yok — sunucu varsayılan biçimle loglar"
	fi
}

# Kural: izler (OpenTelemetry) istek verisi taşımaz (CLAUDE.md "Loglar"; izler üçüncü bir tarafa gider).
# Yasaklı dört şey, veriyi span'e kendiliğinden yazan kütüphane seçenekleridir:
#   otelhttp                     isteğin yolunu ve SORGU DİZESİNİ yazar (yerine cmd/api/observe.go)
#   WithIncludeQueryParameters   SQL argümanlarını yazar (e-posta, arama terimi)
#   WithFullSQLInSpanName        SQL metnini span adına taşır
#   WithDBStatement(true)        Redis komutunu anahtarıyla yazar (rate limit anahtarı IP içerir)
check_telemetry_privacy() {
	local pattern hits
	pattern='otelhttp|WithIncludeQueryParameters|WithFullSQLInSpanName|WithDBStatement\(true\)'
	case "$MODE" in
	staged) hits="$(git grep --cached -nE "$pattern" -- 'backend/*.go' ':!backend/*_test.go' 2>/dev/null || true)" ;;
	range) hits="$(git grep -nE "$pattern" "$HEAD" -- 'backend/*.go' ':!backend/*_test.go' 2>/dev/null || true)" ;;
	*) bad_mode ;;
	esac
	if [[ -n "$hits" ]]; then
		fail "telemetri istek verisi taşıyabilir (izler sorgu dizesi, SQL argümanı, Redis anahtarı içermez): $(head -n 3 <<<"$hits" | tr '\n' ' ')"
	fi
}

# Kural: arayüz ham HTML basmaz (CLAUDE.md "Güvenlik"; #135). Kullanıcının yazdığı metin (inceleme, yorum,
# görünen ad) React öğesi olarak çizilir; React metni kendisi kaçışlar. Aşağıdaki üç yol kaçışlamayı
# atlar ve tek bir dikkatsiz kullanım kalıcı XSS'tir:
#   dangerouslySetInnerHTML=…    React'in ham HTML kapısı
#   x.innerHTML = … / outerHTML  DOM'a doğrudan HTML yazmak (okumak serbest: testler `innerHTML`'i okur)
#   insertAdjacentHTML(…)
# Yorumda adının geçmesi serbest (ReviewDoc.tsx neden kullanmadığını anlatıyor): desen KULLANIMI arar.
check_raw_html() {
	local pattern hits
	pattern='dangerouslySetInnerHTML[[:space:]]*[=:]|\.(inner|outer)HTML[[:space:]]*[-+*/]?=([^=]|$)|insertAdjacentHTML[[:space:]]*\('
	case "$MODE" in
	staged) hits="$(git grep --cached -nE "$pattern" -- 'frontend/src/*.ts' 'frontend/src/*.tsx' 2>/dev/null || true)" ;;
	range) hits="$(git grep -nE "$pattern" "$HEAD" -- 'frontend/src/*.ts' 'frontend/src/*.tsx' 2>/dev/null || true)" ;;
	*) bad_mode ;;
	esac
	if [[ -n "$hits" ]]; then
		fail "arayüz ham HTML basıyor (metin React öğesi olarak çizilir, HTML olarak değil): $(head -n 3 <<<"$hits" | tr '\n' ' ')"
	fi
}

# Kural: iş akışlarındaki action'lar commit SHA'sıyla sabitlenir (#108). Etiket (v7) taşınabilir: action'ın
# deposu ele geçirilirse etiket zararlı bir commit'e çevrilebilir ve CI'da sırlarla çalışır; SHA
# değiştirilemez. Dependabot (github-actions) SHA'ları ve yanlarındaki sürüm yorumunu günceller.
# Yerel action (./) ve docker:// kuralın dışında.
check_action_pinning() {
	local hits
	case "$MODE" in
	staged) hits="$(git grep --cached -nE '^[[:space:]-]*uses:' -- '.github/workflows/*.yml' '.github/workflows/*.yaml' 2>/dev/null || true)" ;;
	range) hits="$(git grep -nE '^[[:space:]-]*uses:' "$HEAD" -- '.github/workflows/*.yml' '.github/workflows/*.yaml' 2>/dev/null || true)" ;;
	*) bad_mode ;;
	esac
	hits="$(grep -vE "uses:[[:space:]]*[\"']?(\./|docker://)" <<<"$hits" | grep -vE "@[0-9a-f]{40}([[:space:]\"']|$)" || true)"
	if [[ -n "$hits" ]]; then
		fail "action commit SHA'sıyla sabitlenmeli (etiket taşınabilir): $(head -n 3 <<<"$hits" | tr '\n' ' ')"
	fi
}

# Kural: canlı veritabanının sırları yalnız kendi iş akışlarında kullanılır (CLAUDE.md "CI/CD").
#   PROD_DATABASE_URL    → yalnız deploy.yml (migration adımı; aynı adımda migration öncesi yedek)
#   BACKUP_DATABASE_URL  → yalnız backup.yml (backup ortamı, yalnız main)
# Başka bir iş akışı bu adları anarsa ya da sırları toptan devrederse (secrets: inherit) durur. Bir
# iş akışını değiştirebilen herkes onun sırlarını okuyabilir (GitHub belgesi); kapsamı dar tutmanın
# tek yolu adı başka dosyaya hiç yazmamak.
check_secret_scope() {
	local f content
	while read -r f; do
		[[ "$f" == .github/workflows/*.yml || "$f" == .github/workflows/*.yaml ]] || continue
		content="$(file_at "$f")"
		# live-check.yml: canlı kontrolün geçici hesaplarını açıp silmek için (kullanıcı kararı, 2026-11-28).
		if [[ "$f" != .github/workflows/deploy.yml && "$f" != .github/workflows/live-check.yml ]] &&
			grep -q 'secrets\.PROD_DATABASE_URL' <<<"$content"; then
			fail "$f: secrets.PROD_DATABASE_URL yalnız deploy.yml ve live-check.yml'de kullanılır"
		fi
		if [[ "$f" != .github/workflows/backup.yml ]] && grep -q 'secrets\.BACKUP_DATABASE_URL' <<<"$content"; then
			fail "$f: secrets.BACKUP_DATABASE_URL yalnız backup.yml'de kullanılır"
		fi
		if grep -Eq 'secrets:[[:space:]]*inherit' <<<"$content"; then
			fail "$f: 'secrets: inherit' bütün sırları başka bir iş akışına devreder"
		fi
	done < <(tree_files .github/workflows/)
}

# Kural: sır commit'lenmez.
check_secrets() {
	if ! command -v gitleaks >/dev/null 2>&1; then
		fail "gitleaks kurulu değil; sır taraması zorunlu. Kur: brew install gitleaks"
		return
	fi
	local out
	case "$MODE" in
	staged) out="$(gitleaks git --pre-commit --staged --redact --no-banner . 2>&1)" || fail "gitleaks sır buldu:"$'\n'"$out" ;;
	range) out="$(gitleaks git --log-opts="$BASE..$HEAD" --redact --no-banner . 2>&1)" || fail "gitleaks sır buldu:"$'\n'"$out" ;;
	*) bad_mode ;;
	esac
}

# changed_matching <desen>: değişen yollardan (yeniden adlandırmada iki yol da) desene uyanlar.
changed_matching() {
	local pattern="$1"
	printf '%s\n' "$CHANGES" | cut -f2- | tr '\t' '\n' | grep -E "$pattern" || true
}

# sqlc'nin ürettiği kod sorgularla, go.mod/go.sum bağımlılıklarla uyumlu mu. Araç ancak ilgili dosya
# değiştiyse aranır (need yalnız o zaman uyarır ya da hata verir).
check_generated() {
	if [[ -f backend/sqlc.yaml && -n "$(changed_matching '^backend/(sql/|migrations/|internal/db/|sqlc\.yaml)')" ]] && need sqlc; then
		(cd backend && sqlc diff) >/dev/null 2>&1 || fail "sqlc çıktısı güncel değil — backend'de 'sqlc generate' çalıştır"
	fi
	if [[ -f backend/go.sum && -n "$(changed_matching '^backend/go\.(mod|sum)$')" ]] && need go; then
		(cd backend && go mod tidy -diff) >/dev/null 2>&1 || fail "go.mod/go.sum düzenli değil — backend'de 'go mod tidy' çalıştır"
	fi
}

# İş akışı ve shell betiği lint'i.
check_lint() {
	if [[ -n "$(changed_matching '^\.github/(workflows/.*\.ya?ml|actionlint\.yaml)$')" ]] && need actionlint; then
		actionlint || fail "actionlint bulgu verdi"
	fi
	local scripts
	# Silinen ya da adı değişen betik diskte yok; döngü yine 0 dönmeli (set -e + pipefail).
	scripts="$(changed_matching '(\.sh$|^\.githooks/)' | while read -r f; do if [[ -f "$f" ]]; then echo "$f"; fi; done)"
	if [[ -n "$scripts" ]] && need shellcheck; then
		# shellcheck disable=SC2086 # dosya adları boşluksuz
		shellcheck $scripts || fail "shellcheck bulgu verdi"
	fi
}

# Frontend tip kontrolü (commit'te; testler pre-push'ta ve CI'da).
check_frontend_types() {
	[[ -f frontend/package.json && -n "$(changed_matching '^frontend/')" ]] || return 0
	if [[ ! -d frontend/node_modules ]]; then
		warn "frontend/node_modules yok; tip kontrolü atlandı (cd frontend && npm ci)"
		return
	fi
	npm --prefix frontend run -s typecheck || fail "frontend tip kontrolü (tsc) başarısız"
}

case "$MODE" in
staged)
	CHANGES="$(changes)"
	check_forbidden_paths
	check_migrations
	check_go_version
	check_nginx_log
	check_telemetry_privacy
	check_raw_html
	check_action_pinning
	check_secret_scope
	check_secrets
	check_generated
	check_lint
	check_frontend_types
	;;
commit-msg)
	check_commit_message "${2:?commit mesajı dosyası gerekli}"
	;;
push)
	base="$(git merge-base HEAD origin/main 2>/dev/null || true)"
	if [[ -n "$base" && -f frontend/package.json && -n "$(git diff --name-only "$base" HEAD -- frontend/)" ]]; then
		if [[ -d frontend/node_modules ]]; then
			npm --prefix frontend test --silent || fail "frontend testleri (vitest) başarısız"
		else
			warn "frontend/node_modules yok; vitest atlandı (cd frontend && npm ci)"
		fi
	fi
	;;
range)
	BASE="${2:?base gerekli}"
	HEAD="${3:?head gerekli}"
	msgs="$(mktemp)"
	git log --format=%B "$BASE..$HEAD" >"$msgs"
	check_commit_message "$msgs" raw
	rm -f "$msgs"
	CHANGES="$(changes)"
	check_forbidden_paths
	check_migrations
	check_go_version
	check_nginx_log
	check_telemetry_privacy
	check_raw_html
	check_action_pinning
	check_secret_scope
	check_secrets
	check_generated
	check_lint
	;;
*)
	echo "kullanım: scripts/checks.sh staged | commit-msg <dosya> | push | range <base> <head>" >&2
	exit 2
	;;
esac

if [[ "$ERRORS" -gt 0 ]]; then
	echo "$ERRORS kural ihlali. Ayrıntı: scripts/checks.sh ve CLAUDE.md" >&2
	exit 1
fi
