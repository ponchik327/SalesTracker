# SalesTracker

HTTP сервис для учёта доходов и расходов с CRUD и аналитикой по периоду.

## Quick start

Требуется Docker и make.

```bash
cp .env.example .env
make up
```

Сервис будет доступен на `http://localhost:8080`. Веб-интерфейс открывается по корневому пути.

Полезные команды:

```bash
make install           # поставить golangci-lint и mockery в ./bin
make lint              # запустить линтер
make test-unit         # юнит тесты
make test-integration  # интеграционные тесты (поднимают postgres в testcontainers)
make mocks             # перегенерировать моки
make logs              # логи сервиса
make down              # остановить контейнеры
make down-volumes      # остановить контейнеры и удалить тома
```

## Конфигурация

Настройки разделены на два файла.

`config.yaml` — параметры работы сервиса, лежит в репозитории.

| Ключ | Значение по умолчанию | Описание |
|---|---|---|
| `app.name` | `salestracker` | имя сервиса в логах |
| `app.env` | `dev` | окружение в логах |
| `http.addr` | `:8080` | адрес HTTP сервера |
| `http.read_timeout` | `5s` | таймаут на чтение запроса |
| `http.read_header_timeout` | `3s` | таймаут на чтение заголовков |
| `http.write_timeout` | `10s` | таймаут на запись ответа |
| `http.idle_timeout` | `60s` | таймаут простоя соединения |
| `http.shutdown_timeout` | `15s` | время на graceful shutdown |
| `logger.level` | `info` | уровень логов: debug, info, warn, error |
| `postgres.max_pool_size` | `20` | размер пула соединений |
| `postgres.max_conn_attempts` | `10` | число попыток подключения при старте |
| `postgres.base_retry_delay` | `100ms` | базовая задержка между попытками |
| `postgres.max_retry_delay` | `5s` | максимальная задержка между попытками |
| `migrations.path` | `file://migrations` | путь к каталогу миграций |

`.env` — секреты и реквизиты подключения, в репозиторий не попадает. Шаблон лежит в `.env.example`.

| Переменная | Описание |
|---|---|
| `POSTGRES_HOST` | хост базы |
| `POSTGRES_PORT` | порт базы |
| `POSTGRES_USER` | пользователь базы |
| `POSTGRES_PASSWORD` | пароль пользователя |
| `POSTGRES_DB` | имя базы |

Значения из `.env` подхватываются как переменные окружения и имеют приоритет над `config.yaml`.

## API

Все запросы и ответы — JSON, кроме `/items/export.csv`.

### Записи

`POST /items/` — создать запись.

```json
{
  "type": "income",
  "amount": 150.50,
  "category": "salary",
  "date": "2025-05-01T00:00:00Z",
  "description": "may"
}
```

Поля: `type` — `income` или `expense`; `amount` — число больше нуля; `category` — непустая строка; `date` — RFC 3339; `description` — опционально.

Ответ: созданная запись с `id`, `created_at`, `updated_at`. Код `201`.

`GET /items/?from=&to=&type=&category=&limit=&offset=` — список записей.

Все параметры опциональны. `from` и `to` принимают `YYYY-MM-DD` или RFC 3339. `limit` и `offset` — целые числа. Записи отсортированы по дате убывания.

`GET /items/{id}` — получить запись по id. Код `404` если нет.

`PUT /items/{id}` — обновить запись. Тело такое же как у `POST`. Код `404` если нет.

`DELETE /items/{id}` — удалить запись. Код `204` при успехе, `404` если нет.

`GET /items/export.csv?...` — выгрузить отфильтрованные записи в CSV. Параметры те же что и у `GET /items/`, без пагинации.

### Аналитика

`GET /analytics?from=&to=&type=&category=` — агрегаты по amount за период.

Ответ:

```json
{
  "count": 4,
  "sum": 350,
  "avg": 87.5,
  "median": 65,
  "p90": 164
}
```

### Служебные

`GET /health` — статус сервиса. Возвращает `{"status":"ok"}`.

### Коды ошибок

| Код | Когда |
|---|---|
| `400` | невалидное тело запроса, неверные параметры фильтра, не прошла валидация полей |
| `404` | запись не найдена |
| `500` | внутренняя ошибка сервиса |
