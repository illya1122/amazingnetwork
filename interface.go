package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/eiannone/keyboard"
)

type NetworkInterface struct {
	Name    string
	Type    string
	Status  string
	IP      string
	MAC     string
	PHY     string
	Driver  string
	Chipset string
}

func selectInterfaceWithArrows() string {
	clearScreen()
	showLogo()

	interfaces := getInterfacesWithDetails()
	if len(interfaces) == 0 {
		fmt.Println(color("    No active network interfaces found!", "red"))
		fmt.Println(color("    Press any key to continue...", "dim"))
		waitForKey()
		return ""
	}

	var defaultInterface string
	var workingInterfaces []NetworkInterface

	for _, iface := range interfaces {
		if iface.Status == "up" && iface.IP != "" {
			workingInterfaces = append(workingInterfaces, iface)
			if defaultInterface == "" {
				defaultInterface = iface.Name
			}
		}
	}

	if defaultInterface != "" && len(workingInterfaces) == 1 {
		return confirmAutoSelect(interfaces, workingInterfaces[0].Name, defaultInterface)
	} else if defaultInterface != "" {
		return manualInterfaceSelection(interfaces, defaultInterface)
	} else {
		return manualInterfaceSelection(interfaces, "")
	}
}

func confirmAutoSelect(interfaces []NetworkInterface, iface string, defaultIf string) string {
	clearScreen()
	showLogo()

	fmt.Println(color("Selected interface:", "bold"), color(iface, "green"))
	fmt.Println()
	fmt.Println(color("Press Enter to confirm and start dashboard, or press ESC to reselect.", "dim"))
	fmt.Println()

	if err := keyboard.Open(); err == nil {
		keyEvents := make(chan keyboard.Key, 4)
		go func() {
			for {
				_, k, err := keyboard.GetKey()
				if err != nil {
					time.Sleep(50 * time.Millisecond)
					continue
				}
				keyEvents <- k
			}
		}()

		timeout := time.After(2 * time.Second)
		for {
			select {
			case k := <-keyEvents:
				if k == keyboard.KeyEnter {
					_ = keyboard.Close()
					return iface
				}
				if k == keyboard.KeyEsc {
					_ = keyboard.Close()
					return manualInterfaceSelection(interfaces, defaultIf)
				}
				if k == keyboard.KeyCtrlC {
					_ = keyboard.Close()
					os.Exit(0)
				}
			case <-timeout:
				_ = keyboard.Close()
				return iface
			}
		}
	} else {
		time.Sleep(2 * time.Second)
		return iface
	}
}

func manualInterfaceSelection(interfaces []NetworkInterface, defaultIf string) string {
	if err := keyboard.Open(); err != nil {
		if defaultIf != "" {
			return defaultIf
		}
		if len(interfaces) > 0 {
			return interfaces[0].Name
		}
		return ""
	}
	defer keyboard.Close()

	selected := 0

	if defaultIf != "" {
		for i, iface := range interfaces {
			if iface.Name == defaultIf {
				selected = i
				break
			}
		}
	}

	for {
		clearScreen()
		showLogo()

		fmt.Println(color("[!] Checking for conflicting processes...", "yellow"))
		checkConflictingProcesses()

		fmt.Println()
		fmt.Println(color("    Interface    IP                Working", "cyan"))
		fmt.Println(color("-----------------------------------------------------------", "cyan"))

		for i, iface := range interfaces {
			statusIcon := color("✓", "green")
			if iface.Status != "up" {
				statusIcon = color("✗", "red")
			}

			workingStr := "Not working"
			if iface.Status == "up" {
				if iface.IP != "" {
					workingStr = "Working"
				} else {
					workingStr = "No IP"
				}
			}

			if i == selected {
				fmt.Printf("▶ %s %d. %-12s %-16s %s ◀\n",
					statusIcon,
					i+1,
					color(iface.Name, "green"),
					color(iface.IP, "yellow"),
					color(workingStr, "green"))
			} else {
				fmt.Printf("  %s %d. %-12s %-16s %s\n",
					statusIcon,
					i+1,
					color(iface.Name, "white"),
					color(iface.IP, "yellow"),
					color(workingStr, "cyan"))
			}
		}

		fmt.Println()
		if defaultIf != "" {
			fmt.Println(color("Press Enter to select, arrows to navigate, 'a' for auto-select", "dim"))
		} else {
			fmt.Println(color("Press Enter to select, arrows to navigate", "dim"))
		}
		fmt.Println(color("ESC to exit, 1-9 for quick selection", "dim"))

		char, key, err := keyboard.GetKey()
		if err != nil {
			break
		}

		switch key {
		case keyboard.KeyArrowUp:
			if selected > 0 {
				selected--
			} else {
				selected = len(interfaces) - 1
			}
		case keyboard.KeyArrowDown:
			if selected < len(interfaces)-1 {
				selected++
			} else {
				selected = 0
			}
		case keyboard.KeyEnter:
			return interfaces[selected].Name
		case keyboard.KeyEsc:
			return ""
		case keyboard.KeyCtrlC:
			clearScreen()
			os.Exit(0)
		}

		switch char {
		case 'a', 'A':
			if defaultIf != "" {
				return defaultIf
			}
		case '1', '2', '3', '4', '5', '6', '7', '8', '9':
			digit := int(char - '0')
			if digit >= 1 && digit <= len(interfaces) {
				return interfaces[digit-1].Name
			}
		case 'q', 'Q':
			return ""
		}
	}

	return ""
}

