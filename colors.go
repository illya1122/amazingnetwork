package main

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
)

var colors = map[string]string{
	"reset":   "\033[0m",
	"black":   "\033[30m",
	"red":     "\033[31m",
	"green":   "\033[32m",
	"yellow":  "\033[33m",
	"blue":    "\033[34m",
	"magenta": "\033[35m",
	"cyan":    "\033[36m",
	"white":   "\033[37m",
	"bold":    "\033[1m",
	"dim":     "\033[2m",
}

func color(text, colorName string) string {
	if c, ok := colors[colorName]; ok {
		return c + text + colors["reset"]
	}
	return text
}

func clearScreen() {
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.Command("cmd", "/c", "cls")
	} else {
		cmd = exec.Command("clear")
	}
	cmd.Stdout = os.Stdout
	cmd.Run()
}

func showLogo() {
	clearScreen()

	logo := `                                          
    bhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhd     AmazingNetwork
    hhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhh     v5.0
    hhhhhzzzhhhhhh--------hhhhhhxxxhhhhk
    hhhhhOzzhhhd------------bhhhxx0hhhhk     
    hhhhhbbbbbbd------------pbbbbbdhhhhk     Amazing Network will help you
    hhhhh[------------------------[hhhhk     figure out if your
    hhhhh[------------------------[hhhhk     router or ISP isn't working
    hhhhh[------------------------[hhhhk            
    hhh------------------------------hhk            
    hhh------------------------------hhk            
    hhh]]--[]--[]--]]--]]--][--][--]]hhk            
    hhhhh[-LQ--QQ--QQ--QQ--QQ--QL-[hhhhk            
    hhhhh[-LQ--QQ--QQ--QQ--QQ--QL-[hhhhh            
    hhhhh[------------------------[hhhhh            
    hhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhh            
    dhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhhd            
`

	fmt.Println(color(logo, "cyan"))
	fmt.Println(color(strings.Repeat("─", 58), "dim"))

}

func printSection(title string) {
	width := 60
	padding := (width - len(title) - 2) / 2

	fmt.Println()
	fmt.Println(color("╔"+strings.Repeat("═", width-2)+"╗", "blue"))
	fmt.Println(color("║"+strings.Repeat(" ", padding)+title+strings.Repeat(" ", width-padding-len(title)-2)+"║", "cyan"))
	fmt.Println(color("╚"+strings.Repeat("═", width-2)+"╝", "blue"))
}

func printStatus(text string, status string) {
	statusColor := "green"
	if status == "down" || status == "error" || status == "no" {
		statusColor = "red"
	} else if status == "warning" {
		statusColor = "yellow"
	}

	fmt.Printf("%-20s: %s\n", color(text, "bold"), color(status, statusColor))
}

func printProgressBar(percent int, width int) string {
	completed := (percent * width) / 100
	remaining := width - completed

	bar := color(strings.Repeat("█", completed), "green") +
		color(strings.Repeat("░", remaining), "dim")

	return fmt.Sprintf("[%s] %d%%", bar, percent)
}
