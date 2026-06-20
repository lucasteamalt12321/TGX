# Project Brief — TGX

## Название

TGX (Telegram Gateway eXtended)

## Описание

Terminal-first Telegram-клиент и шлюз автоматизации с доступом через CLI/TUI, JSON API и MCP для ИИ-агентов.

## Цели

1. Универсальный интерфейс между Telegram и автоматизированными системами
2. Удобный минималистичный Telegram-клиент для терминала
3. Автоматическое тестирование Telegram-ботов через ИИ-агентов

## Технологический стек

- Язык: Go
- Telegram API: MTProto (gotd/td) — planned
- Хранилище: SQLite
- Конфигурация: YAML
- TUI: Bubble Tea — planned

## Режимы подключения

- Normal Mode — подключение через существующий доступ к Telegram
- Managed Mode — TGX управляет настройками подключения

## Project Deliverables

| ID | Deliverable | Статус | Вес |
|----|-------------|--------|-----|
| D1 | CLI login/logout/me | completed | 10 |
| D2 | CLI chats (list + JSON) | completed | 10 |
| D3 | CLI messages (get + JSON) | completed | 10 |
| D4 | CLI send | completed | 10 |
| D5 | CLI wait (timeout) | pending | 10 |
| D6 | Bot Testing API (ask/assert/last) | pending | 15 |
| D7 | JSON API (--json флаг) | completed | 10 |
| D8 | MCP Server | pending | 15 |
| D9 | TUI Client | pending | 10 |
| D10 | SQLite кэширование | completed | 5 |

**Итого: 75%**
