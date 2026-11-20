package main

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
)

// шанс выпадения препядствий
const chance float32 = 0.25

// размер поля
var (
	rowsInit    float32 = 10
	columnsInit float32 = 20
	DiffMult    float32 = 1
	rows        int     = int(rowsInit)
	columns     int     = int(columnsInit)
)

// создание псевдослучайная последовательность 0 и 1 для создания поля
func getline(n int, chance float32) []byte {
	result := make([]byte, n)
	for i := range result {
		if rand.Float32() > chance {
			result[i] = '0'
		} else {
			result[i] = '1'
		}
	}

	// добавление финиша и старта
	perm := rand.Perm(n)
	result[perm[0]] = '2'
	result[perm[1]] = '3'

	return result
}

// создание нового поля на основе констант
func genNewField(rawFieldMask []byte) [][]rune {
	field := make([][]rune, rows)
	fieldMask := string(rawFieldMask)

	// генерируем поле на основе маски
	for i := range field {
		field[i] = make([]rune, columns)
		for j := range field[i] {
			switch fieldMask[i*columns+j] {
			case '0':
				field[i][j] = '.' // пустота
			case '1':
				field[i][j] = '■' // астероид
			case '2':
				field[i][j] = '✖' // игрок
			case '3':
				field[i][j] = '⚑' // финиш
			}
		}
	}

	return field
}

/*
* пустота : . : 0
* астероид : ■ : 1
* игрок : ✖ : 2
* финиш : ⚑ : 3
 */

// выводит поле превращая его из списка в красивый построчный вывод
func printOutField(field [][]rune) {
	for i := range field {
		for j := range field[i] {
			fmt.Printf("%c ", field[i][j])
		}
		fmt.Println()
	}
}

// функция для получения команды от игрока, любой
func getCommand() string {
	var command string

	fmt.Print(languagePicker("get_command"))
	_, _ = fmt.Scanln(&command)

	return command
}

// получает позицию игрока или финиша
func getElementPosition(mask []byte, element byte) int {
	pos := -1

	for i, b := range mask {
		if b == element {
			pos = i
			break
		}
	}
	return pos
}

// получает позицию всех указанных элементов
func getManyPositions(mask []byte, element byte) []int {
	var pos []int

	for i, b := range mask {
		if b == element {
			pos = append(pos, i)
		}
	}
	return pos
}

// перемещение игрока
func movePlayer(mask []byte, cmd string) []byte {
	pos := getElementPosition(mask, '2')

	if pos <= -1 {
		return mask
	}

	// вычсиляем новую позицию в зависимости от команды
	cmd = strings.ToLower(cmd)
	newPos := pos
	switch cmd {
	case "d":
		if pos%columns == columns-1 {
			newPos = pos - columns + 1
		} else {
			newPos = pos + 1
		}
	case "a":
		if pos%columns == 0 {
			newPos = pos + columns - 1
		} else {
			newPos = pos - 1
		}
	case "w":
		if pos < columns {
			newPos = pos + (rows-1)*columns
		} else {
			newPos = pos - columns
		}
	case "s":
		if pos >= (rows-1)*columns {
			newPos = pos - (rows-1)*columns
		} else {
			newPos = pos + columns
		}
	}

	result := make([]byte, len(mask))
	copy(result, mask)

	result[pos] = '0'
	result[newPos] = '2'

	return result
}

// рассматривает каждый ход игрока, возвращает какрту как результат ходу и требуется ли окночить игру
func makeTurn(fieldMask []byte, input string, finishPos int, asteroids []int) (bool, []byte) {
	end := false

	fieldMask = movePlayer(fieldMask, input)

	playerPos := getElementPosition(fieldMask, '2')

	clearScreen()

	if playerPos == finishPos {
		fmt.Println(languagePicker("notification_complition"))
		end = true
	} else if slices.Contains(asteroids, playerPos) {
		fmt.Println(languagePicker("notification_over"))
		condition = "menu"
		end = true
	}
	return end, fieldMask
}

// сопоставление перевода интерфейса

type Interface struct{ ru, en string }

