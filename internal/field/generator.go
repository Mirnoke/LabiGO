package field

import "math/rand/v2"

// Chance шанс выпадения препядствий
const Chance float32 = 0.25

// размер поля
var (
	RowsInit    float32 = 10
	ColumnsInit float32 = 20
	DiffMult    float32 = 1
	Rows        int     = int(RowsInit)
	Columns     int     = int(ColumnsInit)
)

// GetLine создание псевдослучайная последовательность 0 и 1 для создания поля
func GetLine(n int, chance float32) []byte {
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

	if isValidField(result) {
		return result
	} else {
		return GetLine(n, chance)
	}
}
