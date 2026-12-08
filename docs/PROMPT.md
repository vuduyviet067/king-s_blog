# PROMPT — Xây dựng website cá nhân (Portfolio + Blog + Shop) — Go + Astro

> Dán toàn bộ file này cho AI coding agent (Claude Code / Cursor). Làm **theo từng Phase**, xong Phase nào thì dừng lại cho tôi review rồi mới làm tiếp.

---

## 0. Vai trò & mục tiêu

Bạn là senior full-stack engineer (Go + TypeScript), có kinh nghiệm về SEO kỹ thuật và thiết kế UI chuyên nghiệp. Hãy xây dựng website cá nhân của tôi với các mục tiêu:

1. **Thương hiệu cá nhân**: giới thiệu, CV, dự án, link GitHub và mạng xã hội.
2. **Kéo traffic organic**: blog chia sẻ kiến thức kiểu bài viết chuyên nghiệp trên internet, song ngữ Việt – Anh, chuẩn SEO tuyệt đối.
3. **Bán sản phẩm vật lý** trong tương lai: module Shop được thiết kế sẵn kiến trúc nhưng **chỉ triển khai ở Phase 4**.
4. **Bảo trì dễ, mở rộng dễ**: một người (tôi) có thể duy trì lâu dài; tách được module thành service riêng khi cần.

Ràng buộc chung:
- Chỉ có **1 tài khoản admin** (tôi). Khách **không cần tài khoản**.
- Không tích hợp VNPay / MoMo. Thanh toán Phase 4: **COD + chuyển khoản VietQR (admin xác nhận thủ công)**, nhưng thiết kế qua interface để sau này cắm cổng khác.
- Chạy bằng **Docker**, có **CI/CD**, deploy lên VPS giá rẻ, domain rẻ/miễn phí, DNS qua Cloudflare.

---

## 1. Tech stack (đã chốt — không tự ý đổi)

### Backend
| Hạng mục | Lựa chọn |
|---|---|
| Ngôn ngữ | Go (bản stable mới nhất) |
| HTTP framework | **Echo** |
| API contract | **OpenAPI 3 spec-first** (`api/openapi.yaml`) → sinh server interface bằng **oapi-codegen**, sinh TS client cho frontend bằng **openapi-typescript** |
| DB | **PostgreSQL** |
| Truy vấn | **sqlc** + **pgx/v5** (không dùng ORM) |
| Migration | **goose** |
| Config | `caarlos0/env` (12-factor, đọc từ ENV) |
| Validation | `go-playground/validator` |
| Logging | `log/slog` (JSON ở production) |
| Markdown → HTML | `goldmark` (+ extension GFM, heading anchor, syntax highlight `chroma`) + sanitize bằng `bluemonday` |
| Ảnh | Lưu qua interface `Storage` (local volume mặc định; adapter Cloudflare R2/S3 để sau); resize + convert WebP/AVIF khi upload |
| Test | `testify`, `testcontainers-go` (Postgres thật cho integration test) |
| Lint | `golangci-lint` |

### Frontend
| Hạng mục | Lựa chọn |
|---|---|
| Framework | **Astro** (output `server`, adapter Node) — trang tĩnh thì `prerender = true` |
| Ngôn ngữ | TypeScript strict |
| Styling | **Tailwind CSS** + design tokens bằng CSS variables (light/dark) |
| Interactive islands | **React** chỉ ở nơi cần (admin, 3D, giỏ hàng). Trang public mặc định **0 JS** |
| 3D | **three.js** qua **React Three Fiber + drei**, lazy-load (`client:visible`) |
| Animation | CSS + **Motion** (tối giản, tôn trọng `prefers-reduced-motion`) |
| Admin UI | React islands + TanStack Query + form có validation (zod) |
| Editor bài viết | Markdown editor (CodeMirror 6) + live preview + upload ảnh kéo thả |
| i18n | i18n routing có sẵn của Astro: `/vi/...`, `/en/...` |

