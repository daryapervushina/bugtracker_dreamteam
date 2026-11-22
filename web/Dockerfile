FROM oven/bun:1.4.2 AS development
WORKDIR /app/web
RUN mkdir -p /app/infra/configs && chown -R bun:bun /app
USER bun
COPY --chown=bun:bun web/package.json web/bun.lock ./
RUN bun install --frozen-lockfile
COPY --chown=bun:bun web/ .
COPY --chown=bun:bun infra/configs/web.dev.yaml /app/infra/configs/web.yaml
EXPOSE 3000
CMD ["bun", "run", "dev"]

FROM oven/bun:1.4.2-alpine AS build
WORKDIR /app/web
COPY web/package.json web/bun.lock ./
RUN bun install --frozen-lockfile
COPY web/ .
COPY infra/configs/web.yaml /app/infra/configs/web.yaml
RUN bun run build

FROM oven/bun:1.4.2-alpine AS production
WORKDIR /app/web
COPY web/package.json web/bun.lock ./
RUN bun install --production --frozen-lockfile
COPY --from=build --chown=bun:bun /app/web/.next ./.next
COPY --from=build /app/web/public ./public
COPY --from=build /app/web/next.config.mjs ./next.config.mjs
COPY infra/configs/web.yaml /app/infra/configs/web.yaml
USER bun
EXPOSE 3000
CMD ["bun", "run", "start"]
