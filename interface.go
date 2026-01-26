package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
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

func selectInterfaceManual() string {
	clearScreen()
	showLogo()

	interfaces := getInterfacesWithDetails()
	if len(interfaces) == 0 {
		fmt.Println(color(t("no_interfaces_found"), "red"))
		fmt.Print(color(t("press_enter_to_exit"), "dim"))
		var discard string
		fmt.Scanln(&discard)
		os.Exit(0)
	}

	var upInterfaces []NetworkInterface
	var downInterfaces []NetworkInterface
	for _, iface := range interfaces {
		if iface.Status == "up" && iface.IP != "" {
			upInterfaces = append(upInterfaces, iface)
		} else {
			downInterfaces = append(downInterfaces, iface)
		}
	}

	fmt.Println(color(t("available_interfaces"), "cyan"))
	fmt.Println()

	allInterfaces := append(upInterfaces, downInterfaces...)
	for i, iface := range allInterfaces {
		statusIcon := "○"
		iconColor := "red"
		if iface.Status == "up" && iface.IP != "" {
			statusIcon = "●"
			iconColor = "green"
		} else if iface.Status == "up" {
			iconColor = "yellow"
		}

		fmt.Printf("  %s %d. %-8s  ",
			color(statusIcon, iconColor),
			i+1,
			color(iface.Name, "white"))

		if iface.IP != "" {
			fmt.Printf("%s", color(iface.IP, "yellow"))
			fmt.Printf("  (%s)", color(iface.Name, "dim"))
		} else {
			fmt.Printf("%s", color("no ip", "red"))
			if iface.Type != "unknown" {
				fmt.Printf("  %s", color(iface.Type, "dim"))
			}
		}
		fmt.Println()
	}
	fmt.Println()

	fmt.Println(color(t("interface_options"), "cyan"))
	fmt.Printf("%s", color("  [1-"+strconv.Itoa(len(allInterfaces))+"] ", "dim"))
	fmt.Println(color(t("select_by_number"), "dim"))
	fmt.Println(color("  [name] ", "dim") + color(t("enter_interface_name"), "dim"))
	fmt.Println(color("  [q]    ", "dim") + color(t("quit"), "dim"))
	fmt.Println()

	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Print(color(t("select")+": ", "cyan"))
		input, err := reader.ReadString('\n')
		if err != nil {
			if err.Error() == "EOF" {
				os.Exit(0)
			}
			fmt.Println(color("Ошибка ввода: "+err.Error(), "red"))
			continue
		}

		input = strings.TrimSpace(input)

		if input == "" {
			continue
		}

		lc := strings.ToLower(input)
		if lc == "q" || lc == "quit" || lc == "exit" {
			os.Exit(0)
		}

		if num, err := strconv.Atoi(input); err == nil {
			if num < 1 || num > len(allInterfaces) {
				fmt.Println(color(t("invalid_number"), "red"))
				continue
			}
			selectedIface := allInterfaces[num-1].Name
			fmt.Println(color("Выбран интерфейс: "+selectedIface, "green"))
			return selectedIface
		}

		for _, iface := range allInterfaces {
			if iface.Name == input || strings.EqualFold(iface.Name, input) {
				fmt.Println(color("Выбран интерфейс: "+iface.Name, "green"))
				return iface.Name
			}
		}

		fmt.Println(color(t("interface_not_found"), "red"))
		fmt.Print(color(t("available")+": ", "dim"))
		var names []string
		for _, iface := range allInterfaces {
			names = append(names, iface.Name)
		}
		fmt.Println(strings.Join(names, ", "))
		fmt.Println()
	}
}