func waitForKey() {
	bufio.NewReader(os.Stdin).ReadBytes('\n')
}

func getInterfacesWithDetails() []NetworkInterface {
	var ifaces []NetworkInterface

	if runtime.GOOS == "linux" {
		netIfs, _ := net.Interfaces()
		for _, ni := range netIfs {
			name := ni.Name
			if name == "lo" {
				continue
			}

			itype := "unknown"
			if _, err := os.Stat(filepath.Join("/sys/class/net", name, "wireless")); err == nil {
				itype = "wifi"
			} else if _, err := os.Stat(filepath.Join("/proc/net/wireless")); err == nil {
				itype = "wifi"
			}

			status := readOperState(name)
			ip := getIfaceIPv4(name)
			mac := ni.HardwareAddr.String()
			phy, driver, chipset := getLinuxInterfaceDetails(name)

			ifaces = append(ifaces, NetworkInterface{
				Name:    name,
				Type:    itype,
				Status:  status,
				IP:      ip,
				MAC:     mac,
				PHY:     phy,
				Driver:  driver,
				Chipset: chipset,
			})
		}
	} else if runtime.GOOS == "darwin" {
		cmd := exec.Command("networksetup", "-listallhardwareports")
		out, err := cmd.Output()
		if err == nil {
			lines := strings.Split(string(out), "\n")
			var currentDevice string
			var currentPort string
			for _, line := range lines {
				line = strings.TrimSpace(line)
				if strings.HasPrefix(line, "Device: ") {
					currentDevice = strings.TrimPrefix(line, "Device: ")
				} else if strings.HasPrefix(line, "Hardware Port: ") {
					currentPort = strings.TrimPrefix(line, "Hardware Port: ")
				}
				if currentDevice != "" && currentPort != "" {
					status, ip := getDarwinInterfaceStatus(currentDevice)
					driver, chipset := getDarwinInterfaceDetails(currentDevice)
					typeStr := "ethernet"
					if strings.Contains(strings.ToLower(currentPort), "wi-fi") || strings.Contains(strings.ToLower(currentPort), "airport") {
						typeStr = "wifi"
					}

					ifaces = append(ifaces, NetworkInterface{
						Name:    currentDevice,
						Type:    typeStr,
						Status:  status,
						IP:      ip,
						PHY:     "phy0",
						Driver:  driver,
						Chipset: chipset,
					})

					currentDevice = ""
					currentPort = ""
				}
			}
		}
	} else if runtime.GOOS == "windows" {
		cmd := exec.Command("ipconfig", "/all")
		out, err := cmd.Output()
		if err == nil {
			output := string(out)
			lines := strings.Split(output, "\n")

			var currentIface NetworkInterface
			inAdapter := false

			for _, line := range lines {
				line = strings.TrimSpace(line)

				if strings.Contains(line, "adapter") && strings.Contains(line, ":") {
					if inAdapter && currentIface.Name != "" {
						ifaces = append(ifaces, currentIface)
					}

					parts := strings.Split(line, ":")
					if len(parts) > 0 {
						currentIface = NetworkInterface{
							Name:    strings.TrimSpace(parts[0]),
							Type:    "unknown",
							Status:  "down",
							IP:      "",
							MAC:     "",
							PHY:     "",
							Driver:  "",
							Chipset: "",
						}
						inAdapter = true

						if strings.Contains(strings.ToLower(line), "wireless") ||
							strings.Contains(strings.ToLower(line), "wi-fi") ||
							strings.Contains(strings.ToLower(line), "wlan") {
							currentIface.Type = "wifi"
						} else if strings.Contains(strings.ToLower(line), "ethernet") ||
							strings.Contains(strings.ToLower(line), "lan") {
							currentIface.Type = "ethernet"
						}
					}
				}

				if inAdapter {
					if strings.Contains(line, "IPv4 Address") || strings.Contains(line, "IP Address") {
						parts := strings.Split(line, ":")
						if len(parts) > 1 {
							ip := strings.TrimSpace(parts[1])
							ip = strings.Split(ip, " ")[0]
							ip = strings.Trim(ip, "()")
							currentIface.IP = ip
							currentIface.Status = "up"
						}
					}

					if strings.Contains(line, "Physical Address") {
						parts := strings.Split(line, ":")
						if len(parts) > 1 {
							currentIface.MAC = strings.TrimSpace(parts[1])
						}
					}

					if line == "" && currentIface.Name != "" {
						ifaces = append(ifaces, currentIface)
						inAdapter = false
						currentIface = NetworkInterface{}
					}
				}
			}

			if inAdapter && currentIface.Name != "" {
				ifaces = append(ifaces, currentIface)
			}
		}
	}

	return ifaces
}

