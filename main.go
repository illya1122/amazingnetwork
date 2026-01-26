package main

import (
	"fmt"
	"os"
	"time"
)

func main() {
	err := loadConfig()
	if err != nil {
		fmt.Printf("Помилка завантаження конфігурації: %v\n", err)
		os.Exit(1)
	}

	initializeTranslations()

	if config.Language == "" || config.Language == "auto" {
		ChooseLanguageInteractive()
	}

	showLogo()
	time.Sleep(1 * time.Second)

	for {
		iface := selectInterfaceManual()
		if iface == "" {
			clearScreen()
			os.Exit(0)
		}

		runDashboardWithKeyboard(iface)

		clearScreen()
		showLogo()
		fmt.Println(color("Returned to interface selection", "yellow"))
		time.Sleep(1 * time.Second)
	}
}
