package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/eiannone/keyboard"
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
		iface := selectInterfaceWithArrows()
		if iface == "" {
			clearScreen()
			os.Exit(0)
		}

		confirmed := confirmInterfaceWithKeyboard(iface)
		if !confirmed {
			continue
		}

		runDashboardWithKeyboard(iface)
	}
}

func confirmInterfaceWithKeyboard(iface string) bool {
	clearScreen()
	showLogo()
	fmt.Printf(t("selected_interface")+": %s\n", iface)
	fmt.Println(t("press_enter_confirm"))

	if err := keyboard.Open(); err == nil {
		defer keyboard.Close()
		for {
			_, key, err := keyboard.GetKey()
			if err != nil {
				return false
			}
			if key == keyboard.KeyEnter {
				return true
			}
			if key == keyboard.KeyEsc {
				return false
			}
			if key == keyboard.KeyCtrlC {
				os.Exit(0)
			}
		}
	}

	reader := bufio.NewReader(os.Stdin)
	fmt.Print(t("press_enter_or_n"))
	line, _ := reader.ReadString('\n')
	line = strings.TrimSpace(line)
	if strings.ToLower(line) == "n" {
		return false
	}
	return true
}
