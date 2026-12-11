# C30-CRUNCH-PROJECTS

[![License: GPL-3.0](https://img.shields.io/badge/License-GPLv3-blue.svg)](./.LICENSE)
[![Go](https://img.shields.io/badge/Go-1.21%2B-00ADD8?logo=go&logoColor=white)](https://go.dev/)

Коллекция **пет-проектов**, реализованных в рамках учебного трека
[**C30 · Crunch Go — Cloud-Native Backend in Go**](https://github.com/CODECRUNCHWORLDWIDE/C30-CRUNCH-GO).

Этот репозиторий — моё портфолио практических работ по треку. Каждый проект
живёт в отдельной папке, имеет собственный `README.md` с инструкцией по запуску
и использует общие стандарты (лицензия, структура, стиль кода).

</br>

## 📚 О треке C30

</br>

**C30 · Crunch Go** — 12-недельная программа по серверному Go, которая ведёт
от базового синтаксиса до продакшн-сервиса: горутины, `context`, race detector,
gRPC/REST, PostgreSQL, наблюдаемость, Docker и Kubernetes.[reference:0]

Этот репозиторий содержит **только пет-проекты** (не всю программу целиком).
Теория, конспекты и основные задания трека остаются в оригинальном
репозитории `CODECRUNCHWORLDWIDE/C30-CRUNCH-GO`.

</br>

## 📁 Структура репозитория

</br>

```
C30-CRUNCH-PROJECTS/
├── LICENSE
├── README.md ← вы здесь
├── wordfreq/ ← проект «Word-Frequency CLI»
│ ├── main.go
│ ├── internal/
│ ├── go.mod
│ └── README.md
└── ... ← будущие проекты
```

**Правило именования:** каждая папка проекта называется в `kebab-case`
(например, `wordfreq`, `task-queue`, `url-shortener`).

</br>

## 🗂️ Список проектов

</br>

| # | Проект | Неделя | Статус | Технологии | Папка |
|---|--------|--------|--------|------------|-------|
| 1 | **Word-Frequency CLI** (`wordfreq`) | 1 | 🚧 В работе | Go, `flag`, `embed`, `table-driven tests`, `bufio` | [`wordfreq/`](./wordfreq) |
| 2 | _Следующий проект_ | — | ⏳ В планах | — | — |

</br>

## 🚀 Как запустить проект

</br>

Каждый проект **самостоятелен**. У каждого есть свой `go.mod` и свой `README.md`.
Общий порядок действий:

## 1. Клонировать репозиторий
```
git clone https://github.com/Runiitime/C30-CRUNCH-PROJECTS.git
cd C30-CRUNCH-PROJECTS
```

## 2. Перейти в папку нужного проекта
```
cd  week-1/wordfreq
```

## 3. Прочитать README проекта

Подробности по флагам, зависимостям и примерам — в README.md конкретного
проекта.

</br>

## ⚖️ Общие стандарты

</br>

- Все проекты в этом репозитории следуют единым правилам:

- Лицензия: GPL-3.0 (совместима с оригинальным треком C30).

- Модульность: каждый проект — отдельный Go-модуль (go.mod).

- Документация: каждый проект содержит собственный README.md с разделами
«Флаги», «Примеры» и «Граничные случаи».

- Тесты: для каждой нетривиальной функции пишутся unit-тесты (*_test.go).

- Форматирование: код проходит gofmt и go vet без ошибок.

</br>

# 📄 Лицензия

</br>

Проект распространяется под лицензией GNU General Public License v3.0
(GPL-3.0) — той же, что и оригинальный трек C30.

Полный текст — в файле [LICENSE](./.LICENSE)

</br>

# 🔗 Полезные ссылки

</br>

- [Оригинальный трек C30 · Crunch Go](https://github.com/CODECRUNCHWORLDWIDE/C30-CRUNCH-GO)

- [Документация Go](https://go.dev/doc/)

- [Effective Go](https://go.dev/doc/effective_go)

