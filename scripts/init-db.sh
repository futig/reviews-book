#!/usr/bin/env bash
# Инициализация схемы YDB: запускает бэкенд с флагом --init-db.
# Можно запустить локально (если установлен Go) или через Docker.
#
# Требования:
#   - go >= 1.22  ИЛИ  docker
#   - Переменные YDB_ENDPOINT и YDB_DATABASE должны быть заданы
#   - Доступ к YDB: токен в YDB_ACCESS_TOKEN_CREDENTIALS или через yc iam token

set -euo pipefail

YDB_ENDPOINT="${YDB_ENDPOINT:?Set YDB_ENDPOINT}"
YDB_DATABASE="${YDB_DATABASE:?Set YDB_DATABASE}"
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
BACKEND_DIR="${SCRIPT_DIR}/../backend"

# Если не задан токен — получить через yc CLI
if [[ -z "${YDB_ACCESS_TOKEN_CREDENTIALS:-}" ]]; then
  echo "==> Getting IAM token via yc CLI"
  export YDB_ACCESS_TOKEN_CREDENTIALS="$(yc iam create-token)"
fi

if command -v go &>/dev/null; then
  echo "==> Running schema init via Go"
  (cd "${BACKEND_DIR}" && \
    YDB_ENDPOINT="${YDB_ENDPOINT}" \
    YDB_DATABASE="${YDB_DATABASE}" \
    go run . --init-db)
else
  REGISTRY_ID="${REGISTRY_ID:?Set REGISTRY_ID or install Go}"
  VERSION="${VERSION:-v1.0.0}"
  IMAGE="cr.yandex/${REGISTRY_ID}/guestbook-backend:${VERSION}"
  echo "==> Running schema init via Docker image ${IMAGE}"
  docker run --rm \
    -e YDB_ENDPOINT="${YDB_ENDPOINT}" \
    -e YDB_DATABASE="${YDB_DATABASE}" \
    -e YDB_ACCESS_TOKEN_CREDENTIALS="${YDB_ACCESS_TOKEN_CREDENTIALS}" \
    "${IMAGE}" --init-db
fi

echo "==> Schema initialized successfully"
