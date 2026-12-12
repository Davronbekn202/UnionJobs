# UnionJobs: ishga tushirish (Windows + WSL)

1. Eski `ishtop\.env` faylingizni saqlab qo'ying (tokeningiz shu faylda). Yangi papkaga `.env` ni ko'chiring.
   `.env` da kerak bo'ladi: `DB_PASSWORD=` (sizning parolingiz), `TELEGRAM_BOT_TOKEN=...`
2. PowerShell (loyiha papkasida):
   docker compose up -d --build
3. WSL (loyiha papkasida, oyna yopilmasin):
   bash scripts/tunnel.sh
   Skript manzilni topadi, `.env` ga yozadi, backendni yangilaydi va Telegram menyusini sozlaydi.
4. Telegram'da botni qayta oching va menyu tugmasini bosing.

Bepul tunnel manzili har safar o'zgaradi, shuning uchun 3-qadamni har safar qayta bajaring.
