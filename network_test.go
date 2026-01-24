package main

import (
	"fmt"
	"net"
	"time"
)

func testNetworkConnection() {
	fmt.Println(color("\n=== NETWORK DIAGNOSTICS ===", "cyan"))

	fmt.Println(color("\n1. Local Interface:", "bold"))
	iface := getInternalIP("")
	if iface != "Unknown" {
		fmt.Printf("   IP Address: %s\n", color(iface, "green"))
		fmt.Printf("   Network: %s\n", color(getNetworkRange(iface), "cyan"))
	} else {
		fmt.Println(color("   No network connection", "red"))
	}

	fmt.Println(color("\n2. DNS Resolution:", "bold"))
	testDNS()

	fmt.Println(color("\n3. Internet Connectivity:", "bold"))
	testInternet()

	fmt.Println(color("\n4. Host Connectivity:", "bold"))
	testVariousHosts()

	fmt.Println(color("\n=== DIAGNOSTICS COMPLETE ===", "cyan"))
	time.Sleep(3 * time.Second)
}

func testDNS() {
	hosts := []string{
		"google.com",
		"cloudflare.com",
		"github.com",
	}

	allGood := true
	for _, host := range hosts {
		addrs, err := net.LookupHost(host)
		if err != nil {
			fmt.Printf("   %s: %s\n", host, color("FAILED", "red"))
			allGood = false
		} else {
			fmt.Printf("   %s: %s (%s)\n",
				host,
				color("OK", "green"),
				color(addrs[0], "dim"))
		}
		time.Sleep(100 * time.Millisecond)
	}

	if !allGood {
		fmt.Println(color("   Suggestion: Check DNS settings", "yellow"))
	}
}

func testInternet() {
	ports := []struct {
		host string
		port int
		desc string
	}{
		{"google.com", 80, "HTTP"},
		{"google.com", 443, "HTTPS"},
		{"1.1.1.1", 53, "DNS"},
		{"8.8.8.8", 53, "Google DNS"},
	}

	reachable := false
	for _, test := range ports {
		conn, err := net.DialTimeout("tcp",
			fmt.Sprintf("%s:%d", test.host, test.port),
			2*time.Second)

		if err == nil {
			conn.Close()
			fmt.Printf("   %s via %s: %s\n",
				test.host,
				test.desc,
				color("REACHABLE", "green"))
			reachable = true
		} else {
			fmt.Printf("   %s via %s: %s\n",
				test.host,
				test.desc,
				color("UNREACHABLE", "dim"))
		}
		time.Sleep(100 * time.Millisecond)
	}

	if !reachable {
		fmt.Println(color("   No internet connection detected", "red"))
	}
}

func testVariousHosts() {
	hosts := []struct {
		addr string
		desc string
	}{
		{"8.8.8.8", "Google DNS"},
		{"1.1.1.1", "Cloudflare DNS"},
		{"192.168.1.1", "Local router"},
		{"localhost", "Local machine"},
	}

	for _, host := range hosts {
		latency := pingHost(host.addr)
		if latency > 0 {
			fmt.Printf("   %s (%s): %.1f ms\n",
				host.addr,
				color(host.desc, "cyan"),
				latency)
		} else {
			fmt.Printf("   %s (%s): %s\n",
				host.addr,
				color(host.desc, "cyan"),
				color("NO RESPONSE", "red"))
		}
		time.Sleep(500 * time.Millisecond)
	}
}

func quickPingTest(host string) (bool, float64) {
	if latency := pingHostStandard(host); latency > 0 {
		return true, latency
	}

	if ok, latency := testReachable(host, 80); ok {
		return true, latency
	}

	if ok, latency := testReachable(host, 443); ok {
		return true, latency
	}

	return false, 0
}
