# Tech Context — TGX

## Стек технологий

| Компонент | Технология |
|-----------|-----------|
| Язык | Go 1.24.4 |
| Telegram API | Mock (MTProto planned) |
| База данных | SQLite |
| Конфигурация | YAML |
| TUI | Bubble Tea |
| MCP | HTTP JSON API |
| Тестирование | Go test |
| Сборка | go build |

## Требования к окружению

- Go 1.24+
- CGO (для SQLite)

## Зависимости

- `github.com/charmbracelet/bubbletea` — TUI фреймворк
- `github.com/mattn/go-sqlite3` — SQLite driver
- `gopkg.in/yaml.v3` — YAML парсер

## CI/CD

- TBD

## Структура проекта

```
TGX/
├── cmd/tgx/          # Точка входа CLI
├── internal/
│   ├── auth/
│   ├── telegram/
│   ├── chats/
│   ├── messages/
│   ├── media/
│   ├── search/
│   ├── cache/
│   ├── config/
│   └── automation/
├── mcp/              # MCP JSON API Server
├── tui/              # TUI клиент
├── docs/
├── memory_bank/
└── tests/
```
