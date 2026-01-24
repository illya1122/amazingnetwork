package main

import (
	"context"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"
)

func getRouterIP(internalIP string) string {
	if internalIP == "Unknown" {
		return "192.168.1.1"
	}

	parts := strings.Split(internalIP, ".")
	if len(parts) == 4 {
		candidates := []string{
			parts[0] + "." + parts[1] + "." + parts[2] + ".1",
			parts[0] + "." + parts[1] + "." + parts[2] + ".254",
			parts[0] + "." + parts[1] + "." + parts[2] + ".253",
			parts[0] + "." + parts[1] + "." + parts[2] + ".2",
		}

		for _, candidate := range candidates {
			if ok, _ := testReachable(candidate, 80); ok {
				return candidate
			}

			if ok, _ := testReachable(candidate, 443); ok {
				return candidate
			}

			if pingHostStandard(candidate) > 0 {
				return candidate
			}
		}

		return parts[0] + "." + parts[1] + "." + parts[2] + ".1"
	}

	return "192.168.1.1"
}

func (d *DashboardData) updatePing() {
	d.PingMu.Lock()
	if d.PingRunning {
		d.PingMu.Unlock()
		return
	}
	d.PingRunning = true
	d.PingMu.Unlock()

	if d.PingDelay == 0 {
		d.PingDelay = 200 * time.Millisecond
	}

	time.Sleep(300 * time.Millisecond)

	if d.RouterIP == "" && d.InternalIP != "" {
		d.RouterIP = getRouterIP(d.InternalIP)
	}

	for {
		if d.PingActive {
			if !isHostReachable(d.PingTarget) {
				d.PingTarget = "1.1.1.1"
			}

			latency := pingHost(d.PingTarget)

			d.PingMu.Lock()
			if latency > 0 {
				d.PingResults = append(d.PingResults, latency)
			} else {
				d.PingResults = append(d.PingResults, 0)
			}
			if len(d.PingResults) > 20 {
				d.PingResults = d.PingResults[1:]
			}
			d.PingMu.Unlock()
		}

		if d.RouterPingActive {
			if d.RouterIP == "" && d.InternalIP != "" {
				d.RouterIP = getRouterIP(d.InternalIP)
			}

			if d.RouterIP != "" {
				latency := pingHost(d.RouterIP)

				d.PingMu.Lock()
				if latency > 0 {
					d.RouterPingResults = append(d.RouterPingResults, latency)
				} else {
					d.RouterPingResults = append(d.RouterPingResults, 0)
				}
				if len(d.RouterPingResults) > 20 {
					d.RouterPingResults = d.RouterPingResults[1:]
				}
				d.PingMu.Unlock()
			}
		}

		d.updatePingStats()

		time.Sleep(d.PingDelay)
	}
}

func (d *DashboardData) updatePingStats() {
	d.PingMu.Lock()
	defer d.PingMu.Unlock()

	if len(d.PingResults) > 0 {
		var sum float64
		var count int
		for _, p := range d.PingResults {
			if p > 0 {
				sum += p
				count++
			}
		}
		if count > 0 {
			d.PingAvg = sum / float64(count)
		} else {
			d.PingAvg = 0
		}
	}

	if len(d.RouterPingResults) > 0 {
		var sum float64
		var count int
		for _, p := range d.RouterPingResults {
			if p > 0 {
				sum += p
				count++
			}
		}
		if count > 0 {
			d.RouterPingAvg = sum / float64(count)
		} else {
			d.RouterPingAvg = 0
		}
	}
}

func isHostReachable(host string) bool {
	if net.ParseIP(host) != nil {
		return true
	}

	_, err := net.LookupHost(host)
	if err == nil {
		return true
	}

	conn, err := net.DialTimeout("tcp", net.JoinHostPort(host, "80"), 2*time.Second)
	if err == nil {
		conn.Close()
		return true
	}

	return false
}

func pingHost(host string) float64 {
	if net.ParseIP(host) == nil {
		_, err := net.LookupHost(host)
		if err != nil {
			return 0
		}
	}

	if runtime.GOOS == "darwin" {
		return pingHostMacOS(host)
	}

	return pingHostStandard(host)
}

func pingHostMacOS(host string) float64 {
	if latency := pingHostStandard(host); latency > 0 {
		return latency
	}

	ports := []int{80, 443, 53}
	for _, port := range ports {
		if ok, latency := testReachable(host, port); ok {
			return latency
		}
	}

	if os.Geteuid() == 0 {
		if latency := rawPing(host); latency > 0 {
			return latency
		}
	}

	if latency := pingWithPrivileges(host); latency > 0 {
		return latency
	}

	if hasCommand("fping") {
		return fpingHost(host)
	}

	return 0
}

