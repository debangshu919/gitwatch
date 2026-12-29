#!/bin/sh
set -eu

: "${POLLER_DB_PASSWORD:?POLLER_DB_PASSWORD is required}"
: "${NOTIFIER_DB_PASSWORD:?NOTIFIER_DB_PASSWORD is required}"
: "${API_DB_PASSWORD:?API_DB_PASSWORD is required}"
: "${AUTH_DB_PASSWORD:?AUTH_DB_PASSWORD is required}"

psql -v ON_ERROR_STOP=1 \
  --username "$POSTGRES_USER" \
  --dbname "$POSTGRES_DB" \
  -v poller_pw="$POLLER_DB_PASSWORD" \
  -v notifier_pw="$NOTIFIER_DB_PASSWORD" \
  -v api_pw="$API_DB_PASSWORD" \
  -v auth_pw="$AUTH_DB_PASSWORD" <<'EOSQL'
CREATE ROLE poller_svc LOGIN PASSWORD :'poller_pw';
CREATE ROLE notifier_svc LOGIN PASSWORD :'notifier_pw';
CREATE ROLE api_svc LOGIN PASSWORD :'api_pw';
CREATE ROLE auth_svc LOGIN PASSWORD :'auth_pw';

GRANT CONNECT ON DATABASE gitwatch TO poller_svc, notifier_svc, api_svc, auth_svc;
GRANT USAGE ON SCHEMA public TO poller_svc, notifier_svc, api_svc, auth_svc;

ALTER DEFAULT PRIVILEGES IN SCHEMA public
  GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO api_svc, poller_svc, notifier_svc;
ALTER DEFAULT PRIVILEGES IN SCHEMA public
  GRANT USAGE, SELECT ON SEQUENCES TO api_svc, poller_svc, notifier_svc;
EOSQL
