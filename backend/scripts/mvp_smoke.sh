#!/usr/bin/env bash
# mvp_smoke.sh — PROJECT_BRIEF §15 "MVP Definition of Done"un çalıştırılabilir kanıtı.
#
# Çalışan bir API'ye karşı tüm MVP akışını uçtan uca dener ve her DoD maddesini ✓/✗ basar.
# Kendi admin'ini ve kullanıcısını açar (rastgele parola, hiçbir dosyaya yazılmaz) ve sonunda
# oluşturduğu kullanıcıları siler (kitap/tür kayıtları bilinçli kalır — gözle bakabilesin).
#
# Kullanım (repo kökünden, API çalışırken):
#   set -a; source .env; set +a
#   API=http://localhost:8080 backend/scripts/mvp_smoke.sh
#
# Gerekenler: curl, python3 (JSON için), go (create-admin komutu için), docker (temizlik için).
#
# Kubernetes'e karşı (Faz 12): admin'i küme İÇİNDEKİ binary ile oluştur, yerel temizliği atla:
#   MANAGE="kubectl --context kind-bookhub -n bookhub exec -i deploy/api -- /app/manage" \
#   CLEANUP=0 API=http://localhost:3001 backend/scripts/mvp_smoke.sh
set -euo pipefail

API="${API:-http://localhost:8080}"
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
MANAGE="${MANAGE:-}"
CLEANUP="${CLEANUP:-1}"
if [[ -z "$MANAGE" ]]; then
	: "${DATABASE_URL:?DATABASE_URL gerekli (set -a; source .env; set +a)}"
	MANAGE="go -C $ROOT run ./cmd/manage"
fi
TS="$(date +%s)"
ADMIN_EMAIL="smoke-admin-$TS@example.com"
USER_EMAIL="smoke-user-$TS@example.com"
ADMIN_PW="$(openssl rand -base64 24)"
USER_PW="$(openssl rand -base64 24)"
PASS=0
FAIL=0

ok()   { echo "  ✓ $1"; PASS=$((PASS + 1)); }
bad()  { echo "  ✗ $1"; FAIL=$((FAIL + 1)); }
# json <ifade>: stdin'deki JSON'u d'ye okur ve Python ifadesini basar (ör. 'd["id"]').
json() {
	local expr="$1"
	python3 -c "import json,sys; d=json.load(sys.stdin); print($expr)"
}
# check <ad> <gelen> <beklenen>
check() {
	local name="$1" got="$2" want="$3"
	if [[ "$got" == "$want" ]]; then ok "$name"; else bad "$name (beklenen $want, gelen $got)"; fi
}

# req METHOD PATH [TOKEN] [BODY] → cevap gövdesi $BODY'de, HTTP kodu $CODE'da.
# BİLEREK $(...) içinde çağrılmaz: komut ikamesi bir ALT KABUK açar ve orada atanan
# değişkenler (CODE) çağırana geri dönmez — betiğin ilk sürümündeki hata buydu.
req() {
	local method="$1" path="$2" token="${3:-}" body="${4:-}" out
	out="$(mktemp)"
	CODE="$(curl -s -o "$out" -w '%{http_code}' -X "$method" "$API$path" \
		${token:+-H "Authorization: Bearer $token"} ${body:+-d "$body"})"
	BODY="$(cat "$out")"
	rm -f "$out"
}
# field <ifade>: son cevaptan alan oku.
field() {
	local expr="$1"
	printf '%s' "$BODY" | json "$expr"
}
# last_id: son cevaptaki kaydın kimliği.
last_id() { field 'd["id"]'; }

cleanup() {
	[[ "$CLEANUP" == "1" ]] || return 0
	docker exec bookhub-postgres psql -U bookhub -d "$(basename "${DATABASE_URL%%\?*}")" -qtAc \
		"DELETE FROM users WHERE email IN ('$ADMIN_EMAIL', '$USER_EMAIL')" >/dev/null 2>&1 || true
}
trap cleanup EXIT

echo "BookHub MVP smoke testi → $API"

echo "1) Kullanıcılar kayıt olup giriş yapabilir"
req POST /api/auth/register "" "{\"email\":\"$USER_EMAIL\",\"display_name\":\"Smoke Okur\",\"password\":\"$USER_PW\"}"
check "register → 201" "$CODE" 201
req POST /api/auth/login "" "{\"email\":\"$USER_EMAIL\",\"password\":\"$USER_PW\"}"
USER_TOKEN="$(field 'd["access_token"]')"
check "login → 200" "$CODE" 200

echo "2) Admin var (cmd/manage create-admin)"
# $MANAGE bilerek tırnaksız: "kubectl ... exec -i deploy/api -- /app/manage" gibi çok kelimeli olabilir.
printf '%s\n' "$ADMIN_PW" | $MANAGE create-admin -email "$ADMIN_EMAIL" -name "Smoke Admin" >/dev/null
req POST /api/auth/login "" "{\"email\":\"$ADMIN_EMAIL\",\"password\":\"$ADMIN_PW\"}"
ADMIN_TOKEN="$(field 'd["access_token"]')"
check "admin login → 200" "$CODE" 200
req GET /api/auth/me "$ADMIN_TOKEN"
ROLE="$(field 'd["role"]')"
check "admin rolü" "$ROLE" ADMIN

