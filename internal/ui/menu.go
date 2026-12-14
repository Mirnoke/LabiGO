package ui

import "fmt"

// PrintMenu экран меню
func PrintMenu(highScore int, difficulty string) {
	fmt.Println(LanguagePicker("menu_title"))
	fmt.Println()
	fmt.Printf("%s: %d\n", LanguagePicker("menu_record"), highScore)
	fmt.Println()
	fmt.Printf("%sgame\n", LanguagePicker("menu_newgame"))
	fmt.Printf("%s%s\n", LanguagePicker("menu_difficulty"), difficulty)
	fmt.Printf("%s%s\n", LanguagePicker("menu_language"), Language)
	fmt.Println()
	fmt.Println(LanguagePicker("menu_hint"))
	fmt.Println()
}

// PrintHelp экран помощи
func PrintHelp() {
	fmt.Println(LanguagePicker("help_title"))
	fmt.Println()
	fmt.Println(LanguagePicker("help_controls_title"))
	fmt.Println(LanguagePicker("help_up"))
	fmt.Println(LanguagePicker("help_down"))
	fmt.Println(LanguagePicker("help_left"))
	fmt.Println(LanguagePicker("help_right"))
	fmt.Println(LanguagePicker("help_multi"))
	fmt.Println()
	fmt.Println(LanguagePicker("help_symbols_title"))
	fmt.Println(LanguagePicker("help_sym_empty"))
	fmt.Println(LanguagePicker("help_sym_asteroid"))
	fmt.Println(LanguagePicker("help_sym_player"))
	fmt.Println(LanguagePicker("help_sym_finish"))
	fmt.Println()
	fmt.Println(LanguagePicker("help_commands_title"))
	fmt.Println(LanguagePicker("help_cmd_game"))
	fmt.Println(LanguagePicker("help_cmd_help"))
	fmt.Println(LanguagePicker("help_cmd_menu"))
	fmt.Println(LanguagePicker("help_cmd_diff"))
	fmt.Println(LanguagePicker("help_cmd_lang"))
	fmt.Println(LanguagePicker("help_cmd_exit"))
	fmt.Println()
}
