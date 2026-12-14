package ui

// Language текущий язык интерфейса
var Language string = "ru"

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

// LanguagePicker выбирает язык в соответствии со установленным
func LanguagePicker(key string) string {
	e := translations[key]
	switch Language {
	case "en":
		return e.en
	default:
		return e.ru
	}
}