echo "3) Admin tür oluşturabilir"
req POST /api/admin/genres "$ADMIN_TOKEN" "{\"name\":\"Smoke Türü $TS\"}"
GENRE_ID="$(last_id)"
check "tür → 201" "$CODE" 201
req POST /api/admin/genres "$USER_TOKEN" '{"name":"Yetkisiz"}'
check "USER tür açamaz → 403" "$CODE" 403

echo "4) Kullanıcılar kitap önerebilir"
req POST /api/books/suggestions "$USER_TOKEN" "{\"title\":\"Smoke Kitabı $TS\",\"author\":\"Smoke Yazar $TS\"}"
BOOK_ID="$(last_id)"
check "öneri → 201" "$CODE" 201
req GET "/api/books/$BOOK_ID"
check "onay öncesi public'te yok → 404" "$CODE" 404

echo "5-6) Admin onaylar/reddeder; onaylı kitap herkese açık"
# Faz 19A: okurun yazdığı addan yazar doğmaz. Yazarı kayıtlı olmayan öneri onaylanamaz; yönetici
# yazarı açar, sonra onaylar (ad koşuya özel: önceki koşunun yazarıyla eşleşmesin).
req POST "/api/admin/books/$BOOK_ID/approve" "$ADMIN_TOKEN"
check "yazarı kayıtlı olmayan öneri onaylanamaz → 409" "$CODE" 409
req POST /api/admin/authors "$ADMIN_TOKEN" "{\"name\":\"Smoke Yazar $TS\"}"
check "admin yazarı açar → 201" "$CODE" 201
AUTHOR_ID="$(field 'd["id"]')"
AUTHOR_SLUG="$(field 'd["slug"]')"
req POST "/api/admin/books/$BOOK_ID/approve" "$ADMIN_TOKEN"
check "onay → 200" "$CODE" 200
# Faz 19B: yönetici edebiyat açar ve yazarı ona bağlar; yazar sayfası edebiyatı taşır. Edebiyatın kendi
# sayfası burada sınanmaz: liste 60 sn süreç içinde tutulur, yeni edebiyat hemen görünmeyebilir.
req POST /api/admin/literatures "$ADMIN_TOKEN" "{\"name\":\"Smoke Edebiyatı $TS\"}"
check "admin edebiyatı açar → 201" "$CODE" 201
LIT_ID="$(field 'd["id"]')"
LIT_SLUG="$(field 'd["slug"]')"
req PATCH "/api/admin/authors/$AUTHOR_ID" "$ADMIN_TOKEN" "{\"literature_id\":$LIT_ID}"
check "yazar edebiyata bağlanır → 200" "$CODE" 200
req GET "/api/authors/$AUTHOR_SLUG"
check "yazar sayfası edebiyatı taşır" "$(field '(d["literature"] or {}).get("slug")')" "$LIT_SLUG"
req PUT "/api/admin/books/$BOOK_ID/genres" "$ADMIN_TOKEN" "{\"genre_ids\":[$GENRE_ID]}"
check "tür bağlama → 200" "$CODE" 200
req GET "/api/books/$BOOK_ID"
check "onay sonrası public → 200" "$CODE" 200
req POST /api/books/suggestions "$USER_TOKEN" "{\"title\":\"Reddedilecek $TS\",\"author\":\"X\"}"
REJ_ID="$(last_id)"
req POST "/api/admin/books/$REJ_ID/reject" "$ADMIN_TOKEN" '{"reason":"smoke testi"}'
REJ="$(field 'd["status"]')"
check "red → REJECTED" "$REJ" REJECTED

echo "7-8) Kullanıcılar yorum yapar; yorumu yalnız admin siler"
req POST "/api/books/$BOOK_ID/comments" "$USER_TOKEN" '{"content":"Smoke yorumu"}'
COMMENT_ID="$(last_id)"
check "yorum → 201" "$CODE" 201
req DELETE "/api/admin/comments/$COMMENT_ID" "$USER_TOKEN"
check "USER yorum silemez → 403" "$CODE" 403
req DELETE "/api/admin/comments/$COMMENT_ID" "$ADMIN_TOKEN"
check "admin siler → 204" "$CODE" 204
req GET "/api/books/$BOOK_ID/comments"
TOTAL="$(field 'd["total"]')"
check "silinen yorum görünmez" "$TOTAL" 0

echo "9-10) 1-10 puan; ortalama ve sayı hesaplanır"
req PUT "/api/books/$BOOK_ID/rating" "$USER_TOKEN" '{"score":11}'
check "puan 11 → 400" "$CODE" 400
req PUT "/api/books/$BOOK_ID/rating" "$USER_TOKEN" '{"score":9}'
check "ilk puan → 201" "$CODE" 201
req PUT "/api/books/$BOOK_ID/rating" "$ADMIN_TOKEN" '{"score":6}'
req GET "/api/books/$BOOK_ID/ratings/summary"
STATS="$(field 'str(d["average_rating"]) + "/" + str(d["rating_count"])')"
check "ortalama/sayı" "$STATS" "7.5/2"

