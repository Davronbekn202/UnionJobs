# UnionJobs — Telegram Mini App Job Marketplace

UnionJobs is a production-ready Telegram Mini App job marketplace built with Go (Gin, GORM), React (TypeScript, Vite, Tailwind CSS), PostgreSQL, and Google Gemini AI.

## Quick Start (Phase 1)

1. Copy environment variables:
   ```bash
   cp .env.example .env
   ```
2. Start services via Docker Compose:
   ```bash
   docker-compose up --build -d
   ```
3. Check API Health:
   ```bash
   curl http://localhost:8080/health
   ```

## Botni ishga tushirish
1. @BotFather'dan token oling va `.env` ga `TELEGRAM_BOT_TOKEN` yozing.
2. `TELEGRAM_MINI_APP_URL` ga frontendning HTTPS manzilini yozing (test uchun: `cloudflared tunnel --url http://localhost:3000`).
3. `docker-compose up --build -d`, keyin botga `/start` yuboring.

## Ishga tushirish (UnionJobs)
```bash
cd ishtop
docker compose down            # eski "ishtop" konteynerlari ishlayotgan bo'lsa, avval o'sha papkada
docker compose up --build -d
curl http://localhost:8080/health
```
- Vebsayt: http://localhost:3000 (Telegram ichida ochilishi uchun HTTPS kerak: `cloudflared tunnel --url http://localhost:3000`, olingan manzilni `.env` dagi `TELEGRAM_MINI_APP_URL` ga yozing va `docker compose restart backend`).
- Bot nomi: BotFather da `/setname` orqali ham UnionJobs qiling.
- Loglar: `docker compose logs -f backend`.
