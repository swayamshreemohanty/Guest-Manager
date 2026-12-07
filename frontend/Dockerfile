# syntax=docker/dockerfile:1

# BASE_PATH: URL prefix the app is served under, e.g. /guest_manager (empty = site root).
ARG BASE_PATH=""
ARG BRAND_TITLE=""

# ---- build ----
FROM node:20-alpine AS build
ARG BASE_PATH
ARG BRAND_TITLE
WORKDIR /app
COPY package.json package-lock.json* ./
RUN if [ -f package-lock.json ]; then npm ci; else npm install; fi
COPY . .
RUN VITE_BASE_PATH="$BASE_PATH" VITE_BRAND_TITLE="$BRAND_TITLE" npm run build

# ---- serve ----
FROM nginx:1.27-alpine
ARG BASE_PATH
COPY nginx.conf /tmp/nginx.conf.in
# With a prefix, "/" and "/prefix" redirect to "/prefix/"; at the root nothing is added.
RUN if [ -n "$BASE_PATH" ]; then \
      REDIRECT="\n    location = / { return 302 $BASE_PATH/; }\n    location = $BASE_PATH { return 301 $BASE_PATH/; }\n"; \
    else REDIRECT=""; fi; \
    sed -e "s#__BASE__#$BASE_PATH#g" -e "s#__ROOT_REDIRECT__#$REDIRECT#" /tmp/nginx.conf.in > /etc/nginx/conf.d/default.conf
COPY --from=build /app/dist /usr/share/nginx/html$BASE_PATH
EXPOSE 80
HEALTHCHECK --interval=30s --timeout=3s CMD wget -qO- http://127.0.0.1/ >/dev/null || exit 1
CMD ["nginx", "-g", "daemon off;"]
