#!/bin/sh
set -eu

if [ -z "${APP_KEY:-}" ]; then
	APP_KEY="base64:$(head -c 32 /dev/urandom | base64 | tr -d '\n')"
	export APP_KEY
fi

./greta migrate --force

if [ "${SEED_ON_START:-true}" = "true" ]; then
	if ! psql "$DATABASE_URL" -tAc "select 1 from users limit 1" 2>/dev/null | grep -q 1; then
		./greta db:seed
	fi
fi

exec ./greta serve --host=0.0.0.0 --port=8000
