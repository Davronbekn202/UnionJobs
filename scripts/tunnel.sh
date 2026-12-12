#!/usr/bin/env bash
# UnionJobs: Cloudflare tunnel ochadi, manzilni .env va Telegram menyusiga yozadi,
# backendni yangi .env bilan qayta ishga tushiradi. Ishlatish: ./scripts/tunnel.sh (WSL/Linux)
set -euo pipefail
cd "$(dirname "$0")/.."

PORT="${FRONTEND_PORT:-3000}"
ENV_FILE=".env"
sed -i 's/\r$//' "$ENV_FILE"   # Windows CRLF ni olib tashlash

command -v cloudflared >/dev/null || { echo "cloudflared topilmadi. O'rnating: https://github.com/cloudflare/cloudflared/releases"; exit 1; }
command -v docker >/dev/null || { echo "docker topilmadi"; exit 1; }

TOKEN=$(grep '^TELEGRAM_BOT_TOKEN=' "$ENV_FILE" | cut -d= -f2- | tr -d '\r\n ')
if [ -z "$TOKEN" ] || [ "$TOKEN" = "put_new_token_here" ]; then
  echo ".env faylda TELEGRAM_BOT_TOKEN ni to'ldiring"; exit 1
fi

LOG=$(mktemp)
cloudflared tunnel --url "http://localhost:$PORT" >"$LOG" 2>&1 &
CF_PID=$!
trap 'kill $CF_PID 2>/dev/null || true; rm -f "$LOG"' EXIT

echo "Tunnel manzili kutilmoqda..."
URL=""
for _ in $(seq 1 60); do
  URL=$(grep -oE 'https://[a-zA-Z0-9-]+\.trycloudflare\.com' "$LOG" | head -1 || true)
  [ -n "$URL" ] && break
  sleep 1
done
[ -n "$URL" ] || { echo "Manzil chiqmadi. Log:"; cat "$LOG"; exit 1; }
echo "Manzil: $URL"

echo "Manzil tayyor bo'lishini kutyapman..."
for _ in $(seq 1 60); do
  code=$(curl -s -o /dev/null -w '%{http_code}' "$URL" || true)
  [ "$code" = "200" ] && break
  sleep 2
done
[ "$code" = "200" ] || { echo "Manzil ochilmadi (HTTP $code). Bir daqiqadan keyin qayta urining."; exit 1; }

if grep -q '^TELEGRAM_MINI_APP_URL=' "$ENV_FILE"; then
  sed -i "s#^TELEGRAM_MINI_APP_URL=.*#TELEGRAM_MINI_APP_URL=$URL#" "$ENV_FILE"
else
  echo "TELEGRAM_MINI_APP_URL=$URL" >> "$ENV_FILE"
fi

# Backend yangi URL bilan qayta yaratiladi (/start tugmasi va menyu shu URL ni oladi)
docker compose rm -sf backend >/dev/null 2>&1 || true
docker compose up -d --no-deps backend >/dev/null 2>&1 || echo "Ogohlantirish: backend qayta ishga tushmadi (docker compose logs backend)"

BODY=$(printf '{"menu_button":{"type":"web_app","text":"UnionJobs","web_app":{"url":"%s"}}}' "$URL")
RES=$(curl -s -X POST "https://api.telegram.org/bot$TOKEN/setChatMenuButton" -H "Content-Type: application/json" -d "$BODY")
echo "Telegram javobi: $RES"
case "$RES" in *'"ok":true'*) ;; *) echo "Menyu o'rnatilmadi. Token noto'g'ri bo'lishi mumkin."; exit 1;; esac

echo
echo "Tayyor. Mini App: $URL"
echo "Telegram'da botni qayta oching va menyu tugmasini bosing."
echo "Bu oyna ochiq tursin. To'xtatish: Ctrl+C"
wait $CF_PID