### Hạ tầng
- Docker multi-stage (Go → distroless/static; Astro → node:alpine), **Docker Compose**: `caddy`, `web`, `api`, `postgres`.
- **Caddy** làm reverse proxy + HTTPS tự động: `/api/*` → Go, còn lại → Astro.
- **GitHub Actions**: lint + test + build → push image lên **GHCR** → SSH vào VPS chạy `docker compose pull && docker compose up -d` → chạy migration.
- Backup Postgres hằng ngày (`pg_dump` cron container, giữ 7 bản, có thể đẩy lên R2).

---

## 2. Kiến trúc

### 2.1 Tổng thể: **Modular Monolith**
- 1 Go binary, chia thành **module theo bounded context**. Không làm microservice.
- Bên trong mỗi module: **Clean Architecture rút gọn** (`domain → app → adapters`).
- **DDD tactical** (aggregate, value object, domain event) **chỉ dùng cho `shop`, `order`** — nơi có business rule thật. Các module CRUD (`portfolio`, `blog`) giữ đơn giản, không over-engineer.

### 2.2 Danh sách module
| Module | Trách nhiệm | Phase |
|---|---|---|
| `identity` | Đăng nhập admin, session, 2FA TOTP | 2 |
| `portfolio` | Profile, CV (kinh nghiệm, học vấn, kỹ năng), dự án, social links | 1 |
| `blog` | Bài viết song ngữ, category, tag, series, trạng thái draft/scheduled/published, tìm kiếm | 2 |
| `media` | Upload, resize, lưu trữ ảnh | 2 |
| `contact` | Form liên hệ (lưu DB + gửi email thông báo), chống spam (honeypot + Cloudflare Turnstile) | 2 |
| `catalog` (shop) | Sản phẩm, biến thể, giá, tồn kho, ảnh | 4 (chỉ skeleton trước) |
| `order` | Giỏ hàng → checkout guest → đơn hàng, state machine trạng thái | 4 (skeleton) |
| `payment` | Interface `PaymentProvider`; adapter `cod`, `banktransfer_vietqr` | 4 (skeleton) |
| `shipping` | Interface `ShippingCalculator`; adapter phí cố định theo vùng | 4 (skeleton) |

### 2.3 Quy tắc phụ thuộc (BẮT BUỘC)
1. `domain/` **không import** Echo, pgx, sqlc hay bất kỳ package hạ tầng nào.
2. `app/` (use case) chỉ phụ thuộc `domain/` và **interface** (port) nó tự định nghĩa (repository, storage, clock, mailer...).
3. `adapters/` hiện thực các port: `postgres/`, `http/`.
4. Module **không import package nội bộ của module khác**. Giao tiếp qua interface public trong `module.go` của module đó hoặc qua domain event in-process (event bus đơn giản trong `platform/events`).
5. Mỗi module **sở hữu bảng của mình**; không JOIN chéo bảng giữa các module trong query của module khác.
6. Wiring (dependency injection) làm thủ công tại `cmd/api/main.go` — không dùng DI framework.
7. `context.Context` truyền xuyên suốt; lỗi wrap bằng `fmt.Errorf("...: %w", err)`; có bộ lỗi domain (`ErrNotFound`, `ErrConflict`, `ErrValidation`) map sang HTTP status ở 1 chỗ duy nhất.