func pingHostStandard(host string) float64 {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	var cmd *exec.Cmd
	var args []string

	switch runtime.GOOS {
	case "windows":
		args = []string{"-n", "1", host}
		cmd = exec.CommandContext(ctx, "ping", args...)
	default:
		args = []string{"-c", "1", host}
		cmd = exec.CommandContext(ctx, "ping", args...)
	}

	output, err := cmd.CombinedOutput()
	if err != nil {
		return 0
	}

	out := string(output)
	reMs := regexp.MustCompile(`(?i)time[=<]?\s*([\d\.]+)\s*ms`)
	if matches := reMs.FindStringSubmatch(out); len(matches) > 1 {
		if latency, err := strconv.ParseFloat(matches[1], 64); err == nil {
			return latency
		}
	}

	re := regexp.MustCompile(`(?i)time[=<]?\s*([\d\.]+)`)
	if matches := re.FindStringSubmatch(out); len(matches) > 1 {
		if latency, err := strconv.ParseFloat(matches[1], 64); err == nil {
			return latency
		}
	}

	if strings.Contains(out, "bytes from") || strings.Contains(strings.ToLower(out), "ttl=") {
		return 1.0
	}

	return 0
}

func hasCommand(cmd string) bool {
	var checkCmd *exec.Cmd
	if runtime.GOOS == "windows" {
		checkCmd = exec.Command("where", cmd)
	} else {
		checkCmd = exec.Command("which", cmd)
	}

	err := checkCmd.Run()
	return err == nil
}

func fpingHost(host string) float64 {
	cmd := exec.Command("fping", "-c", "1", "-t", "1000", host)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return 0
	}

	out := string(output)
	re := regexp.MustCompile(`(\d+\.\d+)/(\d+\.\d+)/(\d+\.\d+)`)
	if m := re.FindStringSubmatch(out); len(m) > 2 {
		if v, err := strconv.ParseFloat(m[2], 64); err == nil {
			return v
		}
	}

	return 0
}

func getInternalIP(iface string) string {
	if iface != "" {
		ni, err := net.InterfaceByName(iface)
		if err == nil {
			addrs, err := ni.Addrs()
			if err == nil {
				for _, addr := range addrs {
					if ipnet, ok := addr.(*net.IPNet); ok && !ipnet.IP.IsLoopback() {
						if ipnet.IP.To4() != nil {
							return ipnet.IP.String()
						}
					}
				}
			}
		}
	}

	interfaces, err := net.Interfaces()
	if err != nil {
		return "Unknown"
	}

	for _, i := range interfaces {
		if i.Flags&net.FlagLoopback != 0 || i.Flags&net.FlagUp == 0 {
			continue
		}

		addrs, err := i.Addrs()
		if err != nil {
			continue
		}

		for _, addr := range addrs {
			if ipnet, ok := addr.(*net.IPNet); ok && !ipnet.IP.IsLoopback() {
				if ipnet.IP.To4() != nil {
					return ipnet.IP.String()
				}
			}
		}
	}

	return "Unknown"
}

func getExternalIP() string {
	client := &http.Client{Timeout: 5 * time.Second}

	services := []string{
		"http://api.ipify.org",
		"http://icanhazip.com",
		"http://ifconfig.me/ip",
		"http://ipecho.net/plain",
		"http://checkip.amazonaws.com",
	}

	for _, service := range services {
		resp, err := client.Get(service)
		if err != nil {
			continue
		}

		if resp.StatusCode == 200 {
			defer resp.Body.Close()
			body, err := io.ReadAll(resp.Body)
			if err != nil {
				continue
			}

			ip := strings.TrimSpace(string(body))
			if net.ParseIP(ip) != nil {
				return ip
			}
		}
		resp.Body.Close()
	}

	resolver := &net.Resolver{
		PreferGo: true,
		Dial: func(ctx context.Context, network, address string) (net.Conn, error) {
			d := net.Dialer{
				Timeout: 5 * time.Second,
			}
			return d.DialContext(ctx, "udp", "resolver1.opendns.com:53")
		},
	}

	ips, err := resolver.LookupHost(context.Background(), "myip.opendns.com")
	if err == nil && len(ips) > 0 {
		return ips[0]
	}

	return "Unknown"
}

func getNetworkRange(ip string) string {
	if ip == "Unknown" {
		return "Unknown"
	}

	parts := strings.Split(ip, ".")
	if len(parts) == 4 {
		return parts[0] + "." + parts[1] + "." + parts[2] + ".0/24"
	}

	return "Unknown"
}

func getPingStats(pings []float64) (float64, float64, float64) {
	if len(pings) == 0 {
		return 0, 0, 0
	}

	var sum float64
	var count int
	min := 9999.0
	max := 0.0

	for _, p := range pings {
		if p > 0 {
			sum += p
			count++
			if p < min {
				min = p
			}
			if p > max {
				max = p
			}
		}
	}

	if count == 0 {
		return 0, 0, 0
	}

	return sum / float64(count), min, max
}

func testReachable(host string, port int) (bool, float64) {
	start := time.Now()
	conn, err := net.DialTimeout("tcp", net.JoinHostPort(host, strconv.Itoa(port)), 2*time.Second)
	if err != nil {
		return false, 0
	}
	defer conn.Close()
	return true, float64(time.Since(start).Milliseconds())
}
