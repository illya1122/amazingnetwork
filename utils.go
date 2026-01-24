package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"

	"github.com/eiannone/keyboard"
)

func promptInput(prompt string) string {
	_ = keyboard.Close()

	fmt.Print(prompt)
	reader := bufio.NewReader(os.Stdin)
	line, _ := reader.ReadString('\n')
	line = strings.TrimSpace(line)

	_ = keyboard.Open()

	return line
}

func runCommand(cmd string, args ...string) string {
	command := exec.Command(cmd, args...)
	out, err := command.Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

func getOS() string {
	return runtime.GOOS
}

func isRoot() bool {
	if runtime.GOOS == "windows" {
		cmd := exec.Command("whoami")
		out, err := cmd.Output()
		if err != nil {
			return false
		}
		return strings.Contains(strings.ToLower(string(out)), "administrator")
	}

	cmd := exec.Command("id", "-u")
	out, err := cmd.Output()
	if err != nil {
		return false
	}

	uid := strings.TrimSpace(string(out))
	return uid == "0"
}

func strToInt(s string, defaultValue int) int {
	if n, err := strconv.Atoi(s); err == nil {
		return n
	}
	return defaultValue
}

func testPingConnection() bool {
	testHosts := []string{
		"8.8.8.8",
		"1.1.1.1",
		"208.67.222.222",
	}

	for _, host := range testHosts {
		if isHostAlive(host) {
			return true
		}
	}
	return false
}
