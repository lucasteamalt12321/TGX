# System Patterns — TGX

## Архитектура

```
Telegram → TDLib → TGX Core → CLI / TUI / MCP
```

## Модули ядра (TGX Core)

| Модуль | Назначение |
|--------|-----------|
| auth | Авторизация и управление сессиями |
| telegram | Обёртка над TDLib |
| chats | Управление чатами |
| messages | Чтение и отправка сообщений |
| media | Работа с медиафайлами |
| search | Поиск сообщений |
| cache | Кэширование в SQLite |
| settings | Настройки приложения |
| connection | Управление подключением |
| events | Система событий |

## Паттерны

- **API First** — все действия доступны программно
- **Terminal First** — главный интерфейс — терминал
- **Automation First** — любую операцию можно вызвать из скрипта
- **AI Friendly** — структурированные данные, без парсинга текста

## Точки входа

- `cmd/tgx/main.go` — CLI
- `tui/` — TUI (Bubble Tea)
- `mcp/` — MCP Server