func getInterfacesWithDetails() []NetworkInterface {
	var ifaces []NetworkInterface

	if runtime.GOOS == "darwin" {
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
		return ifaces
	}

	if runtime.GOOS == "windows" {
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
		return ifaces
	}

	netIfs, err := net.Interfaces()
	if err == nil {
		for _, ni := range netIfs {
			name := ni.Name
			if name == "lo" {
				continue
			}
			iface := buildIfaceFromName(name, ni.HardwareAddr.String())
			ifaces = append(ifaces, iface)
		}
		if len(ifaces) > 0 {
			return ifaces
		}
	} else {
		fmt.Fprintln(os.Stderr, "warning: net.Interfaces error:", err)
	}

	if names, err := readIfacesFromProcNetDev(); err == nil && len(names) > 0 {
		for _, name := range names {
			if name == "lo" {
				continue
			}
			iface := buildIfaceFromName(name, "")
			ifaces = append(ifaces, iface)
		}
		if len(ifaces) > 0 {
			return ifaces
		}
	} else {
		if err != nil {
			fmt.Fprintln(os.Stderr, "warning: reading /proc/net/dev failed:", err)
		}
	}

	if ifacesFromCmd := getInterfacesFromCommands(); len(ifacesFromCmd) > 0 {
		for _, iface := range ifacesFromCmd {
			ifaces = append(ifaces, iface)
		}
		return ifaces
	}

	return ifaces
}

func buildIfaceFromName(name, mac string) NetworkInterface {
	itype := "unknown"
	if isIfaceInProcWireless(name) {
		itype = "wifi"
	}
	status := readOperState(name)
	ip := getIfaceIPv4(name)
	if mac == "" {
		mac = getIfaceMAC(name)
	}
	phy, driver, chipset := getLinuxInterfaceDetails(name)
	return NetworkInterface{
		Name:    name,
		Type:    itype,
		Status:  status,
		IP:      ip,
		MAC:     mac,
		PHY:     phy,
		Driver:  driver,
		Chipset: chipset,
	}
}

func getIfaceMAC(iface string) string {
	if out, err := exec.Command("ip", "link", "show", "dev", iface).Output(); err == nil {
		for _, line := range strings.Split(string(out), "\n") {
			line = strings.TrimSpace(line)
			if strings.Contains(line, "link/ether") {
				parts := strings.Fields(line)
				for i, p := range parts {
					if p == "link/ether" && i+1 < len(parts) {
						return parts[i+1]
					}
				}
			}
		}
	}
	if b, err := os.ReadFile(filepath.Join("/sys/class/net", iface, "address")); err == nil {
		return strings.TrimSpace(string(b))
	}
	return ""
}

func getIfaceIPv4(iface string) string {
	if ni, err := net.InterfaceByName(iface); err == nil {
		if addrs, err := ni.Addrs(); err == nil {
			for _, a := range addrs {
				if ipnet, ok := a.(*net.IPNet); ok {
					if ip := ipnet.IP; ip != nil && ip.To4() != nil && !ip.IsLoopback() {
						return ip.String()
					}
				}
			}
		}
	}

	if out, err := exec.Command("ip", "addr", "show", "dev", iface).Output(); err == nil {
		for _, line := range strings.Split(string(out), "\n") {
			line = strings.TrimSpace(line)
			if strings.HasPrefix(line, "inet ") {
				parts := strings.Fields(line)
				if len(parts) >= 2 {
					ipCidr := parts[1]
					ip := strings.Split(ipCidr, "/")[0]
					if ip != "127.0.0.1" {
						return ip
					}
				}
			}
		}
	}

	if out, err := exec.Command("ifconfig", iface).Output(); err == nil {
		lines := strings.Split(string(out), "\n")
		var currentIface string

		for _, line := range lines {
			line = strings.TrimSpace(line)
			if parts := strings.Fields(line); len(parts) > 0 && strings.HasSuffix(parts[0], ":") {
				currentIface = strings.TrimSuffix(parts[0], ":")
			}

			if currentIface == iface {
				if strings.Contains(line, "inet addr:") {
					parts := strings.Split(line, "inet addr:")
					if len(parts) >= 2 {
						ip := strings.Fields(parts[1])[0]
						if ip != "127.0.0.1" {
							return ip
						}
					}
				}
				if strings.HasPrefix(line, "inet ") {
					parts := strings.Fields(line)
					if len(parts) >= 2 {
						ip := parts[1]
						if ip != "127.0.0.1" {
							return ip
						}
					}
				}
			}
		}
	}

	if ip := getIPFromGlobalCommandOutput(iface); ip != "" {
		return ip
	}

	return ""
}