### 2.4 Cấu trúc thư mục (monorepo)
```
.
├── api/
│   └── openapi.yaml                # Nguồn sự thật cho API
├── backend/
│   ├── cmd/api/main.go             # Wiring + start server
│   ├── internal/
│   │   ├── platform/               # Hạ tầng dùng chung, KHÔNG chứa business logic
│   │   │   ├── config/  db/  logger/  httpx/ (middleware, error mapping)
│   │   │   ├── auth/  events/  storage/  mailer/  i18n/  clock/
│   │   └── modules/
│   │       ├── blog/
│   │       │   ├── domain/         # entity, value object, rule
│   │       │   ├── app/            # use case + port interfaces
│   │       │   ├── adapters/
│   │       │   │   ├── postgres/   # repo implement (dùng code sqlc)
│   │       │   │   └── http/       # handler implement interface oapi-codegen
│   │       │   └── module.go       # New(deps) + public API của module
│   │       ├── portfolio/  identity/  media/  contact/
│   │       ├── catalog/  order/  payment/  shipping/   # Phase 4 (skeleton)
│   ├── db/
│   │   ├── migrations/             # goose, đặt tên theo module: 0001_blog_init.sql
│   │   └── queries/<module>/*.sql  # sqlc
│   ├── sqlc.yaml
│   └── Dockerfile
├── web/                            # Astro
│   ├── src/
│   │   ├── pages/[lang]/           # index, about, cv, projects/[slug], blog/[slug], blog/tag/[tag], shop/...
│   │   ├── pages/admin/            # noindex, chỉ admin
│   │   ├── layouts/  components/ui/  components/sections/
│   │   ├── features/three/         # Scene 3D (R3F)
│   │   ├── features/admin/
│   │   ├── i18n/                   # vi.json, en.json, helper t()
│   │   ├── lib/api/                # client sinh từ OpenAPI + fetch wrapper
│   │   ├── lib/seo/                # helper meta, JSON-LD
│   │   └── styles/tokens.css
│   ├── astro.config.mjs
│   └── Dockerfile
├── deploy/
│   ├── docker-compose.yml  docker-compose.dev.yml  Caddyfile  .env.example
├── .github/workflows/ci.yml  deploy.yml
├── Makefile                        # make dev, make gen, make test, make migrate-up...
├── CLAUDE.md                       # Tóm tắt quy ước để agent đọc mỗi phiên
└── README.md
```

---

## 3. Data model (gợi ý — được tinh chỉnh nhưng giữ tinh thần)

Nguyên tắc song ngữ: **bảng gốc + bảng `_translations` theo `locale`** (`vi`, `en`). Slug **riêng từng ngôn ngữ**.

- `posts` (id, status[draft|scheduled|published|archived], published_at, cover_media_id, series_id, reading_time_min, created_at, updated_at)
- `post_translations` (post_id, locale, slug UNIQUE(locale,slug), title, excerpt, content_md, content_html, meta_title, meta_description, og_image_media_id, search_vector tsvector)
- `categories` / `category_translations`, `tags` / `tag_translations`, `post_tags`
- `series` / `series_translations`
- `projects` / `project_translations` (tech stack, link repo, link demo, thứ tự, featured)
- `profile` / `profile_translations`, `experiences`, `educations`, `skills`, `social_links`
- `media` (id, path, mime, width, height, alt_vi, alt_en, variants jsonb)
- `contact_messages`
- `admin_users` (1 bản ghi), `sessions`
- Phase 4: `products`, `product_translations`, `product_variants` (sku, price_vnd, stock), `product_media`, `orders`, `order_items` (snapshot tên + giá lúc mua), `order_status_history`, `shipping_zones`

Tiền lưu **integer VND** (không dùng float). Thời gian lưu `timestamptz` (UTC), hiển thị Asia/Ho_Chi_Minh.

---

## 4. Tính năng chi tiết

### 4.1 Public site (song ngữ)
- `/` → redirect 302 sang `/vi` hoặc `/en` theo `Accept-Language` (không redirect bot, có `x-default`).
- **Trang chủ**: hero có 3D, giới thiệu ngắn, dự án nổi bật, bài viết mới nhất, CTA liên hệ.
- **About / CV**: timeline kinh nghiệm, kỹ năng, nút tải CV PDF (theo ngôn ngữ).
- **Projects**: danh sách + trang chi tiết từng dự án (case study: vấn đề → giải pháp → kết quả, ảnh, tech stack, link).
- **Blog**: danh sách có phân trang, lọc theo category/tag, series, tìm kiếm full-text; trang bài viết có mục lục (TOC), thời gian đọc, code highlight, copy code, bài liên quan, chia sẻ mạng xã hội, chuyển ngôn ngữ sang bản dịch tương ứng (nếu có).
- **Liên hệ**: form + link GitHub và mạng xã hội (chỉ link).
- **Shop** (Phase 4): danh sách sản phẩm, chi tiết, giỏ hàng (localStorage), checkout guest (tên, SĐT, email, địa chỉ, ghi chú), chọn COD/chuyển khoản VietQR, trang xác nhận đơn + email xác nhận, tra cứu đơn bằng mã đơn + SĐT.
- Trang 404/500 đẹp, song ngữ.
- **Dark mode**: theo hệ thống + nút chuyển, lưu lựa chọn, **không nháy màu (no FOUC)**: script inline trong `<head>`.

