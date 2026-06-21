# System Patterns — TGX

## Архитектура

```
User/Script/AI-Agent
       │
       ▼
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
Telegram API (MTProto)
```

## Модули ядра (TGX Core)

| Модуль | Назначение |
|--------|-----------|
| telegram | Клиент и интерфейс |
| auth | Авторизация и управление сессиями |
| chats | Управление чатами |
| messages | Чтение и отправка сообщений |
| media | Работа с медиафайлами |
| search | Поиск сообщений |
| cache | Кэширование в SQLite |
| settings | Настройки приложения |
| automation | Автоматизация (wait/ask/assert) |

## Паттерны

- **API First** — все действия доступны программно
- **Terminal First** — главный интерфейс — терминал
- **Automation First** — любую операцию можно вызвать из скрипта
- **AI Friendly** — структурированные данные, без парсинга текста

## Точки входа

- `cmd/tgx/main.go` — CLI
- `tui/` — TUI (Bubble Tea)
- `mcp/` — MCP JSON API Server

## Зависимости

- `github.com/charmbracelet/bubbletea` — TUI фреймворк
- `github.com/mattn/go-sqlite3` — SQLite driver
- `gopkg.in/yaml.v3` — YAML парсер
