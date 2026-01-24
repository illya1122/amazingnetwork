package main

import (
	"os"
	"strings"
)

var config = struct {
	Language string
	Theme    string
}{
	Language: "auto",
	Theme:    "dark",
}

func loadConfig() error {
	data, err := os.ReadFile(".amazingnetwork.conf")
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	lines := strings.Split(string(data), "\n")
	for _, line := range lines {
		if strings.Contains(line, "=") {
			parts := strings.SplitN(line, "=", 2)
			key := strings.TrimSpace(parts[0])
			value := strings.TrimSpace(parts[1])

			switch key {
			case "language":
				config.Language = value
			case "theme":
				config.Theme = value
			}
		}
	}
	return nil
}

func saveConfig() {
	data := "language=" + config.Language + "\n"
	data += "theme=" + config.Theme + "\n"
	os.WriteFile(".amazingnetwork.conf", []byte(data), 0644)
}