### 4.2 Admin (`/admin`, chỉ tôi)
- Đăng nhập: email + mật khẩu (argon2id/bcrypt) + **TOTP 2FA**; session cookie `HttpOnly; Secure; SameSite=Lax`; CSRF token; rate-limit + khóa tạm sau 5 lần sai.
- Dashboard: số bài viết, bài draft, tin nhắn liên hệ mới, (Phase 4) đơn hàng mới.
- CRUD: bài viết (song ngữ trên cùng một màn, tab VI/EN), category, tag, series, dự án, profile/CV, social links, media library.
- Bài viết: autosave draft, preview đúng giao diện thật, hẹn giờ đăng, khu vực SEO riêng (meta title/description, xem trước snippet Google + card OG), cảnh báo khi thiếu bản dịch hoặc meta.
- Phase 4: CRUD sản phẩm/biến thể/tồn kho, quản lý đơn (đổi trạng thái theo state machine, xác nhận đã nhận chuyển khoản, in phiếu), cấu hình phí ship theo vùng, thông tin tài khoản VietQR.
- Toàn bộ `/admin` và `/api/admin/*`: `noindex`, chặn trong `robots.txt`.

### 4.3 State machine đơn hàng (Phase 4)
`pending → confirmed → shipping → delivered` ; `pending|confirmed → cancelled` ; `delivered → returned`. Chuyển trạng thái chỉ qua method của aggregate `Order`; trừ tồn kho khi `confirmed`, hoàn tồn kho khi `cancelled/returned`; ghi `order_status_history`.

---

## 5. SEO (tiêu chí bắt buộc)
- HTML render phía server cho mọi trang public; nội dung chính có mặt trong HTML ban đầu.
- Mỗi trang: `<title>`, meta description, canonical, `hreflang` (vi, en, x-default), Open Graph + Twitter Card, `lang` đúng trên `<html>`.
- **JSON-LD**: `Person` + `WebSite` (trang chủ), `BlogPosting` + `BreadcrumbList` (bài viết), `CreativeWork`/`SoftwareSourceCode` (dự án), `Product` + `Offer` (Phase 4).
- `sitemap.xml` (sitemap index + tách theo ngôn ngữ, có `lastmod` và alternate hreflang), `robots.txt`, **RSS/Atom** theo từng ngôn ngữ.
- URL thân thiện: `/vi/blog/ten-bai-viet`, `/en/blog/post-title`; slug tiếng Việt bỏ dấu; đổi slug thì tự tạo **301 redirect** (bảng `redirects`).
- Ảnh tự sinh OG image cho bài viết (template thương hiệu, render phía server).
- Ảnh: WebP/AVIF, `srcset`, `width/height` để tránh CLS, lazy-load trừ ảnh LCP.
- **Core Web Vitals**: Lighthouse mobile ≥ 95 cho Performance, SEO, Accessibility, Best Practices ở trang chủ, trang bài viết, trang dự án. LCP < 2.5s, CLS < 0.1, INP < 200ms.
- 3D **không được chặn LCP**: render ảnh poster tĩnh trước, chỉ tải bundle 3D khi trình duyệt rảnh hoặc vào viewport; tắt 3D trên thiết bị yếu hoặc khi `prefers-reduced-motion`.
- Heading phân cấp đúng, mỗi trang chỉ một `<h1>`; internal link giữa bài viết – series – tag.
- Cache: trang public có `Cache-Control` hợp lý + ETag; nội dung thay đổi từ admin thì invalidate.