func getIPFromGlobalCommandOutput(targetIface string) string {
	cmd := exec.Command("ip", "-4", "-o", "addr", "show")
	out, err := cmd.Output()
	if err != nil {
		out, _ = exec.Command("ifconfig").Output()
		lines := strings.Split(string(out), "\n")
		var currentIface string
		for _, line := range lines {
			if parts := strings.Fields(line); len(parts) > 0 && strings.HasSuffix(parts[0], ":") {
				currentIface = strings.TrimSuffix(parts[0], ":")
			}
			if currentIface == targetIface && strings.Contains(line, "inet ") {
				parts := strings.Fields(line)
				if len(parts) > 1 {
					ip := parts[1]
					if ip != "127.0.0.1" {
						return ip
					}
				}
			}
		}
	} else {
		lines := strings.Split(string(out), "\n")
		for _, line := range lines {
			parts := strings.Fields(line)
			if len(parts) >= 4 {
				iface := parts[1]
				if iface == targetIface {
					addr := strings.Split(parts[3], "/")[0]
					if addr != "127.0.0.1" {
						return addr
					}
				}
			}
		}
	}
	return ""
}

func getInterfacesFromCommands() []NetworkInterface {
	var ifaces []NetworkInterface
	seen := make(map[string]bool)

	cmd := exec.Command("ip", "-4", "-o", "addr", "show")
	out, err := cmd.Output()
	if err == nil {
		lines := strings.Split(string(out), "\n")
		for _, line := range lines {
			parts := strings.Fields(line)
			if len(parts) >= 4 {
				iface := parts[1]
				if iface == "" || iface == "lo" || seen[iface] {
					continue
				}
				seen[iface] = true
				addr := strings.Split(parts[3], "/")[0]
				if addr != "127.0.0.1" {
					ifaces = append(ifaces, buildIfaceFromName(iface, ""))
				}
			}
		}
		if len(ifaces) > 0 {
			return ifaces
		}
	}

	out, _ = exec.Command("ifconfig").Output()
	lines := strings.Split(string(out), "\n")
	var currentIface string

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if parts := strings.Fields(line); len(parts) > 0 && strings.HasSuffix(parts[0], ":") {
			currentIface = strings.TrimSuffix(parts[0], ":")
			if currentIface == "lo" || seen[currentIface] {
				continue
			}
			seen[currentIface] = true
		}

		if currentIface != "" && currentIface != "lo" && !seen[currentIface+"_processed"] {
			if strings.Contains(line, "inet ") {
				parts := strings.Fields(line)
				if len(parts) > 1 {
					ip := parts[1]
					if ip != "127.0.0.1" && ip != "" {
						ip = strings.Split(ip, "/")[0]
						iface := buildIfaceFromName(currentIface, "")
						iface.IP = ip
						ifaces = append(ifaces, iface)
						seen[currentIface+"_processed"] = true
					}
				}
			}
		}
	}

	return ifaces
}

func readIfacesFromProcNetDev() ([]string, error) {
	data, err := os.ReadFile("/proc/net/dev")
	if err != nil {
		return nil, err
	}
	var names []string
	lines := strings.Split(string(data), "\n")
	for _, l := range lines {
		l = strings.TrimSpace(l)
		if l == "" || strings.HasPrefix(l, "Inter-") || strings.HasPrefix(l, "face") {
			continue
		}
		if idx := strings.Index(l, ":"); idx != -1 {
			name := strings.TrimSpace(l[:idx])
			if name != "" {
				names = append(names, name)
			}
		}
	}
	return names, nil
}

func isIfaceInProcWireless(iface string) bool {
	data, err := os.ReadFile("/proc/net/wireless")
	if err != nil {
		return false
	}
	lines := strings.Split(string(data), "\n")
	for _, l := range lines {
		l = strings.TrimSpace(l)
		if strings.HasPrefix(l, iface+":") {
			return true
		}
	}
	return false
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
	lines := strings.Split(output, "\n")
	for _, line := range lines {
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
