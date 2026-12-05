# syntax=docker/dockerfile:1
# BookHub web imajı (Faz 11): frontend'i derle, NGINX ile sun, /api'yi Go API'ye ilet.

# DIGEST SABİTLEME (tag@sha256): "node:26-alpine" etiketi her hafta başka bir imaja işaret
# edebilir; digest ise tek bir içeriğin parmak izidir. Böylece dünkü build ile bugünkü aynı
# temeli kullanır (tekrarlanabilirlik) ve bir etiketi ele geçiren biri bize başka bir imaj
# yediremez. Bedeli: güvenlik yamaları kendiliğinden gelmez → .github/dependabot.yml onları
# haftalık PR olarak getirir. Etiket, insan okusun diye digest'in yanında duruyor.
#
# ---------- Aşama 1: derleme ----------
# Bu aşamadaki hiçbir şey son imaja GİRMEZ (node, npm, node_modules). Tarayıcılar burada
# npm'in kendi gömülü paketlerinde (tar, undici, ip-address, brace-expansion) açık bildirir
# (2026-09: 4 high, 5 medium); yayınlanan imajda bulunmadıkları için CI'daki Trivy taraması
# yalnız SON imajları tarar. npm@latest bile aynı sürümleri gömüyordu — upstream düzeltmesini
# Dependabot'un getireceği yeni node imajı taşıyacak.
FROM node:26-alpine@sha256:8996bb5821d62a8fd9bb27c1cb07462f3fdce6e47d640c6a881ead0b064ce216 AS build
WORKDIR /src
# Önce yalnız paket dosyaları: bağımlılık katmanı kod değişiminde cache'ten gelir.
COPY package.json package-lock.json ./
# --ignore-scripts: bağımlılıkların kurulum betikleri çalışmaz. Paketleme projenin betiğiyle (npx değil);
# yalnız vite: tip kontrolü CI'ın işi, test koduna ait bir tip hatası yayın imajını durdurmasın.
RUN npm ci --no-audit --no-fund --ignore-scripts
COPY . .
RUN npm run bundle

# ---------- Aşama 2: sunum ----------
# RESMİ nginx imajı, root'suz çalışma BURADA kurulur. Önceden nginxinc/nginx-unprivileged kullanılıyordu;
# o imaj güvenlik yamalarını haftalarca geç yayınladı (1.30.6'da kaldı, resmi imaj 1.30.8'deyken) ve
# Trivy istisnası gerektirdi (#106). Resmi imajı root'suz çalıştırmak için gereken üç değişiklik
# nginx/nginx.conf'ta (kullanıcı satırı yok, pid ve geçici dizinler /tmp'de).
# Süreç root DEĞİL (uid 101) çalışır. Bedeli: 1024 altı portlara bağlanamaz → 80 yerine 8080'de
# dinler (dışarıya hangi porttan açılacağına compose/k8s karar verir). Temel imajın bildirdiği 80
# portu imaj bilgisinde kalır; orada dinleyen bir şey yoktur.
# API imajındaki "nonroot" kararının web tarafındaki karşılığı; k8s'te runAsNonRoot ile uyumlu.
# -slim: dinamik modülsüz sürüm (geoip, image-filter, njs, xslt ve kütüphaneleri — libxml2,
# libxslt, gd… — yok). Hiçbirini kullanmıyoruz; daha az paket = daha küçük saldırı yüzeyi.
# Healthcheck'in wget'i busybox'tan gelir, slim'de de var.
FROM nginx:stable-alpine-slim@sha256:e9eaa7298465eab06d618c51556fdcf3fb5061f9ff40bd28ee898fbd7ee7f900
# Taban imaj yenilenmeden çıkan Alpine yamaları: sabitlenmiş digest bunları getiremez, üst kaynak
# yeni imaj yayınlayana kadar Trivy kırmızı kalırdı (2026-11: musl, zlib). Paketler derleme anındaki
# yamalı sürümdür; bedeli, iki derlemenin paket sürümünün birebir aynı olmayabilmesi.
# nginx paketi temel imajda sürümüne sabitlidir; bu adım onu yükseltmez, yeni digest yükseltir.
RUN apk --no-cache upgrade
COPY nginx/nginx.conf /etc/nginx/nginx.conf
COPY nginx/default.conf /etc/nginx/conf.d/default.conf
COPY nginx/security-headers.conf nginx/api-proxy.conf /etc/nginx/snippets/
COPY --from=build /src/dist /usr/share/nginx/html
# Derlenen commit /version.txt olarak sunulur; yayın akışı web servisinin yeni sürümde olduğunu
# buradan okur (F22). Northflank argümanı her derlemede kendisi verir (NF_GIT_SHA); elle derlemede
# dosyada "bilinmiyor" yazar. Dosya `location /` ile sunulur (Cache-Control: no-cache).
ARG NF_GIT_SHA=""
RUN echo "${NF_GIT_SHA:-bilinmiyor}" > /usr/share/nginx/html/version.txt
# Sayısal uid: k8s'te runAsNonRoot kullanıcı adını doğrulayamaz. Dosyalar root'undur ve herkes
# okuyabilir: süreç kendi yapılandırmasını ve sunduğu dosyaları DEĞİŞTİREMEZ.
USER 101
EXPOSE 8080
HEALTHCHECK --interval=10s --timeout=3s --retries=3 CMD wget -qO- http://127.0.0.1:8080/healthz || exit 1
