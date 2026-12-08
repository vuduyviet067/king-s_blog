# syntax=docker/dockerfile:1

ARG NODE_VERSION=24

# ---- base: pnpm --------------------------------------------------------------
FROM node:${NODE_VERSION}-alpine AS base
RUN npm install -g pnpm@12.26.0
WORKDIR /app
ENV ASTRO_TELEMETRY_DISABLED=1

# ---- deps: full install (dev + build) ----------------------------------------
FROM base AS deps
COPY package.json pnpm-lock.yaml ./
RUN --mount=type=cache,target=/root/.local/share/pnpm/store pnpm install --frozen-lockfile

# ---- dev: astro dev server (source is bind-mounted) --------------------------
FROM deps AS dev
EXPOSE 4321
CMD ["pnpm", "dev", "--host", "0.0.0.0"]

# ---- build -------------------------------------------------------------------
FROM deps AS build
COPY . .
RUN pnpm build

# ---- prod-deps: runtime dependencies only ------------------------------------
# `astro` and `@astrojs/node` are build-time devDependencies: the standalone
# adapter bundles the server runtime into dist/server.
FROM base AS prod-deps
COPY package.json pnpm-lock.yaml ./
RUN --mount=type=cache,target=/root/.local/share/pnpm/store pnpm install --frozen-lockfile --prod

# ---- runtime: node + dist + prod deps, no pnpm/npm cache, non-root -----------
FROM node:${NODE_VERSION}-alpine AS runtime
WORKDIR /app
ENV NODE_ENV=production HOST=0.0.0.0 PORT=4321 ASTRO_TELEMETRY_DISABLED=1
COPY --from=prod-deps --chown=node:node /app/node_modules ./node_modules
COPY --from=build --chown=node:node /app/dist ./dist
COPY --chown=node:node package.json ./
USER node
EXPOSE 4321
HEALTHCHECK --interval=15s --timeout=5s --start-period=10s --retries=3 \
  CMD wget -q -O /dev/null http://127.0.0.1:4321/vi || exit 1
CMD ["node", "./dist/server/entry.mjs"]
