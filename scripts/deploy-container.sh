#!/usr/bin/env bash
# Сборка Docker-образа бэкенда, публикация в Yandex Container Registry
# и создание новой ревизии Serverless Container.
#
# Требования:
#   - docker (авторизован в cr.yandex: docker login cr.yandex)
#   - yc CLI (авторизован: yc init)
#   - Переменные окружения (см. ниже) или передать как аргументы

set -euo pipefail

# ── Настройки ──────────────────────────────────────────────────────────────
REGISTRY_ID="${REGISTRY_ID:?Set REGISTRY_ID (Yandex Container Registry ID)}"
CONTAINER_ID="${CONTAINER_ID:?Set CONTAINER_ID (Serverless Container ID)}"
SA_ID="${SA_ID:?Set SA_ID (service account ID)}"
YDB_ENDPOINT="${YDB_ENDPOINT:?Set YDB_ENDPOINT (e.g. grpcs://ydb.serverless.yandexcloud.net:2135)}"
YDB_DATABASE="${YDB_DATABASE:?Set YDB_DATABASE (e.g. /ru-central1/<folder>/<db>)}"
VERSION="${VERSION:-v1.0.0}"
IMAGE="cr.yandex/${REGISTRY_ID}/guestbook-backend:${VERSION}"
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
BACKEND_DIR="${SCRIPT_DIR}/../backend"
# ───────────────────────────────────────────────────────────────────────────

echo "==> Building Docker image: ${IMAGE}"
docker build -t "${IMAGE}" "${BACKEND_DIR}"

echo "==> Pushing image to Yandex Container Registry"
docker push "${IMAGE}"

echo "==> Deploying new container revision"
yc serverless container revision deploy \
  --container-id "${CONTAINER_ID}" \
  --image "${IMAGE}" \
  --service-account-id "${SA_ID}" \
  --memory 256MB \
  --cores 1 \
  --concurrency 16 \
  --execution-timeout 30s \
  --environment "YDB_ENDPOINT=${YDB_ENDPOINT},YDB_DATABASE=${YDB_DATABASE},APP_VERSION=${VERSION}"

echo "==> Done. Container URL:"
yc serverless container get --id "${CONTAINER_ID}" --format json \
  | python3 -c "import sys,json; print(json.load(sys.stdin)['url'])"
