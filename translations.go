package main

import (
	"fmt"
	"os"
	"strings"
)

var translations = map[string]map[string]string{
	"en": {
		"welcome":              "Welcome to AmazingNetwork!",
		"press_enter":          "Press Enter to continue...",
		"network_dashboard":    "Network Dashboard",
		"interface":            "Interface",
		"last_update":          "Last update",
		"ip_addresses":         "IP Addresses",
		"internal_ip":          "Internal IP",
		"external_ip":          "External IP",
		"network":              "Network",
		"internet_ping":        "Internet Ping",
		"router_ping":          "Router Ping",
		"network_devices":      "Network Devices",
		"scanning_network":     "Scanning network...",
		"scanning_in_progress": "Scanning in progress...",
		"press_f2_rescan":      "Press F2 to rescan",
		"press_f2_scan":        "Press F2 to scan",
		"found_devices":        "Found devices",
		"devices":              "devices",
		"last_scan":            "Last scan",
		"target":               "Target",
		"last_ping":            "Last ping",
		"avg_ping":             "Avg ping",
		"min_ping":             "Min",
		"max_ping":             "Max",
		"samples":              "Samples",
		"online":               "Online",
		"good":                 "Good",
		"high_ping":            "High ping",
		"poor":                 "Poor",
		"slow":                 "Slow",
		"slow_status":          "Slow",
		"high_latency":         "High latency",
		"offline_no_response":  "Offline (no response)",
		"suggestions":          "Suggestions",
		"check_internet":       "Check internet connection",
		"try_different_target": "Try different target (e.g. 1.1.1.1)",
		"firewall_block":       "Firewall may block ICMP",
		"router_down":          "Router may be down",
		"check_lan_cable":      "Check LAN cable/WiFi",
		"wrong_router_ip":      "Wrong router IP detected",
		"initializing_ping":    "Initializing ping...",
		"waiting_response":     "Waiting for response...",
		"ping_disabled":        "Ping disabled",
		"press_to_enable":      "Press",
		"to_enable":            "to enable/disable",
		"enter_new_target":     "Enter new ping target",
	},
	"uk": {
		"welcome":              "Ласкаво просимо до AmazingNetwork!",
		"press_enter":          "Натисніть Enter для продовження...",
		"network_dashboard":    "Панель мережі",
		"interface":            "Інтерфейс",
		"last_update":          "Останнє оновлення",
		"ip_addresses":         "IP-адреси",
		"internal_ip":          "Внутрішня IP",
		"external_ip":          "Зовнішня IP",
		"network":              "Мережа",
		"internet_ping":        "Пінг інтернету",
		"router_ping":          "Пінг роутера",
		"network_devices":      "Пристрої в мережі",
		"scanning_network":     "Сканування мережі...",
		"scanning_in_progress": "Сканування триває...",
		"press_f2_rescan":      "Натисніть F2 для повторного сканування",
		"press_f2_scan":        "Натисніть F2 для сканування",
		"found_devices":        "Знайдено пристроїв",
		"devices":              "пристроїв",
		"last_scan":            "Останнє сканування",
		"target":               "Ціль",
		"last_ping":            "Останній пінг",
		"avg_ping":             "Середній пінг",
		"min_ping":             "Мін",
		"max_ping":             "Макс",
		"samples":              "Зразків",
		"online":               "Онлайн",
		"good":                 "Добре",
		"high_ping":            "Високий пінг",
		"poor":                 "Погано",
		"slow":                 "Повільно",
		"slow_status":          "Повільно",
		"high_latency":         "Висока затримка",
		"offline_no_response":  "Офлайн (немає відповіді)",
		"suggestions":          "Поради",
		"check_internet":       "Перевірте підключення до інтернету",
		"try_different_target": "Спробуйте іншу ціль (наприклад, 1.1.1.1)",
		"firewall_block":       "Firewall може блокувати ICMP",
		"router_down":          "Роутер може бути вимкнений",
		"check_lan_cable":      "Перевірте LAN-кабель/WiFi",
		"wrong_router_ip":      "Виявлено неправильну IP роутера",
		"initializing_ping":    "Ініціалізація пінгу...",
		"waiting_response":     "Очікування відповіді...",
		"ping_disabled":        "Пінг вимкнено",
		"press_to_enable":      "Натисніть",
		"to_enable":            "щоб увімкнути/вимкнути",
		"enter_new_target":     "Введіть нову ціль для пінгу",
	},
	"ru": {
		"welcome":              "Добро пожаловать в AmazingNetwork!",
		"press_enter":          "Нажмите Enter для продолжения...",
		"network_dashboard":    "Панель сети",
		"interface":            "Интерфейс",
		"last_update":          "Последнее обновление",
		"ip_addresses":         "IP-адреса",
		"internal_ip":          "Внутренняя IP",
		"external_ip":          "Внешняя IP",
		"network":              "Сеть",
		"internet_ping":        "Пинг интернета",
		"router_ping":          "Пинг роутера",
		"network_devices":      "Устройства в сети",
		"scanning_network":     "Сканирование сети...",
		"scanning_in_progress": "Сканирование в процессе...",
		"press_f2_rescan":      "Нажмите F2 для повторного сканирования",
		"press_f2_scan":        "Нажмите F2 для сканирования",
		"found_devices":        "Найдено устройств",
		"devices":              "устройств",
		"last_scan":            "Последнее сканирование",
		"target":               "Цель",
		"last_ping":            "Последний пинг",
		"avg_ping":             "Средний пинг",
		"min_ping":             "Мин",
		"max_ping":             "Макс",
		"samples":              "Сэмплов",
		"online":               "Онлайн",
		"good":                 "Хорошо",
		"high_ping":            "Высокий пинг",
		"poor":                 "Плохо",
		"slow":                 "Медленно",
		"slow_status":          "Медленно",
		"high_latency":         "Высокая задержка",
		"offline_no_response":  "Офлайн (нет ответа)",
		"suggestions":          "Советы",
		"check_internet":       "Проверьте подключение к интернету",
		"try_different_target": "Попробуйте другую цель (например, 1.1.1.1)",
		"firewall_block":       "Firewall может блокировать ICMP",
		"router_down":          "Роутер может быть выключен",
		"check_lan_cable":      "Проверьте LAN-кабель/WiFi",
		"wrong_router_ip":      "Обнаружена неправильная IP роутера",
		"initializing_ping":    "Инициализация пинга...",
		"waiting_response":     "Ожидание ответа...",
		"ping_disabled":        "Пинг отключен",
		"press_to_enable":      "Нажмите",
		"to_enable":            "чтобы включить/отключить",
		"enter_new_target":     "Введите новую цель для пинга",
	},
}

