// Package game основная логика игры, обратка перемещения игрока и стандартные состояния
package game

import (
	"fmt"
	"log"
	"slices"

	"github.com/Mirnoke/LabiGO/internal/field"
	"github.com/Mirnoke/LabiGO/internal/save"
	"github.com/Mirnoke/LabiGO/internal/ui"
)

// рассматривает каждый ход игрока, возвращает карту как результат ходa или требуется ли окночить игру
func makeTurn(fieldMask []byte, input string, finishPos int, asteroids []int) (bool, []byte) {
	end := false

	fieldMask = field.MovePlayer(fieldMask, input)

	playerPos := field.GetElementPosition(fieldMask, '2')

	ui.ClearScreen()

	if playerPos == finishPos {
		fmt.Println(ui.LanguagePicker("notification_complition"))
		end = true
	} else if slices.Contains(asteroids, playerPos) {
		fmt.Println(ui.LanguagePicker("notification_over"))
		condition = "menu"
		end = true
	}
	return end, fieldMask
}

func Run() {
	// используем сохранённые значения
	stats, err := save.LoadFromFile()

	if err != nil {
		fmt.Println("не удалось загрузить сохранение:", err)
	} else {
		highScore = int(stats.HighScore)
		ui.Language = stats.Language
		if ui.Language == "en" {
			languagebool = !languagebool
		}
	}

	// переменные для состояния game
	var iteration int // подсчёт итераци
	var input string  // ввод ходов
	var end bool      // должна ли оборваться игра

	var finishPos int   // позиция финиша
	var asteroids []int // позиция астероидов

	// основной цикл
	for condition != "exit" {

		// цикл игры
		if condition == "game" {

			iteration++

			end = false

			fmt.Printf("%s №%d", ui.LanguagePicker("lvl_num"), iteration)
			fmt.Println()

			fieldMask := field.GetLine(field.Rows*field.Columns, field.Chance)
			grid := field.GenNewField(fieldMask)

			asteroids = field.GetManyPositions(fieldMask, '1')
			finishPos = field.GetElementPosition(fieldMask, '3')

			field.PrintOutField(grid)

			for !end {

				input = ui.GetCommand()

				if len(input) == 1 {
					end, fieldMask = makeTurn(fieldMask, input, finishPos, asteroids)
				} else if input == "" {
					ui.ClearScreen() // отчищаем экран, если ввод пустой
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

				fmt.Printf("%s №%d", ui.LanguagePicker("lvl_num"), iteration)
				fmt.Println()
				grid := field.GenNewField(fieldMask)
				field.PrintOutField(grid)
			}
		}

		if condition == "menu" {

			// переменные которые должны вернуться к изначальному значению
			iteration = 0

			ui.ClearScreen()
			ui.PrintMenu(highScore, difficulty)
			if !clearingScreen {
				fmt.Println(ui.LanguagePicker("unknown_cmd"))
			}
			input = ui.GetCommand()

			clearingScreen = true

			switch input {
			case "exit":
				condition = "exit"
			case "help":
				condition = "help"
			case "game":
				condition = "game"

				field.Rows = int(field.RowsInit * field.DiffMult)
				field.Columns = int(field.ColumnsInit * field.DiffMult)

				ui.ClearScreen()
			case "diff":
				switch difficulty {
				case "normal":
					difficulty = "hard"
					field.DiffMult = 1.5
				case "hard":
					difficulty = "easy"
					field.DiffMult = 0.5
				case "easy":
					difficulty = "normal"
					field.DiffMult = 1
				}
			case "lang":
				languagebool = !languagebool
				if languagebool {
					ui.Language = "en"
				} else {
					ui.Language = "ru"
				}
			default:
				clearingScreen = false
			}
		}

		if condition == "help" {

			ui.ClearScreen()
			ui.PrintHelp()
			if !clearingScreen {
				fmt.Println(ui.LanguagePicker("unknown_cmd"))
			}
			input = ui.GetCommand()

			clearingScreen = true

			switch input {
			case "exit":
				condition = "exit"
			case "menu":
				condition = "menu"
			case "lang":
				languagebool = !languagebool
				if languagebool {
					ui.Language = "en"
				} else {
					ui.Language = "ru"
				}
			default:
				clearingScreen = false
			}
		}
	}

	// записываем рекорд в файл
	if err := save.Save(uint64(highScore), ui.Language); err != nil {
		log.Printf("не удалось сохранить данные: %v", err)
	}
}
