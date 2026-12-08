#!/bin/sh
# Runs before nginx starts (the nginx image runs /docker-entrypoint.d/*.sh).
# Applies the runtime settings, so one prebuilt image serves any install:
#   BASE_PATH    URL prefix, e.g. /guest_manager (empty = site root)
#   BRAND_TITLE  product title shown in the app (empty = "Guest Manager")
# The pristine build in /opt/guest-manager/dist uses the placeholder base
# /__GM_BASE__; it is copied and rewritten on every start, so a changed
# BASE_PATH only needs a container restart.
set -eu

SRC=/opt/guest-manager/dist
PLACEHOLDER=/__GM_BASE__

base=$(printf '%s' "${BASE_PATH:-}" | sed -e 's#^/*##' -e 's#/*$##')
case "$base" in none|NONE) base="" ;; esac
if [ -n "$base" ]; then
  if ! printf '%s' "$base" | grep -Eq '^[A-Za-z0-9._~-]+(/[A-Za-z0-9._~-]+)*$'; then
    echo "guest-manager: invalid BASE_PATH '${BASE_PATH}' (use letters, digits and . _ ~ - separated by /)" >&2
    exit 1
  fi
  base="/$base"
fi

root=/usr/share/nginx/html
rm -rf "$root"
mkdir -p "$root$base"
cp -R "$SRC/." "$root$base/"
# Text files that can carry the placeholder: index.html and the built JS/CSS.
find "$root$base" -type f \( -name '*.html' -o -name '*.js' -o -name '*.css' \) \
  -exec grep -l "$PLACEHOLDER" {} + 2>/dev/null | while read -r f; do
    sed -i "s#$PLACEHOLDER#$base#g" "$f"
  done

# Brand title as a JS string: escape \ and ", turn < into <, drop line breaks.
title=$(printf '%s' "${BRAND_TITLE:-}" | tr -d '\r\n' \
  | sed -e 's/\\/\\\\/g' -e 's/"/\\"/g' -e 's/</\\u003c/g')
printf 'window.__GM_CONFIG__ = { "brandTitle": "%s" }\n' "$title" > "$root$base/config.js"

# With a prefix, "/" and "/prefix" redirect to "/prefix/"; at the root nothing is added.
if [ -n "$base" ]; then
  redirect="    location = / { return 302 $base/; }\n    location = $base { return 301 $base/; }\n"
else
  redirect=""
fi
sed -e "s#__BASE__#$base#g" -e "s#__ROOT_REDIRECT__#$redirect#" \
  /opt/guest-manager/nginx.conf.in > /etc/nginx/conf.d/default.conf

echo "guest-manager: web ${APP_VERSION:-dev} serving at '${base:-/}'"
