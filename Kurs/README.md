# Kurs Backend (Go)

Небольшой REST API на Go:

- `POST /messages` — сохранить сообщение в файл (`data/messages.jsonl`)
- `GET /messages` — получить список сообщений
- Логи: stdout и файл `logs/app.log`
- UI: сервер сам рендерит HTML на `/` (без JS)

## Запуск

```bash
go mod tidy
go run ./cmd/server
```

По умолчанию сервер стартует на `:8080`.

UI открывается на `http://localhost:8080/` (файл `web/index.html`).
UI открывается на `http://localhost:8080/` (рендерится сервером).

## Примеры

```bash
curl -X POST http://localhost:8080/messages ^
  -H "Content-Type: application/json" ^
  -d "{\"text\":\"hello\"}"
```

```bash
curl http://localhost:8080/messages
```

