# syntax=docker/dockerfile:1

# The Node.js and pnpm versions this package pins. When .nvmrc changes, change
# the version below too: ../scripts/web-container.sh refuses another one.
FROM node:26.15.1-slim AS base
COPY package.json /tmp/web/
RUN npm install --global "pnpm@$(node -p 'require("/tmp/web/package.json").engines.pnpm')"

# Development: the sources and the start script are mounted by ../compose.yaml.
FROM base AS dev
ENV HOME=/home/node
CMD ["sh", "/app/scripts/web-container.sh"]

FROM base AS build
WORKDIR /src
COPY . .
RUN --mount=type=cache,target=/pnpm-store \
    pnpm_config_store_dir=/pnpm-store pnpm install --frozen-lockfile
# The static files keep the API address they are built with.
ARG NUXT_PUBLIC_API_BASE_URL=http://localhost:8000
RUN NUXT_PUBLIC_API_BASE_URL="$NUXT_PUBLIC_API_BASE_URL" \
    pnpm_config_verify_deps_before_run=error pnpm build

# Production: the static files on nginx, as a non-root user. It stays last, so
# a build without a target makes it.
FROM nginxinc/nginx-unprivileged:1.30-alpine AS production
COPY nginx.conf /etc/nginx/conf.d/default.conf
COPY --from=build /src/.output/public /usr/share/nginx/html
EXPOSE 8080
