# CLAUDE.md — King's Blog

Đọc file này đầu mỗi phiên. Spec đầy đủ: [docs/PROMPT.md](docs/PROMPT.md). Nếu yêu cầu mâu thuẫn với file này hoặc spec → hỏi trước khi làm. Cập nhật file này khi quy ước thay đổi.

## Dự án

Website cá nhân song ngữ vi/en: portfolio + CV + blog (SEO là ưu tiên) + shop (Phase 4). 1 admin duy nhất, khách không có tài khoản.

| Phần | Stack |
|---|---|
| Backend | Go (xem `backend/go.mod`), Echo v5, pgx/v5 + sqlc, goose, caarlos0/env, slog, testify, testcontainers-go |
| API contract | `api/openapi.yaml` (spec-first) → oapi-codegen (Go strict server) + openapi-typescript (TS) |
| Web | Astro 7 (`output: server`, adapter Node), TS strict, Tailwind 4, i18n routing `/vi`, `/en` |
| Hạ tầng | Docker Compose (caddy, web, api, postgres), GitHub Actions |

Stack đã chốt — không tự ý đổi. Thêm thư viện mới phải nêu lý do + phương án thay thế.

## Cấu trúc

```
api/openapi.yaml              nguồn sự thật cho HTTP API
backend/
  cmd/api/main.go             wiring thủ công (không DI framework); lệnh: serve | migrate | healthcheck
  db/migrations/              goose SQL, nhúng vào binary (migrations.FS). Tên: NNNNN_<module>_<mô_tả>.sql
  db/queries/<module>/        query cho sqlc
  internal/oapi/              CODE SINH (oapi-codegen) — không sửa tay
  internal/server/            composition root HTTP: gom handler các module thành oapi.StrictServerInterface
  internal/platform/          hạ tầng dùng chung, KHÔNG có business logic
                              (config, logger, db, httpx, apperr, events, clock, money, storage, mailer, auth, i18n, health)
  internal/modules/<module>/  domain/ → app/ → adapters/{postgres,http}/ + module.go (facade public)
  internal/archtest/          test kiểm tra luật phụ thuộc
web/src/
  pages/[lang]/               trang public theo ngôn ngữ; pages/index.astro = điều hướng CHỈ theo Accept-Language (có → 302 theo q-value: vi* → /vi, còn lại → /en; không có → trang x-default; không đọc User-Agent)
  layouts/ components/{ui,sections}/ features/{three,admin}/
  i18n/                       vi.json, en.json, t()/useTranslations() — mọi chuỗi UI nằm ở đây
  lib/api/                    schema.d.ts (CODE SINH) + client openapi-fetch
  lib/seo/                    canonical, hreflang, (sau này) JSON-LD, sitemap
  styles/tokens.css           design tokens (CSS variables, light/dark)
deploy/                       docker-compose.dev.yml, Caddyfile.dev, .env.example (prod ở Phase 5)
```

Module: `identity`, `portfolio`, `blog`, `media`, `contact`; shop: `catalog`, `order`, `payment`, `shipping` (chỉ skeleton, KHÔNG đăng ký route tới Phase 4, cờ `SHOP_ENABLED`).

## Luật phụ thuộc (bắt buộc — `internal/archtest` kiểm tra tự động)

1. `domain/` không import Echo, pgx, sqlc, `net/http`, `database/sql`, `platform/db`, `platform/httpx`, `oapi`, hay `app/`/`adapters/`.
2. `app/` chỉ phụ thuộc `domain/` và interface (port) nó tự định nghĩa; không import adapters, Echo, pgx.
3. Module chỉ được import **package gốc** của module khác (`modules/<x>`), không import `modules/<x>/domain|app|adapters`. Hoặc giao tiếp qua event (`platform/events`).
4. `platform/` không import module nghiệp vụ.
5. Mỗi module sở hữu bảng của mình (prefix tên bảng theo module); không JOIN chéo module.
6. DDD tactical (aggregate, value object, domain event) chỉ cho `catalog`, `order` (+ `payment`, `shipping`). Module CRUD giữ đơn giản.

## Quy ước code

- Code, tên biến, comment: **tiếng Anh**. Báo cáo cho chủ dự án: **tiếng Việt**.
- `context.Context` truyền xuyên suốt. Wrap lỗi: `fmt.Errorf("load post: %w", err)`.
- Lỗi domain dùng `platform/apperr` (`ErrNotFound`, `ErrConflict`, `ErrValidation`, `ErrUnauthorized`, `ErrForbidden`, hoặc `apperr.New(kind, code, msg)`). Map sang HTTP **chỉ** ở `platform/httpx/errors.go`. Body lỗi luôn là `Error {code, message, requestId, details}`; lỗi 5xx log đầy đủ, client chỉ nhận thông báo chung.
- Tiền: `money.VND` (int64), không float. Thời gian: `timestamptz` UTC, hiển thị Asia/Ho_Chi_Minh.
- Web: trang public mặc định 0 JS framework; React chỉ cho island cần tương tác (Phase sau). Mỗi trang 1 `<h1>`, có canonical + hreflang.
- Thiết kế: xem mục 6 của spec (cấm gradient tím-xanh, glassmorphism, emoji làm icon, card bóng dày lặp lại...). Tokens ở `web/src/styles/tokens.css` hiện là bản tạm, chốt ở Phase 1.

## Quy trình

- Làm **đúng Phase hiện tại**; cuối phase báo cáo: đã làm gì, cách chạy, việc còn lại, rủi ro. Mỗi phase trên branch riêng (`phase-N/...`), merge qua PR. Conventional Commits (`feat(blog): ...`).
- Đổi API: sửa `api/openapi.yaml` → `make gen` → rồi mới code handler/client. Handler mới: implement method của `oapi.StrictServerInterface` và nhúng handler vào `server.API`.
- Đổi DB: `make migrate-create name=<module>_<mô_tả>` → viết SQL Up/Down → `make gen` (sqlc). Không sửa migration đã chạy.
- Trước khi coi là xong: `make lint test build check-gen` xanh.

## Lệnh

| Lệnh | Việc |
|---|---|
| `make dev` | Chạy toàn stack hot reload tại http://localhost:8080 |
| `make gen` / `make check-gen` | Sinh code (oapi-codegen, sqlc qua Docker, openapi-typescript) / kiểm tra đã sinh |
| `make lint` | golangci-lint (Docker) + ESLint + Prettier + astro check |
| `make test` / `make test-go-short` / `make test-web` | Test Go đầy đủ (cần Docker) + e2e web / chỉ unit test Go / chỉ e2e web (Playwright, chạy trên bản build) |
| `make build` / `make docker-build` / `make docker-smoke` | Build binary + bundle web / build image runtime / chạy thử image web |
| `make migrate-up|down|status` | Migration (dev stack phải đang chạy) |

Môi trường Windows: Makefile tự dùng Git Bash; dùng Node 24 LTS (tối thiểu 22.23.4 cho Astro 7). `astro`, `@astrojs/node` là devDependencies: bản build standalone đã gói runtime vào `dist/server`.
