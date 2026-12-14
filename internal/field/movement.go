package field

import "strings"

// MovePlayer перемещение игрока
func MovePlayer(mask []byte, cmd string) []byte {
	pos := GetElementPosition(mask, '2')

	if pos <= -1 {
		return mask
	}

	// вычсиляем новую позицию в зависимости от команды
	cmd = strings.ToLower(cmd)
	newPos := pos
	switch cmd {
	case "d":
		if pos%Columns == Columns-1 {
			newPos = pos - Columns + 1
		} else {
			newPos = pos + 1
		}
	case "a":
		if pos%Columns == 0 {
			newPos = pos + Columns - 1
		} else {
			newPos = pos - 1
		}
	case "w":
		if pos < Columns {
			newPos = pos + (Rows-1)*Columns
		} else {
			newPos = pos - Columns
		}
	case "s":
		if pos >= (Rows-1)*Columns {
			newPos = pos - (Rows-1)*Columns
		} else {
			newPos = pos + Columns
		}
	}

	result := make([]byte, len(mask))
	copy(result, mask)

	result[pos] = '0'
	result[newPos] = '2'

	return result
}
