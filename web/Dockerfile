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
# nginx replaces this placeholder with the setting of the container.
RUN NUXT_PUBLIC_API_BASE_URL=__API_BASE_URL__ \
    pnpm_config_verify_deps_before_run=error pnpm build

# Production: the static files on nginx, as a non-root user. It stays last, so
# a build without a target makes it.
FROM nginxinc/nginx-unprivileged:1.30.6-alpine AS production
# Settings of the container. An empty address means that the browser finds the
# API at the address of the application, where nginx forwards /api to API_UPSTREAM.
# TRUSTED_PROXIES lists the proxies in front of this container, none by default.
ENV API_UPSTREAM=api:8000 \
    NUXT_PUBLIC_API_BASE_URL= \
    TRUSTED_PROXIES=
# How the base image fills in the template: with its DNS servers, the lists from
# trusted-proxies.envsh, and nothing else from the environment, so that nginx
# keeps its own variables.
ENV NGINX_ENTRYPOINT_LOCAL_RESOLVERS=1 \
    NGINX_ENVSUBST_FILTER="^(API_UPSTREAM|NUXT_PUBLIC_API_BASE_URL|NGINX_LOCAL_RESOLVERS|TRUSTED_PROXY_DIRECTIVES|TRUSTED_PROXY_GEO_ENTRIES)$"
COPY scripts/check-image-settings.sh /docker-entrypoint.d/05-check-image-settings.sh
COPY scripts/trusted-proxies.envsh /docker-entrypoint.d/06-trusted-proxies.envsh
COPY nginx.conf.template /etc/nginx/templates/default.conf.template
COPY --from=build /src/.output/public /usr/share/nginx/html
EXPOSE 8080