var currentLang string = "en"

func T(key string) string {
	if m, ok := translations[currentLang]; ok {
		if v, ok := m[key]; ok {
			return v
		}
	}
	return key
}

var t = T

func toggleLanguage() {
	switch currentLang {
	case "en":
		currentLang = "uk"
		config.Language = "uk"
	case "uk":
		currentLang = "ru"
		config.Language = "ru"
	case "ru":
		currentLang = "en"
		config.Language = "en"
	default:
		currentLang = "en"
		config.Language = "en"
	}
	saveConfig()
}

func ChooseLanguageInteractive() error {
	clearScreen()
	showLogo()

	fmt.Println("Choose language / Оберіть мову / Выберите язык:")
	fmt.Println("1. English")
	fmt.Println("2. Українська (Ukrainian)")
	fmt.Println("3. Русский (Russian)")

	line := promptInput("> ")

	switch line {
	case "1":
		currentLang = "en"
		config.Language = "en"
	case "2":
		currentLang = "uk"
		config.Language = "uk"
	case "3":
		currentLang = "ru"
		config.Language = "ru"
	default:
		currentLang = "en"
		config.Language = "en"
		fmt.Println("Default: English")
	}

	saveConfig()
	return nil
}

func detectLanguage() string {
	lang := os.Getenv("LANG")
	if strings.HasPrefix(lang, "uk") {
		return "uk"
	} else if strings.HasPrefix(lang, "ru") {
		return "ru"
	}
	return "en"
}

func initializeTranslations() {
	if config.Language == "auto" {
		lang := detectLanguage()
		if _, ok := translations[lang]; ok {
			currentLang = lang
		} else {
			currentLang = "en"
		}
	} else if _, ok := translations[config.Language]; ok {
		currentLang = config.Language
	} else {
		currentLang = "en"
		config.Language = "en"
	}
}

func chooseLanguageInteractive() bool {
	return ChooseLanguageInteractive() == nil
}
