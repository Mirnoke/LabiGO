// Package field отвечает за генерацию поля проверку проходимости и перемещение игрока
package field

import "fmt"

// GenNewField создание нового поля на основе констант
func GenNewField(rawFieldMask []byte) [][]rune {
	field := make([][]rune, Rows)
	fieldMask := string(rawFieldMask)

	// генерируем поле на основе маски
	for i := range field {
		field[i] = make([]rune, Columns)
		for j := range field[i] {
			switch fieldMask[i*Columns+j] {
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

// PrintOutField выводит поле превращая его из списка в красивый построчный вывод
func PrintOutField(field [][]rune) {
	for i := range field {
		for j := range field[i] {
			fmt.Printf("%c ", field[i][j])
		}
		fmt.Println()
	}
}

// GetElementPosition получает позицию игрока или финиша
func GetElementPosition(mask []byte, element byte) int {
	pos := -1

	for i, b := range mask {
		if b == element {
			pos = i
			break
		}
	}
	return pos
}

// GetManyPositions получает позицию всех указанных элементов
func GetManyPositions(mask []byte, element byte) []int {
	var pos []int

	for i, b := range mask {
		if b == element {
			pos = append(pos, i)
		}
	}
	return pos
}
