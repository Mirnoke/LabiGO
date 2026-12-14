# LabiGo

A simple console maze game I created to teach myself Go. / Простенькая консольная игра-лабиринт созданная мною для самостоятельного изучения golang.

## Table of Contents / Оглавление

- [About the Game](#about-the-game) / [Об игре](#об-игре)
- [Features](#features) / [Возможности](#возможности)
- [Requirements](#requirements) / [Требования](#требования)
- [Installation](#installation) / [Установка](#установка)
- [Menu Commands](#menu-commands) / [Команды меню](#команды-меню)
- [Controls](#controls) / [Управление](#управление)
- [Field Legend](#field-legend) / [Обозначения на поле](#обозначения-на-поле)

---

## About the Game

**LabiGo** is a console-based maze game where the player must navigate through a procedurally generated maze and reach the finish while avoiding dangerous obstacles.

## Features

- **Procedural Maze Generation** — randomly generated mazes every time.
- **Maze Validation** — generated mazes are checked to ensure they meet the required correctness conditions.
- **Difficulty Settings** — adjustable game difficulty.
- **Result Persistence** — game results are saved for subsequent use.
- **Localization** — Russian and English interface languages.
- **Console Interface** — lightweight gameplay without graphical dependencies.
- **Turn-Based Movement** — player movement is controlled through keyboard commands.

## Project Structure

```text
LabiGO/
├── cmd/
│   └── main/
│       └── main.go          # Application entry point; starts the game
│
├── internal/
│   ├── field/
│   │   ├── field.go         # Field representation, rendering and position helpers
│   │   ├── generator.go     # Random field generation
│   │   ├── movement.go      # Player movement and edge wrapping
│   │   └── validation.go    # Generated field solvability validation
│   │
│   ├── game/
│   │   ├── game.go          # Main game loop, turns and game flow
│   │   └── state.go         # Game state and current settings
│   │
│   ├── save/
│   │   └── scores.go        # Loading and saving player statistics
│   │
│   └── ui/
│       ├── console.go       # Console input and screen clearing
│       ├── menu.go          # Main menu and help screen
│       └── translations.go  # Russian and English interface translations
│
├── go.mod
├── .gitignore
└── README.md
```

## Requirements

- Go 1.27.4 or newer.
- A terminal or command-line environment.
- No external Go dependencies are required.

## Installation

### Clone the repository

```bash
git clone https://github.com/Mirnoke/LabiGO.git
cd LabiGO
```

### Run directly

```bash
go run ./cmd/main
```

### Build a binary

```bash
go build -o labigo ./cmd/main
```

Run the compiled application:

```bash
./labigo
```

On Windows:

```powershell
.\labigo.exe
```

## Menu Commands

| Command | Description |
|---------|-------------|
| `game` | Start a new game |
| `help` | Display help |
| `menu` | Return to the main menu |
| `diff` | Change difficulty (`easy` / `normal` / `hard`) |
| `lang` | Change interface language (`ru` / `en`) |
| `exit` | Exit the application |

## Controls

| Key | Action |
|-----|--------|
| `w` | Move up |
| `s` | Move down |
| `a` | Move left |
| `d` | Move right |

You can enter several movement commands in a row (for example, `wasd`).

## Field Legend

| Symbol | Meaning |
|--------|---------|
| `.` | Empty space |
| `■` | Asteroid |
| `✖` | Player |
| `⚑` | Finish |

---

## Об игре

**LabiGo** — консольная игра-лабиринт, в которой игроку необходимо пройти процедурно сгенерированный лабиринт и добраться до финиша, избегая опасных препятствий.

## Возможности

- **Процедурная генерация лабиринтов** — случайное создание лабиринтов каждый раз.
- **Проверка корректности лабиринтов** — сгенерированные лабиринты проходят проверку перед использованием в игре.
- **Настройка сложности** — возможность изменять сложность игры.
- **Сохранение результатов** — результаты игровых сессий сохраняются для последующего использования.
- **Локализация** — русский и английский языки интерфейса.
- **Консольный интерфейс** — игра не требует графических зависимостей.
- **Пошаговое управление** — перемещение игрока осуществляется с помощью клавиатурных команд.

## Структура проекта

```text
LabiGO/
├── cmd/
│   └── main/
│       └── main.go          # Точка входа в приложение, запуск игры
│
├── internal/
│   ├── field/
│   │   ├── field.go         # Представление, отрисовка поля и поиск позиций
│   │   ├── generator.go     # Генерация случайного игрового поля
│   │   ├── movement.go      # Перемещение игрока и переход через края поля
│   │   └── validation.go    # Проверка проходимости сгенерированного поля
│   │
│   ├── game/
│   │   ├── game.go          # Основной игровой цикл, обработка ходов и логика игры
│   │   └── state.go         # Состояние игры и текущие настройки
│   │
│   ├── save/
│   │   └── scores.go        # Загрузка и сохранение игровой статистики
│   │
│   └── ui/
│       ├── console.go       # Ввод команд и очистка консоли
│       ├── menu.go          # Главное меню и экран справки
│       └── translations.go  # Переводы интерфейса на русский и английский
│
├── go.mod
├── .gitignore
└── README.md
```

## Требования

- Go 1.27.4 или новее.
- Терминал или командная строка.
- Внешние Go-зависимости не требуются.

## Установка

### Клонирование репозитория

```bash
git clone https://github.com/Mirnoke/LabiGO.git
cd LabiGO
```

### Запуск напрямую

```bash
go run ./cmd/main
```

### Сборка исполняемого файла

```bash
go build -o labigo ./cmd/main
```

Запуск собранного приложения:

```bash
./labigo
```

В Windows:

```powershell
.\labigo.exe
```

## Команды меню

| Команда | Описание |
|---------|----------|
| `game` | Начать новую игру |
| `help` | Показать справку |
| `menu` | Вернуться в главное меню |
| `diff` | Изменить сложность (`easy` / `normal` / `hard`) |
| `lang` | Изменить язык интерфейса (`ru` / `en`) |
| `exit` | Выйти из приложения |

## Управление

| Клавиша | Действие |
|---------|----------|
| `w` | Вверх |
| `s` | Вниз |
| `a` | Влево |
| `d` | Вправо |

Можно вводить несколько команд перемещения подряд (например, `wasd`).

## Обозначения на поле

| Символ | Значение |
|--------|----------|
| `.` | Пустое пространство |
| `■` | Астероид |
| `✖` | Игрок |
| `⚑` | Финиш |
