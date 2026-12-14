// Package ui содержит функции вывода меню и помощи
package ui

import "fmt"

// GetCommand функция для получения команды от игрока, любой
func GetCommand() string {
	var command string

	fmt.Print(LanguagePicker("get_command"))
	_, _ = fmt.Scanln(&command)

	return command
}

// ClearScreen функция чистящая экран
func ClearScreen() {
	fmt.Print("\033[H\033[2J")
}
