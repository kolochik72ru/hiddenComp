## Описание

Локальный сервис на Go для проверки доступности интернет-ресурсов. Работает полностью локально, без внешних баз данных. Все задачи и их статусы сохраняются в JSONL-файле `tasks.jsonl`.
Сервис поддерживает синхронную обработку ссылок и генерацию PDF-отчётов по выполненным задачам.

## Структура

- `cmd/server/main.go` — точка входа, запуск HTTP-сервера и graceful shutdown.
- `internal/models/task.go` — структура Task и статусы.
- `internal/storage/storage.go` — JSONL-хранилище с append, load и очисткой.
- `internal/service/service.go` — обработка HTTP-запросов, создание задач, связывание с воркером.
- `internal/worker/worker.go` — синхронная обработка ссылок, управление очередью, Start/Stop.
- `internal/pdf/pdf.go` — генерация PDF-отчётов.

## Запуск

Сборка и запуск:

```bash
go run ./cmd/server
```

Сервер запускается на `localhost:8080`.

## HTTP API

### /check

POST-запрос для проверки ссылок.

**Пример запроса:**

```json
{
  "links": ["google.com", "yandex.ru"]
}
```

**Пример ответа:**

```json
{
  "links": {"google.com":"available", "yandex.ru":"available"},
  "links_num": 1
}
```

### /report

POST-запрос для генерации PDF-отчёта по задачам.

**Пример запроса:**

```json
{
  "links_list": [1, 2]
}
```

**Ответ:** PDF-файл с результатами.

### Админские endpoint'ы

- `/admin/stop` — остановка воркера.
- `/admin/start` — запуск воркера.
- `/admin/cleanup` — очистка JSONL-файла.

### /health

Простейший health check. Возвращает `ok`.

## Особенности

- Graceful shutdown при Ctrl+C: сервер перестаёт принимать новые запросы, воркер завершает активные задачи.
- Все задачи сохраняются в JSONL, можно перезапускать сервис и продолжать работу.
- Синхронная обработка `/check`, чтобы клиент сразу видел результат.
- PDF-отчёты формируются по списку ID задач.

## Тестирование

Простейшие curl-запросы:

```bash
# Проверка ссылок
curl -X POST http://localhost:8080/check \
  -H "Content-Type: application/json" \
  -d '{"links": ["google.com", "yandex.ru"]}'

# Генерация PDF
curl -X POST http://localhost:8080/report \
  -H "Content-Type: application/json" \
  -d '{"links_list": [1]}' --output report.pdf

# Остановка/запуск воркера
curl http://localhost:8080/admin/stop
curl http://localhost:8080/admin/start

# Очистка хранилища
curl http://localhost:8080/admin/cleanup
```

