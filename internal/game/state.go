package game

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
	languagebool   bool   = false
	clearingScreen bool   = true
)