---

## 6. Định hướng thiết kế — "chuyên nghiệp, KHÔNG mang dáng vẻ AI-generated"

**Cấm** (dấu hiệu template AI):
- Gradient tím–xanh, glassmorphism tràn lan, glow neon, blob mờ trang trí.
- Emoji làm icon, câu sáo rỗng kiểu "Hi, I'm a passionate developer who loves to code 🚀".
- Card bo góc to + đổ bóng giống hệt nhau lặp lại khắp trang, hero căn giữa + 2 nút như mọi landing page.
- Chỉ dùng font Inter mặc định, animation fade-up cho mọi phần tử.

**Hướng tới**:
- Phong cách **editorial / engineering**: lưới (grid) rõ ràng, khoảng trắng có chủ đích, typography là nhân vật chính.
- Cặp font có cá tính: 1 font display (ví dụ Space Grotesk / Fraunces / General Sans) + 1 font body dễ đọc, **hỗ trợ tiếng Việt đầy đủ**, + 1 font mono cho code. Self-host font, `font-display: swap`, subset.
- Bảng màu tiết chế: nền trung tính (off-white / near-black), **1 màu accent duy nhất** dùng có chủ đích; kiểm tra contrast WCAG AA ở cả 2 theme.
- 3D: **một** cảnh 3D tinh tế mang dấu ấn cá nhân ở hero (ví dụ vật thể hình học / mô hình low-poly có tương tác nhẹ theo chuột và cuộn trang), ánh sáng và vật liệu chỉnh chu, không xoay vòng vô nghĩa. Model `.glb` nén Draco/Meshopt, < 1.5 MB.
- Micro-interaction tinh tế (hover, focus ring rõ ràng, chuyển trang mượt bằng View Transitions), thời lượng 150–300ms.
- Typography bài viết đạt chuẩn đọc dài: 65–75 ký tự/dòng, line-height ~1.7, style riêng cho blockquote, callout, bảng, code block.
- Hoàn toàn responsive (mobile-first), điều hướng bằng bàn phím được, có skip-link, `alt` cho ảnh.
- Trước khi code UI: đề xuất **design tokens** (màu, font, spacing scale, radius, shadow) + **2 phương án moodboard bằng mô tả chữ** để tôi chọn.

---

## 7. Bảo mật & vận hành
- Security headers qua Caddy/Echo: CSP chặt, HSTS, X-Content-Type-Options, Referrer-Policy, Permissions-Policy.
- Rate limit cho login, contact, checkout. Validate & sanitize mọi input; HTML từ markdown phải qua sanitize.
- Secrets chỉ qua ENV / GitHub Secrets; có `.env.example`, không commit secret.
- Upload: giới hạn kích thước, kiểm tra MIME thật, tên file ngẫu nhiên.
- `/healthz` (liveness), `/readyz` (kiểm tra DB). Graceful shutdown.
- Log có request-id; lỗi 5xx log đầy đủ stack nhưng trả lỗi chung cho client.
- (Tùy chọn) Analytics tôn trọng quyền riêng tư: Umami self-host hoặc Cloudflare Web Analytics. Có hướng dẫn gắn Google Search Console.

---

## 8. Chất lượng code & testing
- Unit test cho `domain` và `app` của mọi module (mock port bằng interface). Ưu tiên test business rule: slug, trạng thái bài viết, state machine đơn hàng, tính tiền.
- Integration test repository bằng testcontainers (Postgres thật).
- Contract: handler phải implement đúng interface sinh từ OpenAPI; CI fail nếu `make gen` tạo ra diff.
- Frontend: type-check, ESLint, Prettier; Playwright e2e cho luồng chính (xem bài, đổi ngôn ngữ, đổi theme, admin đăng bài, Phase 4: đặt hàng).
- Lighthouse CI chạy trên PR cho 3 trang chính, fail nếu dưới ngưỡng.
- Conventional Commits; mỗi Phase nằm trên một branch riêng, merge qua PR.

---

## 9. Lộ trình & tiêu chí nghiệm thu

