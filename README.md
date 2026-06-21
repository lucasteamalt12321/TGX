# TGX — Telegram Gateway eXtended

Terminal-first Telegram client и шлюз автоматизации.

```
Telegram → API → Automation → AI Agents
```

## Возможности

- CLI/TUI клиент Telegram
- Тестирование Telegram-ботов (ask/assert/last)
- MCP JSON API для ИИ-агентов
- Поиск сообщений
- Загрузка медиа
- Кэширование (SQLite)
- Режимы: mock / bot API

## Установка

```bash
git clone https://github.com/lucasteamalt12321/TGX.git
cd TGX
go build -o tgx ./cmd/tgx
```

## Быстрый старт

```bash
# Показать версию
tgx version

# Подключиться (mock или bot)
tgx connect

# Список чатов
tgx chats
tgx chats --json

# Сообщения
tgx messages CHAT_ID

# Отправить
tgx send CHAT_ID "Привет"
```

## Все команды

### Основные

| Команда | Описание |
|---------|----------|
| `tgx version` | Версия |
| `tgx login +PHONE` | Вход (mock) |
| `tgx logout` | Выход |
| `tgx me` | Текущий пользователь |
| `tgx connect` | Тест подключения |

### Чаты и сообщения

| Команда | Описание |
|---------|----------|
| `tgx chats` | Список чатов |
| `tgx messages CHAT_ID` | Сообщения чата |
| `tgx send CHAT_ID "text"` | Отправить сообщение |

### Автоматизация (тестирование ботов)

| Команда | Описание |
|---------|----------|
| `tgx wait CHAT_ID --timeout 30` | Ожидание сообщения |
| `tgx ask CHAT_ID "/start"` | Отправить + ждать ответ |
| `tgx assert CHAT_ID --contains "text"` | Проверить ответ |
| `tgx last CHAT_ID --limit 5` | Последние сообщения |

### Поиск и медиа

| Команда | Описание |
|---------|----------|
| `tgx search "query" --chat CHAT_ID` | Поиск сообщений |
| `tgx download URL --output file` | Загрузка файла |

### Сервер

| Команда | Описание |
|---------|----------|
| `tgx serve --addr :8080` | MCP JSON API сервер |
| `tgx ui` | TUI интерфейс |

### Флаги

| Флаг | Описание |
|------|----------|
| `--json` | JSON-вывод |
| `--timeout N` | Таймаут (сек) |
| `--limit N` | Количество сообщений |
| `--contains TEXT` | Текст для поиска |

## Конфигурация

`~/.tgx/config.yaml`:

```yaml
mode: normal

cache:
  enabled: true
  path: ~/.tgx/cache.db

notifications:
  enabled: true

connection:
  mode: normal
  api_id: 0
  api_hash: ""
  bot_token: ""    # Bot API токен
  endpoints: []
```

## MCP API

HTTP JSON API для ИИ-агентов:

| Эндпоинт | Метод | Описание |
|-----------|-------|----------|
| `/api/health` | GET | Статус |
| `/api/chats` | GET | Чаты |
| `/api/messages?chat_id=N` | GET | Сообщения |
| `/api/send` | POST | Отправить |
| `/api/wait?chat_id=N` | GET | Ожидание |
| `/api/ask` | POST | Отправить + ждать |
| `/api/assert` | GET | Проверка |
| `/api/last?chat_id=N` | GET | Последние |

## Архитектура

```
TGX CLI/TUI
    │
    ▼
TGX Core
    │
┌───┼───┐
▼   ▼   ▼
Auth Chat Msg
    │   │   │
    ▼   ▼   ▼
Telegram API
```

### Модули

| Модуль | Назначение |
|--------|-----------|
| `internal/telegram` | Клиент (mock + Bot API) |
| `internal/automation` | wait/ask/assert/last |
| `internal/chats` | Управление чатами |
| `internal/messages` | Чтение/отправка |
| `internal/media` | Загрузка файлов |
| `internal/search` | Поиск сообщений |
| `internal/cache` | SQLite кэширование |
| `internal/config` | YAML конфигурация |
| `mcp` | HTTP JSON API сервер |
| `tui` | TUI (Bubble Tea) |

## Разработка

```bash
# Тесты
go test ./...

# Сборка
make build

# Запуск
./bin/tgx version
```

## Roadmap

- [x] Phase 1: Core CLI
- [x] Phase 2: Automation (wait/ask/assert/last)
- [x] Phase 3: MCP Server
- [x] Phase 4: TUI Client
- [x] Phase 5: Media + Search
- [ ] Phase 6: MTProto клиент (gotd/td)
- [ ] Phase 7: Push-уведомления

## Лицензия

MIT
