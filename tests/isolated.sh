#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
deploy/db.sh exec -T mysql sh -c 'MYSQL_PWD="$MYSQL_ROOT_PASSWORD" mysql -uroot' <<'SQL'
DROP DATABASE IF EXISTS orihub_test;
CREATE DATABASE orihub_test CHARACTER SET utf8mb4;
GRANT ALL ON orihub_test.* TO 'orihub'@'%';
SQL
deploy/db.sh exec -T redis redis-cli -n 2 FLUSHDB >/dev/null