func readOperState(iface string) string {
	path := filepath.Join("/sys/class/net", iface, "operstate")
	b, err := os.ReadFile(path)
	if err != nil {
		return "down"
	}
	s := strings.TrimSpace(string(b))
	if s == "up" {
		return "up"
	}
	return "down"
}

func getIfaceIPv4(iface string) string {
	ni, err := net.InterfaceByName(iface)
	if err != nil {
		return ""
	}
	addrs, err := ni.Addrs()
	if err != nil {
		return ""
	}
	for _, a := range addrs {
		if ipnet, ok := a.(*net.IPNet); ok {
			if ipnet.IP.To4() != nil && !ipnet.IP.IsLoopback() {
				return ipnet.IP.String()
			}
		}
	}
	return ""
}

func getLinuxInterfaceDetails(iface string) (string, string, string) {
	phy := "phy0"
	driver := "unknown"
	chipset := "unknown"

	drvPath := filepath.Join("/sys/class/net", iface, "device", "driver")
	if link, err := os.Readlink(drvPath); err == nil {
		driver = filepath.Base(link)
	} else {
		cmd := exec.Command("ethtool", "-i", iface)
		out, err := cmd.Output()
		if err == nil {
			for _, line := range strings.Split(string(out), "\n") {
				if strings.HasPrefix(strings.ToLower(strings.TrimSpace(line)), "driver:") {
					parts := strings.Fields(line)
					if len(parts) >= 2 {
						driver = parts[1]
					}
				}
			}
		}
	}

	cmd := exec.Command("lspci")
	out, err := cmd.Output()
	if err == nil {
		for _, line := range strings.Split(string(out), "\n") {
			if strings.Contains(line, "Network controller") || strings.Contains(line, "Ethernet controller") {
				chipset = strings.TrimSpace(line)
				if len(chipset) > 50 {
					chipset = chipset[:47] + "..."
				}
				break
			}
		}
	}

	cmd = exec.Command("iw", "dev")
	out, err = cmd.Output()
	if err == nil {
		lines := strings.Split(string(out), "\n")
		var lastWiphy string
		for _, l := range lines {
			l = strings.TrimSpace(l)
			if strings.HasPrefix(l, "Wiphy") {
				lastWiphy = strings.Fields(l)[1]
			}
			if strings.HasPrefix(l, "Interface ") {
				parts := strings.Fields(l)
				if len(parts) >= 2 && parts[1] == iface {
					if lastWiphy != "" {
						phy = "phy" + lastWiphy
					}
					break
				}
			}
		}
	}

	return phy, driver, chipset
}

func getDarwinInterfaceStatus(iface string) (string, string) {
	status := "down"
	ip := ""
	cmd := exec.Command("ifconfig", iface)
	out, err := cmd.Output()
	if err != nil {
		return status, ip
	}
	output := string(out)
	if strings.Contains(output, "status: active") || strings.Contains(output, "UP") {
		status = "up"
	}
	for _, line := range strings.Split(output, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "inet ") && !strings.Contains(line, "127.0.0.1") {
			parts := strings.Fields(line)
			if len(parts) >= 2 {
				ip = parts[1]
				break
			}
		}
	}
	return status, ip
}

func getDarwinInterfaceDetails(iface string) (string, string) {
	driver := "unknown"
	chipset := "unknown"
	cmd := exec.Command("system_profiler", "SPNetworkDataType")
	out, err := cmd.Output()
	if err != nil {
		return driver, chipset
	}
	lines := strings.Split(string(out), "\n")
	inSection := false
	for _, line := range lines {
		l := strings.TrimSpace(line)
		if strings.Contains(l, iface) {
			inSection = true
		}
		if inSection {
			if strings.HasPrefix(l, "BSD Device Name:") {
				parts := strings.SplitN(l, ":", 2)
				if len(parts) == 2 {
					driver = strings.TrimSpace(parts[1])
				}
			}
			if strings.HasPrefix(l, "Type:") {
				parts := strings.SplitN(l, ":", 2)
				if len(parts) == 2 {
					chipset = strings.TrimSpace(parts[1])
				}
			}
			if l == "" {
				break
			}
		}
	}
	return driver, chipset
}

func checkConflictingProcesses() {
	if runtime.GOOS != "linux" {
		return
	}
	conflicting := []string{"NetworkManager", "wpa_supplicant", "avahi-daemon", "dhclient"}
	cmd := exec.Command("ps", "aux")
	out, err := cmd.Output()
	if err != nil {
		return
	}
	lines := strings.Split(string(out), "\n")

	found := false
	for _, line := range lines {
		for _, proc := range conflicting {
			if strings.Contains(line, proc) && !strings.Contains(line, "grep") {
				parts := strings.Fields(line)
				pid := "?"
				if len(parts) >= 2 {
					pid = parts[1]
				}
				fmt.Printf("%s %s (PID %s)\n", color("[!]", "red"), color(proc+":", "yellow"), color(pid, "cyan"))
				found = true
			}
		}
	}

	if found {
		fmt.Println(color("[!] If you have problems: kill -9 PID or restart tool", "yellow"))
	}
}
