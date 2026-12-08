# King's Blog

Website cá nhân song ngữ (vi/en): portfolio, CV, blog kỹ thuật, và shop (sau này).

- **Backend:** Go + Echo v5, PostgreSQL (pgx + sqlc, goose), OpenAPI spec-first.
- **Web:** Astro 7 (SSR + prerender), TypeScript, Tailwind CSS 4.
- **Hạ tầng:** Docker Compose, Caddy, GitHub Actions.

Quy ước và kiến trúc: [CLAUDE.md](CLAUDE.md). Spec đầy đủ và lộ trình: [docs/PROMPT.md](docs/PROMPT.md).

## Yêu cầu

| Công cụ | Phiên bản |
|---|---|
| Docker (Desktop) | có Compose v2 |
| Go | theo `backend/go.mod` |
| Node.js | ≥ 22.23.4 (khuyến nghị 24 hoặc 26 LTS) |
| pnpm | 12.26.0 (`npm i -g pnpm@12.26.0`) |
| GNU make | Windows: `winget install ezwinports.make` (recipe chạy bằng Git Bash) |

sqlc và golangci-lint chạy qua Docker; oapi-codegen được pin trong `backend/go.mod` (`go tool`).

## Chạy local

```bash
cp deploy/.env.example deploy/.env   # tuỳ chọn, chỉ khi muốn đổi mặc định
make dev                             # postgres + api (air) + web (astro dev) + caddy
```

| URL | Nội dung |
|---|---|
| http://localhost:8080 | Site (tự chuyển sang `/vi` hoặc `/en` theo trình duyệt) |
| http://localhost:8080/healthz | Liveness của API |
| http://localhost:8080/readyz | Readiness (kiểm tra DB) |
| localhost:5432 | PostgreSQL (`kingsblog` / `kingsblog`) |

Sửa file `.go` hoặc `.astro` thì container tự reload. Migration chạy tự động khi API khởi động ở dev (`AUTO_MIGRATE=true`).

`make dev-down` để dừng, `make dev-reset` để xoá luôn dữ liệu DB.

## Lệnh thường dùng

```bash
make help            # danh sách lệnh
make gen             # sinh lại code từ api/openapi.yaml và db/queries
make lint            # lint Go + web
make test            # test Go (integration test cần Docker) + e2e web (Playwright)
make build           # build binary Go + bundle Astro
make migrate-create name=blog_init
```

## Biến môi trường

Xem [deploy/.env.example](deploy/.env.example). Backend đọc toàn bộ cấu hình từ ENV (`backend/internal/platform/config`); web đọc qua `astro:env` (`web/astro.config.mjs`).

## Deploy

Sẽ bổ sung ở Phase 5 (Caddy HTTPS, GHCR, deploy qua SSH, backup PostgreSQL).