var translations = map[string]Interface{
	// объявления о смерти или победе
	"notification_over":       {"Смерть!", "Game Over!"},
	"notification_complition": {"Уровень пройден!", "Level passed!"},

	// просьба ввести команду
	"get_command": {"Ваши действия: ", "Enter command: "},

	// подсчёт уровня
	"lvl_num": {"Уровень", "Level"},

	// если введена неизвестная комманда
	"unknown_cmd": {"Неизвестная команда\nИспользуй 'help' для списка команд", "Unknown command\nType 'help' for command list"},

	// меню
	"menu_title":      {"=== МЕНЮ ===", "=== MENU ==="},
	"menu_record":     {"Рекорд", "High score"},
	"menu_newgame":    {"Новая игра: ", "New game:   "},
	"menu_difficulty": {"Сложность:  ", "Difficulty: "},
	"menu_language":   {"Язык:       ", "Language:   "},
	"menu_hint":       {"* Используйте help для помощи", "* Use help for help"},

	// помощь (заголовок)
	"help_title": {"=== ПОМОЩЬ ===", "=== HELP ==="},

	// помощь (игровое управление)
	"help_controls_title": {"Управление:", "Controls:"},
	"help_up":             {"  w - вверх", "  w - up"},
	"help_down":           {"  s - вниз", "  s - down"},
	"help_left":           {"  a - влево", "  a - left"},
	"help_right":          {"  d - вправо", "  d - right"},
	"help_multi":          {"  Можно вводить несколько команд подряд, например: wasd", "  You can enter several commands in a row, e.g.: dsaw"},

	// помощь (обозначения)
	"help_symbols_title": {"Обозначения на поле:", "Field symbols:"},
	"help_sym_empty":     {"  .  - пустота", "  .  - empty"},
	"help_sym_asteroid":  {"  ■  - астероид (смерть при наступании)", "  ■  - asteroid (death on stepping)"},
	"help_sym_player":    {"  ✖  - игрок", "  ✖  - player"},
	"help_sym_finish":    {"  ⚑  - финиш", "  ⚑  - finish"},

	// помощь (управление интерфейсом)
	"help_commands_title": {"Команды меню:", "Menu commands:"},
	"help_cmd_game":       {"  game   - начать новую игру", "  game   - start a new game"},
	"help_cmd_help":       {"  help   - эта справка", "  help   - this help"},
	"help_cmd_menu":       {"  menu   - вернуться в меню", "  menu   - return to menu"},
	"help_cmd_diff":       {"  diff   - сменить сложность (easy/normal/hard)", "  diff   - change difficulty (easy/normal/hard)"},
	"help_cmd_lang":       {"  lang   - сменить язык (ru/en)", "  lang   - change language (ru/en)"},
	"help_cmd_exit":       {"  exit   - выйти из игры", "  exit   - quit the game"},

	// сложность
	"diff_easy":   {"лёгкая", "easy"},
	"diff_normal": {"обычная", "normal"},
	"diff_hard":   {"сложная", "hard"},
}

// Функции вывода:
func languagePicker(key string) string {
	e := translations[key]
	switch language {
	case "en":
		return e.en
	default:
		return e.ru
	}
}

// экран меню
func printMenu() {
	fmt.Println(languagePicker("menu_title"))
	fmt.Println()
	fmt.Printf("%s: %d\n", languagePicker("menu_record"), highScore)
	fmt.Println()
	fmt.Printf("%sgame\n", languagePicker("menu_newgame"))
	fmt.Printf("%s%s\n", languagePicker("menu_difficulty"), difficulty)
	fmt.Printf("%s%s\n", languagePicker("menu_language"), language)
	fmt.Println()
	fmt.Println(languagePicker("menu_help"))
	fmt.Println()
}

