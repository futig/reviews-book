# Гостевая книга — Yandex Cloud Serverless

Веб-приложение «Гостевая книга»: пользователи оставляют сообщения, все записи хранятся в базе данных. Приложение развёрнуто в Yandex Cloud на serverless-инфраструктуре — плата только за фактические запросы.

**Живой адрес:** https://d5d2td0nq9j3trdsqp9g.xxg4zr82.apigw.yandexcloud.net

---

## Структура репозитория

```
.
├── backend/                    Go-бэкенд
│   ├── main.go                 Точка входа; флаг --init-db для инициализации схемы БД
│   ├── Dockerfile              Multi-stage сборка на alpine
│   └── internal/
│       ├── config/config.go    Загрузка конфигурации из переменных окружения
│       ├── model/message.go    Доменная модель сообщения
│       ├── repository/         Работа с YDB (подключение, CRUD)
│       └── handler/            HTTP-хендлеры (/api/messages, /api/version)
│
├── frontend/                   Статический фронтенд
│   ├── index.html
│   ├── style.css
│   └── app.js                  Vanilla JS; опрашивает API каждые 5 секунд
│
├── infra/
│   └── api-gateway.yaml        OpenAPI 3.0 спецификация Yandex API Gateway
│                               (плейсхолдеры ${CONTAINER_ID}, ${BUCKET_NAME}, ${SA_ID})
│
└── scripts/
    ├── deploy-container.sh     Сборка образа, пуш в Registry, деплой ревизии контейнера
    ├── init-db.sh              Инициализация схемы YDB (запускается один раз)
    └── upload-frontend.sh      Загрузка статики в Object Storage
```

---

## Переменные окружения

Скопируйте `.env.example` в `.env` и заполните значения:

```bash
cp .env.example .env
```

| Переменная | Описание |
|---|---|
| `SA_ID` | ID сервис-аккаунта |
| `REGISTRY_ID` | ID Container Registry |
| `CONTAINER_ID` | ID Serverless Container |
| `BUCKET_NAME` | Имя бакета Object Storage |
| `YDB_ENDPOINT` | Endpoint YDB (`grpcs://ydb.serverless.yandexcloud.net:2135`) |
| `YDB_DATABASE` | Путь к БД (`/ru-central1/<cloud>/<db>`) |
| `VERSION` | Версия деплоя (например, `v1.0.0`) |
| `AWS_ACCESS_KEY_ID` | Статический ключ сервис-аккаунта для Object Storage |
| `AWS_SECRET_ACCESS_KEY` | Секрет статического ключа |

Статический ключ создаётся командой:
```bash
yc iam access-key create --service-account-id $SA_ID
```

---

## Деплой

### Требования

- [`yc` CLI](https://yandex.cloud/ru/docs/cli/quickstart) — установлен и авторизован
- Docker — установлен и авторизован в Registry
- AWS CLI — для загрузки статики в Object Storage

### Первоначальная настройка инструментов

**1. Авторизация yc CLI**

```bash
yc init
```

Команда откроет браузер для входа через Яндекс ID, затем предложит выбрать облако и папку. После этого `yc iam create-token` будет генерировать IAM-токены автоматически — именно он используется в `init-db.sh` для доступа к YDB.

**2. Авторизация Docker в Yandex Container Registry**

```bash
yc container registry configure-docker
```

Настраивает Docker credential helper — после этого `docker push cr.yandex/...` работает без явного `docker login`.

**3. Настройка AWS CLI для Object Storage**

```bash
aws configure set default.region ru-central1
```

`AWS_ACCESS_KEY_ID` и `AWS_SECRET_ACCESS_KEY` скрипт берёт из переменных окружения через `source .env`, отдельно настраивать не нужно.

### Первый деплой (один раз)

```bash
source .env

# 1. Создать таблицу в YDB
scripts/init-db.sh

# 2. Собрать и задеплоить бэкенд
scripts/deploy-container.sh

# 3. Загрузить фронтенд
scripts/upload-frontend.sh
```

### Обновление бэкенда

```bash
source .env
VERSION=v1.1.0 scripts/deploy-container.sh
```

### Обновление фронтенда

```bash
source .env
scripts/upload-frontend.sh
```

---

## Локальный запуск

Для локальной разработки нужны `YDB_ENDPOINT`, `YDB_DATABASE` и IAM-токен.

```bash
source .env
export YDB_ACCESS_TOKEN_CREDENTIALS=$(yc iam create-token)

cd backend
go run . 
# Сервер запустится на :8080

# Инициализация схемы (если ещё не делали):
go run . --init-db
```

Фронтенд — статические файлы, открываются напрямую в браузере или через любой статический сервер:
```bash
cd frontend && python3 -m http.server 3000
```

> При локальном запуске запросы к `/api/*` из браузера нужно направить на `localhost:8080` — замените `fetch("/api/...")` на `fetch("http://localhost:8080/api/...")` в `app.js`.

---

## API бэкенда

| Метод | Путь | Описание |
|---|---|---|
| `GET` | `/api/messages` | Список всех сообщений (последние 100, по убыванию даты) |
| `POST` | `/api/messages` | Добавить сообщение `{"author": "...", "message": "..."}` |
| `GET` | `/api/version` | Версия и ID реплики `{"version": "...", "replica_id": "..."}` |
