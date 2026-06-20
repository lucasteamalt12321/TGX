# Tech Context — TGX

## Стек технологий

| Компонент | Технология |
|-----------|-----------|
| Язык | Go |
| Telegram API | TDLib |
| База данных | SQLite |
| Конфигурация | YAML |
| TUI | Bubble Tea |
| Тестирование | Go test |
| Сборка | go build |

## Требования к окружению

- Go 1.21+
- CGO (для SQLite)
- TDLib (билдинг или системная установка)

## Зависимости

- `github.com/mattn/go-sqlite3` — SQLite driver
- `github.com/charmbracelet/bubbletea` — TUI фреймворк
- `gopkg.in/yaml.v3` — YAML парсер

## CI/CD

- TBD

## Структура проекта

```
tgx/
├── cmd/tgx/          # Точка входа CLI
├── internal/
│   ├── auth/
│   ├── telegram/
│   ├── chats/
│   ├── messages/
│   ├── media/
│   ├── cache/
│   └── connection/
├── mcp/              # MCP Server
├── tui/              # TUI клиент
├── docs/
└── tests/
```
