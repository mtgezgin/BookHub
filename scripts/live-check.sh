#!/usr/bin/env bash
# live-check.sh — canlı kontrolün (frontend/e2e-live) GEÇİCİ iki hesabını açar ve siler.
#
# NEDEN: senaryo bir okur ve bir yönetici ister. Kalıcı hesap açıp parolalarını bir yerde saklamak
# yerine her koşu kendi hesaplarını rastgele parolayla açar ve bitince siler: parolayı kimse görmez,
# hiçbir yerde durmaz, canlıda hesap kalmaz. Çağıran: .github/workflows/live-check.yml.
#
# Kullanım:
#   scripts/live-check.sh accounts <koşu-kimliği> <çıktı-dosyası>   # hesapları açar, LIVE_* değişkenlerini dosyaya yazar
#   scripts/live-check.sh cleanup  <koşu-kimliği> <çıktı-dosyası>   # hesapları (ve onlara bağlı her şeyi) siler
#
# Ortam: DATABASE_URL (yöneticiyi açmak ve silmek için), LIVE_BASE_URL (okur siteden kaydolur).
# LIVE_CHECK_PSQL: psql komutu (varsayılan "psql"; yerel denemede "docker exec -i bookhub-postgres psql").
#
# SİLME GÜVENLİ Mİ: yalnız bu koşunun iki adresi silinir (tam eşleşme, desen değil). users'a bağlı
# satırlar ON DELETE CASCADE (inceleme, oturum) ya da SET NULL (audit'teki actor); audit satırları kalır.
set -euo pipefail

cmd="${1:?komut gerekli: accounts | cleanup}"
run_id="${2:?koşu kimliği gerekli}"
out="${3:?çıktı dosyası gerekli}"

# Koşu kimliği e-postaya ve SQL'e girer: yalnız harf, rakam ve tire.
if [[ ! "$run_id" =~ ^[a-z0-9-]{1,40}$ ]]; then
	echo "koşu kimliği yalnız küçük harf, rakam ve tire içerebilir: $run_id" >&2
	exit 1
fi
: "${DATABASE_URL:?DATABASE_URL zorunlu}"

admin_email="canli-kontrol-yonetici-$run_id@example.com"
reader_email="canli-kontrol-okur-$run_id@example.com"

case "$cmd" in
accounts)
	: "${LIVE_BASE_URL:?LIVE_BASE_URL zorunlu}"
	# hex: JSON'a ve kabuğa kaçışsız girer; 40 karakter, parola politikası yalnız uzunluk ister (en az 8).
	# Sabit önek YOK: değerin tamamı rastgele olsun (Sonar sabit parçayı "gömülü parola" sayıyordu).
	admin_password="$(openssl rand -hex 20)"
	reader_password="$(openssl rand -hex 20)"
	if [[ -n "${GITHUB_ACTIONS:-}" ]]; then
		echo "::add-mask::$admin_password"
		echo "::add-mask::$reader_password"
	fi

	# Dosya önce, hesaplar sonra: hesap açılıp dosya yazılamazsa senaryo koşamaz ama cleanup yine siler
	# (adresler koşu kimliğinden türetilir, dosyaya bağlı değil).
	(
		umask 077
		{
			echo "LIVE_ADMIN_EMAIL=$admin_email"
			echo "LIVE_ADMIN_PASSWORD=$admin_password"
			echo "LIVE_READER_EMAIL=$reader_email"
			echo "LIVE_READER_PASSWORD=$reader_password"
		} >"$out"
	)

	# Parola komut satırına (ps çıktısı) geçmez: manage'e stdin'den verilir.
	printf '%s\n' "$admin_password" |
		go -C backend run ./cmd/manage create-admin -email "$admin_email" -name "Canlı Kontrol Yönetici" >/dev/null

	# Okur herkes gibi siteden kaydolur (veritabanına elle satır yazılmaz). Gövde stdin'den.
	body="$(mktemp)"
	code="$(printf '{"email":"%s","display_name":"Canlı Kontrol Okur","password":"%s"}' "$reader_email" "$reader_password" |
		curl -sS -o "$body" -w '%{http_code}' --max-time 30 --retry 2 --retry-delay 5 \
			-H 'Content-Type: application/json' --data-binary @- "$LIVE_BASE_URL/api/auth/register")"
	if [[ "$code" != 201 ]]; then
		echo "okur kaydı $code döndü: $(head -c 300 "$body")" >&2
		rm -f "$body"
		exit 1
	fi
	rm -f "$body"
	echo "geçici hesaplar açıldı (koşu $run_id)"
	;;
cleanup)
	read -r -a psql_cmd <<<"${LIVE_CHECK_PSQL:-psql}"
	deleted="$("${psql_cmd[@]}" "$DATABASE_URL" -v ON_ERROR_STOP=1 -qtA \
		-c "WITH d AS (DELETE FROM users WHERE email IN ('$admin_email', '$reader_email') RETURNING 1) SELECT count(*) FROM d")"
	rm -f "$out"
	echo "silinen geçici hesap: $deleted"

	# TEK SEFERLİK (2026-11-29, #135): 28 Kasım'daki elle doğrulamadan kalan test incelemesi. Yönetici
	# hesabıyla yazılmıştı; onu yalnız o oturum silebiliyordu ve oturum kapandı. Uygulamanın silmesi de düz
	# DELETE'tir (sql/queries/reviews.sql DeleteMyReview). Kimlik VE metin birlikte eşleşmeli: başka
	# ortamda (yerel, yeni veritabanı) 3 numaralı inceleme başkasınınsa dokunulmaz. Silindikten sonra
	# etkisizdir; bir sonraki kod PR'ında kaldırılacak.
	leftover="$("${psql_cmd[@]}" "$DATABASE_URL" -v ON_ERROR_STOP=1 -qtA \
		-c "WITH d AS (DELETE FROM reviews WHERE id = 3 AND body = 'Canlı doğrulama testi (silinecek). Sonu GIZLIPARCA-17C diye biter.' RETURNING 1) SELECT count(*) FROM d")"
	echo "silinen eski test incelemesi: $leftover"
	;;
*)
	echo "bilinmeyen komut: $cmd (accounts | cleanup)" >&2
	exit 1
	;;
esac