// экран помощи
func printHelp() {
	fmt.Println(languagePicker("help_title"))
	fmt.Println()
	fmt.Println(languagePicker("help_controls_title"))
	fmt.Println(languagePicker("help_up"))
	fmt.Println(languagePicker("help_down"))
	fmt.Println(languagePicker("help_left"))
	fmt.Println(languagePicker("help_right"))
	fmt.Println(languagePicker("help_multi"))
	fmt.Println()
	fmt.Println(languagePicker("help_symbols_title"))
	fmt.Println(languagePicker("help_sym_empty"))
	fmt.Println(languagePicker("help_sym_asteroid"))
	fmt.Println(languagePicker("help_sym_player"))
	fmt.Println(languagePicker("help_sym_finish"))
	fmt.Println()
	fmt.Println(languagePicker("help_commands_title"))
	fmt.Println(languagePicker("help_cmd_game"))
	fmt.Println(languagePicker("help_cmd_help"))
	fmt.Println(languagePicker("help_cmd_menu"))
	fmt.Println(languagePicker("help_cmd_diff"))
	fmt.Println(languagePicker("help_cmd_lang"))
	fmt.Println(languagePicker("help_cmd_exit"))
	fmt.Println()
}

// функция чистящая экран
func clearScreen() {
	fmt.Print("\033[H\033[2J")
}

/*
* game - состояние запущенной игры
* menu - состояние открытого меню
* help - состояние открытого меню помощи в игре
* exit - состояние окончание работы
 */

var condition string = "menu"

// переменные состояния
var (
	highScore      int    = 0
	difficulty     string = "normal"
	language       string = "ru"
	languagebool   bool   = false
	clearingScreen bool   = true
)

func main() {
	// переменные для состояния game
	var iteration int // подсчёт итераци
	var input string  // ввод ходов
	var end bool

	var finishPos int   // позиция финиша
	var asteroids []int // позиция астероидов

	// основной цикл
	for condition != "exit" {

		// цикл игры
		if condition == "game" {

			iteration++

			end = false

			fmt.Printf("%s №%d", languagePicker("lvl_num"), iteration)
			fmt.Println()

			fieldMask := getline(rows*columns, chance)
			field := genNewField(fieldMask)

			asteroids = getManyPositions(fieldMask, '1')
			finishPos = getElementPosition(fieldMask, '3')

			printOutField(field)

			for !end {

				input = getCommand()

				if len(input) == 1 {
					end, fieldMask = makeTurn(fieldMask, input, finishPos, asteroids)
				} else if input == "" {
					clearScreen() // отчищаем экран, если ввод пустой
				} else {
					for _, iterInp := range input {
						if end {
							break
						}
						end, fieldMask = makeTurn(fieldMask, string(iterInp), finishPos, asteroids)
					}
				}

				// обновляем рекорд
				if end {
					if highScore < iteration {
						highScore = iteration
					}
					continue
				}

				fmt.Printf("%s №%d", languagePicker("lvl_num"), iteration)
				fmt.Println()
				field := genNewField(fieldMask)
				printOutField(field)
			}
		}

		if condition == "menu" {

			// переменные которые должны вернуться к изначальному значению
			iteration = 0

			clearScreen()
			printMenu()
			if !clearingScreen {
				fmt.Println(languagePicker("unknown_cmd"))
			}
			input = getCommand()

			clearingScreen = true

			switch input {
			case "exit":
				condition = "exit"
			case "help":
				condition = "help"
			case "game":
				condition = "game"

				rows = int(rowsInit * DiffMult)
				columns = int(columnsInit * DiffMult)

				clearScreen()
			case "diff":
				switch difficulty {
				case "normal":
					difficulty = "hard"
					DiffMult = 1.5
				case "hard":
					difficulty = "easy"
					DiffMult = 0.5
				case "easy":
					difficulty = "noraml"
					DiffMult = 1
				}
			case "lang":
				languagebool = !languagebool
				if languagebool {
					language = "en"
				} else {
					language = "ru"
				}
			default:
				clearingScreen = false
			}
		}

		if condition == "help" {

			clearScreen()
			printHelp()
			if !clearingScreen {
				fmt.Println(languagePicker("unknown_cmd"))
			}
			input = getCommand()

			clearingScreen = true

			switch input {
			case "exit":
				condition = "exit"
			case "menu":
				condition = "menu"
			case "lang":
				languagebool = !languagebool
				if languagebool {
					language = "en"
				} else {
					language = "ru"
				}
			default:
				clearingScreen = false
			}
		}
	}
}