echo "11-12) Ağırlıklı skor hesaplanır; top-rated onu kullanır"
# Farklı ortalamalı ikinci bir kitap: katalogda oylu TEK kitap varsa C = o kitabın
# ortalaması olur ve ağırlıklı skor basit ortalamaya eşit çıkar (Faz 6 dersi) — ayırt edilemez.
# Yönetici kitabı var olan yazar kaydıyla ekler (Faz 19C): önce yazar, sonra author_ids.
req POST /api/admin/authors "$ADMIN_TOKEN" "{\"name\":\"Smoke Yazarı $TS\"}"
check "yönetici yazar açar → 201" "$CODE" 201
SMOKE_AUTHOR_ID="$(last_id)"
req POST /api/admin/books "$ADMIN_TOKEN" "{\"title\":\"Smoke Karşılaştırma $TS\",\"author\":\"Y\"}"
check "yazar metniyle kitap ekleme → 400" "$CODE" 400
req POST /api/admin/books "$ADMIN_TOKEN" "{\"title\":\"Smoke Karşılaştırma $TS\",\"author_ids\":[$SMOKE_AUTHOR_ID]}"
check "author_ids ile kitap ekleme → 201" "$CODE" 201
OTHER_ID="$(last_id)"
req PUT "/api/books/$OTHER_ID/rating" "$USER_TOKEN" '{"score":3}'
req GET "/api/books/top-rated?limit=50"
TOP="$(printf '%s' "$BODY" | python3 -c "
import json,sys
d=json.load(sys.stdin)
m,c=d['m'],d['c']
it=[i for i in d['items'] if i['id']==$BOOK_ID]
if not it: print('yok'); sys.exit()
b=it[0]; v=b['rating_count']; r=b['average_rating']
want=round((v/(v+m))*r+(m/(v+m))*c,4)
print('ok' if abs(want-b['weighted_score'])<0.001 and b['weighted_score']!=r else f'{want}!={b[\"weighted_score\"]}')")"
check "weighted_score = Bayes formülü (basit ortalama değil)" "$TOP" ok

echo "Faz 20) Okuma özeti: biten okuma kendi ayında sayılır; özet gizlidir"
req GET "/api/me/reading-stats?year=2026"
check "kimliksiz özet → 401" "$CODE" 401
req GET "/api/me/reading-stats" "$USER_TOKEN"
check "yılsız özet → 400" "$CODE" 400
req POST "/api/me/books/$BOOK_ID/shelf/start" "$USER_TOKEN" '{"started_on":"2026-03-01"}'
check "okumaya başla → 200" "$CODE" 200
req GET "/api/me/library?status=READING" "$USER_TOKEN"
check "süren okumada sürüm var" "$(field 'd["items"][0]["version"] is not None')" True
req POST "/api/me/books/$BOOK_ID/shelf/finish" "$USER_TOKEN" '{"ended_on":"2026-03-15"}'
check "bitir → 200" "$CODE" 200
req GET "/api/me/reading-stats?year=2026" "$USER_TOKEN"
check "özet → 200" "$CODE" 200
check "12 ay, Mart'ta 1 okuma, 1 kitap" "$(field 'str(len(d["by_month"])) + "/" + str(d["by_month"][2]) + "/" + str(d["finished_count"]) + "/" + str(d["distinct_books"])')" "12/1/1/1"
req GET "/api/me/reading-stats?year=2026" "$ADMIN_TOKEN"
check "başkasının özeti boş" "$(field 'd["finished_count"]')" 0

echo "Faz 13) Parola değiştirme: eski parola ölür, yenisi çalışır"
NEW_USER_PW="$(openssl rand -base64 24)"
req POST /api/auth/password "$USER_TOKEN" "{\"current_password\":\"yanlis-$TS\",\"new_password\":\"$NEW_USER_PW\"}"
check "yanlış mevcut parola → 403" "$CODE" 403
req POST /api/auth/password "$USER_TOKEN" "{\"current_password\":\"$USER_PW\",\"new_password\":\"$NEW_USER_PW\"}"
check "parola değişimi → 200" "$CODE" 200
req POST /api/auth/login "" "{\"email\":\"$USER_EMAIL\",\"password\":\"$USER_PW\"}"
check "eski parolayla giriş → 401" "$CODE" 401
req POST /api/auth/login "" "{\"email\":\"$USER_EMAIL\",\"password\":\"$NEW_USER_PW\"}"
check "yeni parolayla giriş → 200" "$CODE" 200

echo "13-15) PostgreSQL + Go + lokal"
req GET /health
H="$(field 'd["status"]')"
check "/health" "$H" ok

echo
echo "Sonuç: $PASS geçti, $FAIL başarısız"
[[ "$FAIL" -eq 0 ]]
