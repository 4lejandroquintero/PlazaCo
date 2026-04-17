#!/usr/bin/env bash
set -euo pipefail

psql -v ON_ERROR_STOP=1 --username "$POSTGRES_USER" --dbname "$POSTGRES_DB" <<-EOSQL
	CREATE DATABASE catalog_db;
	CREATE DATABASE users_db;
	CREATE DATABASE orders_db;
EOSQL
