package main

import (
	"fmt"
	"os"
	"time"

	"github.com/eiannone/keyboard"
)

type keyEvent struct {
	char rune
	key  keyboard.Key
	err  error
}

func println(s string) {
	os.Stdout.WriteString(s + "\n")
}

func printf(format string, args ...interface{}) {
	fmt.Fprintf(os.Stdout, format, args...)
}

func runDashboardWithKeyboard(iface string) {
	data := &DashboardData{
		Interface:         iface,
		RefreshRate:       2,
		PingActive:        true,
		PingTarget:        "8.8.8.8",
		RouterPingActive:  true,
		RouterIP:          "",
		PingResults:       []float64{},
		RouterPingResults: []float64{},
		ScanActive:        true,
		Devices:           []NetworkDevice{},
		InternalIP:        "",
		ExternalIP:        "",
		NetworkRange:      "",
		LastUpdate:        time.Now(),
		PingDelay:         200 * time.Millisecond,
		ScanInterval:      10 * time.Second,
		ScanRequest:       make(chan struct{}, 1),
	}

	go data.scanLoop()

	go func() {
		time.Sleep(1 * time.Second)
		if data.InternalIP != "" && data.InternalIP != "Unknown" {
			data.RouterIP = getRouterIP(data.InternalIP)
		}
	}()

	data.updateNetworkInfo()
	go data.updatePing()

	go func() {
		t := time.NewTicker(30 * time.Second)
		defer t.Stop()
		for range t.C {
			data.updateNetworkInfo()
		}
	}()

	if err := keyboard.Open(); err != nil {
		return
	}
	defer keyboard.Close()

	keyEvents := make(chan keyEvent, 16)
	go func() {
		for {
			char, key, err := keyboard.GetKey()
			keyEvents <- keyEvent{char: char, key: key, err: err}
			if err != nil {
				time.Sleep(50 * time.Millisecond)
			}
		}
	}()

	refreshTicker := time.NewTicker(time.Duration(data.RefreshRate) * time.Second)
	defer refreshTicker.Stop()

	data.renderDashboard()

	for {
		select {
		case <-refreshTicker.C:
			data.renderDashboard()

			if time.Since(data.LastUpdate) > 30*time.Second {
				data.updateNetworkInfo()
			}

		case ev := <-keyEvents:
			if ev.err != nil {
				continue
			}

			char := ev.char
			key := ev.key

			switch key {
			case keyboard.KeyF1:
				data.updateNetworkInfo()
				data.renderDashboard()
			case keyboard.KeyF2:
				data.startScanOnce()
				data.renderDashboard()
			case keyboard.KeyF3:
				data.PingActive = !data.PingActive
				data.renderDashboard()
			case keyboard.KeyF4:
				data.ScanActive = !data.ScanActive
				data.renderDashboard()
			case keyboard.KeyF5:
				data.RouterPingActive = !data.RouterPingActive
				data.renderDashboard()
			case keyboard.KeyF6:
				toggleLanguage()
				data.renderDashboard()
			case keyboard.KeyEsc:
				return
			case keyboard.KeyCtrlC:
				os.Exit(0)
			}

			switch char {
			case 'r', 'R':
				data.updateNetworkInfo()
				data.renderDashboard()
			case 'p', 'P':
				target := promptInput("\n" + t("enter_new_target") + ": ")
				if target != "" {
					data.PingTarget = target
					data.PingMu.Lock()
					data.PingResults = []float64{}
					data.PingMu.Unlock()
					data.renderDashboard()
				}
			case 'l', 'L':
				toggleLanguage()
				data.renderDashboard()
			case 't', 'T':
				fmt.Println(color("\nNetwork diagnostics temporarily disabled", "yellow"))
				time.Sleep(2 * time.Second)
				data.renderDashboard()
			}
		}
	}
}
