package main

import (
	"bufio"
	"os/exec"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"
)

func (d *DashboardData) scanLoop() {
	ticker := time.NewTicker(d.ScanInterval)
	defer ticker.Stop()

	for {
		if !d.ScanActive {
			select {
			case <-ticker.C:
			case <-d.ScanRequest:
			}
			continue
		}

		select {
		case <-ticker.C:
		case <-d.ScanRequest:
		}

		d.scanNetwork()
	}
}

func (d *DashboardData) startScanOnce() {
	if !d.ScanActive {
		return
	}

	select {
	case d.ScanRequest <- struct{}{}:
	default:
	}
}

func (d *DashboardData) scanNetwork() {
	d.ScanMu.Lock()
	if d.ScanRunning {
		d.ScanMu.Unlock()
		return
	}
	d.ScanRunning = true
	d.ScanMu.Unlock()

	devices := scanLocalNetwork(d.InternalIP)

	d.ScanMu.Lock()
	d.Devices = devices
	d.LastScan = time.Now()
	d.ScanRunning = false
	d.ScanMu.Unlock()
}

func scanLocalNetwork(ip string) []NetworkDevice {
	var devices []NetworkDevice

	if ip == "Unknown" {
		return devices
	}

	parts := strings.Split(ip, ".")
	if len(parts) != 4 {
		return devices
	}

	network := parts[0] + "." + parts[1] + "." + parts[2] + ".0/24"

	if hasNmap() {
		return scanWithNmap(network)
	} else {
		return simplePingScan(ip)
	}
}

func hasNmap() bool {
	cmd := exec.Command("which", "nmap")
	if runtime.GOOS == "windows" {
		cmd = exec.Command("where", "nmap")
	}

	err := cmd.Run()
	return err == nil
}

func scanWithNmap(network string) []NetworkDevice {
	var devices []NetworkDevice

	cmd := exec.Command("nmap", "-sn", "-T4", network)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return devices
	}

	if err := cmd.Start(); err != nil {
		return devices
	}

	scanner := bufio.NewScanner(stdout)

	var currentIP string
	var currentHostname string
	var currentMAC string

	for scanner.Scan() {
		line := scanner.Text()

		if strings.Contains(line, "Nmap scan report for") {
			parts := strings.Fields(line)

			if len(parts) >= 6 {
				lastPart := parts[len(parts)-1]

				if strings.HasPrefix(lastPart, "(") && strings.HasSuffix(lastPart, ")") {
					currentIP = strings.Trim(lastPart, "()")
					currentHostname = strings.Join(parts[4:len(parts)-1], " ")
				} else {
					currentIP = lastPart
					currentHostname = currentIP
				}
			}
		}

		if strings.Contains(line, "MAC Address:") {
			parts := strings.Fields(line)
			if len(parts) >= 3 {
				currentMAC = parts[2]
			}
		}

		if strings.Contains(line, "Host is up") && currentIP != "" {
			found := false
			for _, dev := range devices {
				if dev.IP == currentIP {
					found = true
					break
				}
			}

			if !found {
				if currentMAC == "" {
					currentMAC = getMAC(currentIP)
				}

				devices = append(devices, NetworkDevice{
					IP:       currentIP,
					Hostname: currentHostname,
					MAC:      currentMAC,
					Status:   "up",
				})
			}

			currentIP = ""
			currentHostname = ""
			currentMAC = ""
		}
	}

	cmd.Wait()
	return devices
}

func simplePingScan(ip string) []NetworkDevice {
	var devices []NetworkDevice

	baseIP := strings.Join(strings.Split(ip, ".")[:3], ".")

	for i := 1; i <= 254; i++ {
		targetIP := baseIP + "." + strconv.Itoa(i)

		if isHostAlive(targetIP) {
			hostname := getHostname(targetIP)
			mac := getMAC(targetIP)

			devices = append(devices, NetworkDevice{
				IP:       targetIP,
				Hostname: hostname,
				MAC:      mac,
				Status:   "up",
			})
		}
	}

	return devices
}

func isHostAlive(ip string) bool {
	var cmd *exec.Cmd

	if runtime.GOOS == "windows" {
		cmd = exec.Command("ping", "-n", "1", "-w", "300", ip)
	} else {
		cmd = exec.Command("ping", "-c", "1", "-W", "1", ip)
	}

	cmd.Stdout = nil
	cmd.Stderr = nil

	err := cmd.Run()
	return err == nil
}

func getHostname(ip string) string {
	commands := [][]string{
		{"nslookup", ip},
		{"host", ip},
		{"dig", "-x", ip, "+short"},
	}

	for _, cmdArgs := range commands {
		cmd := exec.Command(cmdArgs[0], cmdArgs[1:]...)
		out, err := cmd.Output()
		if err == nil {
			output := strings.TrimSpace(string(out))

			lines := strings.Split(output, "\n")
			for _, line := range lines {
				line = strings.TrimSpace(line)

				if strings.Contains(line, "name = ") {
					parts := strings.Split(line, "name = ")
					if len(parts) > 1 {
						hostname := strings.TrimSpace(parts[1])
						return strings.TrimSuffix(hostname, ".")
					}
				}

				if strings.Contains(line, "domain name pointer") {
					parts := strings.Fields(line)
					if len(parts) > 0 {
						return strings.TrimSuffix(parts[len(parts)-1], ".")
					}
				}

				if !strings.Contains(line, ".") && line != "" && line != ip {
					return line
				}
			}
		}
	}

	return ip
}

func getMAC(ip string) string {
	if runtime.GOOS == "linux" {
		cmd := exec.Command("arp", "-n", ip)
		out, err := cmd.Output()
		if err == nil {
			lines := strings.Split(string(out), "\n")
			for _, line := range lines {
				if strings.Contains(line, ip) && !strings.Contains(line, "incomplete") {
					fields := strings.Fields(line)
					if len(fields) >= 3 {
						return fields[2]
					}
				}
			}
		}
	} else if runtime.GOOS == "darwin" {
		cmd := exec.Command("arp", "-a")
		out, err := cmd.Output()
		if err == nil {
			lines := strings.Split(string(out), "\n")
			for _, line := range lines {
				if strings.Contains(line, " ("+ip+") ") {
					re := regexp.MustCompile(`at ([0-9a-fA-F:]+)`)
					matches := re.FindStringSubmatch(line)
					if len(matches) > 1 {
						return matches[1]
					}
				}
			}
		}
	} else if runtime.GOOS == "windows" {
		cmd := exec.Command("arp", "-a", ip)
		out, err := cmd.Output()
		if err == nil {
			lines := strings.Split(string(out), "\n")
			for _, line := range lines {
				if strings.Contains(line, ip) {
					fields := strings.Fields(line)
					if len(fields) >= 2 {
						return fields[1]
					}
				}
			}
		}
	}

	return ""
}