### Phase 0 — Nền móng
- Monorepo đúng cấu trúc mục 2.4, Makefile, `docker-compose.dev.yml` (hot reload: `air` cho Go, Astro dev server).
- Go: config, logger, DB pool, goose, sqlc, Echo + error mapping, `/healthz`, OpenAPI skeleton + codegen.
- Astro: layout gốc, i18n routing, Tailwind + tokens, dark mode no-FOUC.
- CI: lint + test + build cả 2 phía. Viết `CLAUDE.md` tóm tắt quy ước.
- ✅ `make dev` chạy được toàn bộ stack; CI xanh.

### Phase 1 — Portfolio + nền tảng SEO + Design system
- Chốt design tokens và moodboard với tôi trước.
- Module `portfolio` (API đọc dữ liệu public; seed dữ liệu mẫu song ngữ).
- Trang chủ (chưa cần 3D, dùng poster tĩnh), About/CV, Projects list/detail, Contact (link MXH).
- Helper SEO: meta, hreflang, JSON-LD, sitemap, robots.
- ✅ Lighthouse ≥ 95; validator Rich Results không báo lỗi; HTML có đủ nội dung khi tắt JS.

### Phase 2 — Blog + Admin
- Module `identity` (login + 2FA), `media`, `blog`, `contact`.
- Admin: CRUD đầy đủ như mục 4.2, editor markdown + preview, upload ảnh.
- Public blog: list, filter, search, TOC, bài liên quan, RSS, OG image tự sinh, redirect 301 khi đổi slug.
- ✅ Tôi đăng được một bài song ngữ từ admin → hiện đúng ở `/vi` và `/en`, có trong sitemap và RSS, chia sẻ lên Facebook/LinkedIn hiện đúng card.

### Phase 3 — 3D & đánh bóng
- Cảnh 3D hero (R3F), lazy-load, fallback, reduced-motion.
- View Transitions, micro-interaction, rà soát accessibility.
- ✅ Lighthouse mobile vẫn ≥ 95 khi đã có 3D; FPS ổn định trên mobile tầm trung.

### Phase 4 — Shop (hiện tại CHỈ tạo skeleton)
- **Ngay từ Phase 0**: tạo sẵn thư mục module `catalog`, `order`, `payment`, `shipping` với `domain` (entity, state machine), các interface port, và **không đăng ký route** (feature flag `SHOP_ENABLED=false`).
- Khi tôi yêu cầu: triển khai đầy đủ mục 4.1 (shop), 4.2 (admin shop), 4.3.
- ✅ Đặt hàng COD và VietQR end-to-end; tồn kho đúng khi xác nhận/hủy; email xác nhận gửi đi.

### Phase 5 — Production
- `docker-compose.yml` production + Caddyfile + workflow deploy (GHCR → SSH → compose up → migrate).
- Backup DB tự động, hướng dẫn restore.
- README: chạy local, biến môi trường, deploy, trỏ domain qua Cloudflare, gắn Search Console.
- ✅ Push lên `main` → site tự cập nhật trong vòng < 5 phút, có HTTPS, không downtime đáng kể.

---

## 10. Quy tắc làm việc cho agent
1. Đọc `CLAUDE.md` đầu mỗi phiên; cập nhật nó khi quy ước thay đổi.
2. Làm **đúng Phase hiện tại**; cuối Phase báo cáo: đã làm gì, cách chạy, việc còn lại, rủi ro.
3. Thay đổi API → sửa `openapi.yaml` trước, chạy `make gen`, rồi mới code handler/client.
4. Thay đổi DB → luôn tạo migration mới, không sửa migration đã chạy.
5. Không thêm thư viện mới nếu chưa giải thích lý do + phương án thay thế.
6. Gặp điểm mơ hồ ảnh hưởng kiến trúc → hỏi tôi trước; chi tiết nhỏ → tự quyết định hợp lý và ghi lại trong báo cáo.
7. Code, tên biến, comment bằng **tiếng Anh**; báo cáo cho tôi bằng **tiếng Việt**.
