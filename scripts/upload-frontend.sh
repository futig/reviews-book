#!/usr/bin/env bash
# Загружает статический фронтенд в Yandex Object Storage.
# Использует AWS CLI (совместим с S3 API Yandex Cloud).
#
# Требования:
#   - aws CLI (pip install awscli  ИЛИ  brew install awscli)
#   - Переменные AWS_ACCESS_KEY_ID и AWS_SECRET_ACCESS_KEY
#     (статический ключ доступа сервис-аккаунта Yandex Cloud)
#   - BUCKET_NAME — имя публичного бакета Object Storage

set -euo pipefail

BUCKET_NAME="${BUCKET_NAME:?Set BUCKET_NAME}"
ENDPOINT_URL="https://storage.yandexcloud.net"
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
FRONTEND_DIR="${SCRIPT_DIR}/../frontend"

echo "==> Uploading frontend to s3://${BUCKET_NAME}"

aws s3 sync "${FRONTEND_DIR}/" "s3://${BUCKET_NAME}/" \
  --endpoint-url "${ENDPOINT_URL}" \
  --content-type "text/html" \
  --exclude "*" \
  --include "*.html"

aws s3 sync "${FRONTEND_DIR}/" "s3://${BUCKET_NAME}/" \
  --endpoint-url "${ENDPOINT_URL}" \
  --content-type "text/css" \
  --exclude "*" \
  --include "*.css"

aws s3 sync "${FRONTEND_DIR}/" "s3://${BUCKET_NAME}/" \
  --endpoint-url "${ENDPOINT_URL}" \
  --content-type "application/javascript" \
  --exclude "*" \
  --include "*.js"

echo "==> Frontend uploaded successfully"
echo "    Bucket URL: https://storage.yandexcloud.net/${BUCKET_NAME}/"
