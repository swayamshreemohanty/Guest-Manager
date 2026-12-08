# syntax=docker/dockerfile:1

# The app is built once with a placeholder base path. BASE_PATH and BRAND_TITLE
# are read when the container starts (docker/40-guest-manager.sh), so the same
# image works for every install.

# ---- build ---- (static files: built once on the build machine's platform)
FROM --platform=$BUILDPLATFORM node:20-alpine AS build
WORKDIR /app
COPY package.json package-lock.json* ./
RUN if [ -f package-lock.json ]; then npm ci; else npm install; fi
COPY . .
RUN VITE_BASE_PATH=__GM_BASE__ npm run build

# ---- serve ----
FROM nginx:1.27-alpine
ARG VERSION=dev
ENV APP_VERSION=$VERSION BASE_PATH="" BRAND_TITLE=""
COPY docker/nginx.conf.in /opt/guest-manager/nginx.conf.in
COPY docker/40-guest-manager.sh /docker-entrypoint.d/40-guest-manager.sh
COPY --from=build /app/dist /opt/guest-manager/dist
EXPOSE 80
HEALTHCHECK --interval=30s --timeout=3s CMD wget -qO- http://127.0.0.1/ >/dev/null || exit 1
