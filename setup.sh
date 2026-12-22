#!/bin/sh
set -eu
cd "$(dirname "$0")"
if [ ! -f .env ]; then
  umask 077
  printf 'DB_PASSWORD=%s\nDEMO_PASSWORD=%s\n' "$(openssl rand -hex 24)" "$(openssl rand -hex 12)" > .env
fi
docker compose up --build -d
printf 'Admin: http://localhost:3000\nAPI: http://localhost:8080\nLogin: admin@example.test\n'
grep '^DEMO_PASSWORD=' .env
