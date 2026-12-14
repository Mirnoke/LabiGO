package field

import "slices"

// проверка можно ли пройти лабиринт
func isValidField(fieldMask []byte) bool {
	fieldSize := Rows * Columns
	asteroids := GetManyPositions(fieldMask, '1')

	queque := make([]uint16, 0, fieldSize)
	queque = append(queque, uint16(GetElementPosition(fieldMask, '2')))

	checked := make([]uint16, 0, fieldSize)
	checked = append(checked, uint16(GetElementPosition(fieldMask, '2')))

	finishPos := GetElementPosition(fieldMask, '3')

	newPoses := make([]uint16, 0, fieldSize)

	for len(queque) != 0 {

		for _, pos := range queque {

			pos := int(pos)

			if pos%Columns == Columns-1 {
				newPoses = append(newPoses, uint16(pos-Columns+1))
			} else {
				newPoses = append(newPoses, uint16(pos+1))
			}

			if pos%Columns == 0 {
				newPoses = append(newPoses, uint16(pos+Columns-1))
			} else {
				newPoses = append(newPoses, uint16(pos-1))
			}

			if pos < Columns {
				newPoses = append(newPoses, uint16(pos+(Rows-1)*Columns))
			} else {
				newPoses = append(newPoses, uint16(pos-Columns))
			}

			if pos >= (Rows-1)*Columns {
				newPoses = append(newPoses, uint16(pos-(Rows-1)*Columns))
			} else {
				newPoses = append(newPoses, uint16(pos+Columns))
			}
		}

		queque = queque[:0]

		for _, newPos := range newPoses {
			if isValidMove(asteroids, newPos) {
				if !slices.Contains(checked, newPos) {
					queque = append(queque, newPos)
					checked = append(checked, newPos)
				}
			}
		}

		newPoses = newPoses[:0]

		if slices.Contains(checked, uint16(finishPos)) {
			return true
		}
	}
	return false
}

func isValidMove(asteroids []int, pos uint16) bool {
	return !slices.Contains(asteroids, int(pos))
}
