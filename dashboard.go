package main

import (
	"fmt"
	"strings"
	"time"
)

func (d *DashboardData) renderDashboard() {
	clearScreen()
	showLogo()

	fmt.Println(color("📊 "+t("network_dashboard"), "bold"))
	fmt.Println(color(t("interface")+": ", "dim") + color(d.Interface, "cyan"))
	fmt.Println(color(t("last_update")+": ", "dim") + color(time.Now().Format("15:04:05"), "yellow"))
	fmt.Println(color(strings.Repeat("─", 60), "dim"))

	fmt.Println()
	fmt.Println(color("1. "+t("ip_addresses"), "bold"))
	fmt.Println(color("├─ "+t("internal_ip")+":", "dim"), color(d.InternalIP, "green"))
	fmt.Println(color("├─ "+t("external_ip")+":", "dim"), color(d.ExternalIP, "cyan"))
	fmt.Println(color("└─ "+t("network")+":", "dim"), color(d.NetworkRange, "yellow"))

	fmt.Println()
	fmt.Println(color("2. "+t("internet_ping"), "bold"))
	d.renderPingGraph(t("internet_ping"), d.PingTarget, d.PingResults, d.PingActive, "F3")

	fmt.Println()
	fmt.Println(color("3. "+t("router_ping"), "bold"))
	routerTarget := d.RouterIP
	if routerTarget == "" {
		routerTarget = t("detecting") + "..."
	}
	d.renderPingGraph(t("router_ping"), routerTarget, d.RouterPingResults, d.RouterPingActive, "F5")

	fmt.Println()
	fmt.Println(color("4. "+t("network_devices"), "bold"))

	if len(d.Devices) == 0 && d.ScanActive {
		if !d.ScanInProgress {
			go d.scanNetwork()
		} else {
			fmt.Println(color("   "+t("scanning_network"), "dim"))
		}
	}

	if !d.LastScan.IsZero() {
		fmt.Println(color("   "+t("last_scan")+": ", "dim") + color(d.LastScan.Format("15:04:05"), "cyan"))
	}

	if len(d.Devices) == 0 {
		if d.ScanActive {
			fmt.Println(color("   "+t("scanning_in_progress"), "yellow"))
			fmt.Println(color("   "+t("press_f2_rescan"), "dim"))
		} else {
			fmt.Println(color("   "+t("no_devices_found"), "dim"))
			fmt.Println(color("   "+t("press_f2_scan"), "yellow"))
		}
	} else {
		fmt.Printf("   "+t("found_devices")+": %s "+t("devices")+"\n", color(fmt.Sprintf("%d", len(d.Devices)), "green"))
		fmt.Println()

		for i, device := range d.Devices {
			if i >= 10 {
				fmt.Printf("   ... and %d "+t("more")+"\n", len(d.Devices)-10)
				break
			}

			icon := "💻"
			hostnameLower := strings.ToLower(device.Hostname)
			if strings.Contains(hostnameLower, "phone") ||
				strings.Contains(hostnameLower, "iphone") ||
				strings.Contains(hostnameLower, "android") ||
				strings.Contains(hostnameLower, "samsung") {
				icon = "📱"
			} else if strings.Contains(hostnameLower, "router") ||
				strings.Contains(hostnameLower, "gateway") ||
				strings.Contains(hostnameLower, "ap") ||
				strings.Contains(hostnameLower, "modem") {
				icon = "📡"
			} else if strings.Contains(hostnameLower, "printer") ||
				strings.Contains(hostnameLower, "print") {
				icon = "🖨️"
			}

			hostname := device.Hostname
			if hostname == device.IP || hostname == "" {
				hostname = t("unknown_device")
			}

			fmt.Printf("   %s %-15s ", icon, color(device.IP, "cyan"))
			fmt.Printf("%s ", color(hostname, "white"))

			if device.MAC != "" {
				fmt.Printf("(%s)", color(device.MAC, "dim"))
			}
			fmt.Println()
		}
	}

	fmt.Println()
	fmt.Println(color("5. "+t("status"), "bold"))
	fmt.Printf("   "+t("internet_ping")+": %s", color(fmt.Sprintf("%v", d.PingActive), map[bool]string{true: "green", false: "red"}[d.PingActive]))
	fmt.Printf("   "+t("router_ping")+": %s", color(fmt.Sprintf("%v", d.RouterPingActive), map[bool]string{true: "green", false: "red"}[d.RouterPingActive]))
	fmt.Printf("   "+t("scan")+": %s", color(fmt.Sprintf("%v", d.ScanActive), map[bool]string{true: "green", false: "red"}[d.ScanActive]))
	fmt.Println()

	fmt.Println()
	fmt.Println(color(strings.Repeat("─", 60), "dim"))
	fmt.Println(color(t("controls")+":", "dim"))
	fmt.Println(color("  F1: "+t("refresh_ip")+"  F2: "+t("rescan_network")+"  F3: "+t("toggle_internet_ping")+"  F5: "+t("toggle_router_ping"), "dim"))
	fmt.Println(color("  R: "+t("refresh_all")+"  P: "+t("change_ping_target")+"  ESC: "+t("back_to_menu"), "dim"))
	fmt.Println(color("  "+t("auto_refresh")+": every 2 seconds", "dim"))
}

func (d *DashboardData) renderPingGraph(title, target string, results []float64, active bool, toggleKey string) {
	if active {
		if len(results) > 0 {
			lastPing := results[len(results)-1]

			fmt.Println(color("   "+t("target")+": ", "dim") + color(target, "cyan"))

			if lastPing > 0 {
				avg, min, max := getPingStats(results)

				fmt.Printf("   "+t("last_ping")+": %.1f ms | "+t("avg_ping")+": %.1f ms\n", lastPing, avg)
				fmt.Printf("   "+t("min_ping")+": %.1f ms | "+t("max_ping")+": %.1f ms\n", min, max)
				fmt.Printf("   "+t("samples")+": %d\n", len(results))

				status := color("● "+t("online"), "green")
				statusText := t("good")
				barColor := "green"

				if title == t("internet_ping") {
					if lastPing > 500 {
						status = color("● "+t("high_ping"), "red")
						statusText = t("poor")
						barColor = "red"
					} else if lastPing > 100 {
						status = color("● "+t("slow"), "yellow")
						statusText = t("slow_status")
						barColor = "yellow"
					}
				} else {
					if lastPing > 100 {
						status = color("● "+t("high_latency"), "red")
						statusText = t("poor")
						barColor = "red"
					} else if lastPing > 50 {
						status = color("● "+t("slow"), "yellow")
						statusText = t("slow_status")
						barColor = "yellow"
					}
				}

				barWidth := 20
				maxPing := 500.0
				if title == t("router_ping") {
					maxPing = 200.0
				}

				percent := int((lastPing / maxPing) * 100)
				if percent > 100 {
					percent = 100
				}
				if percent < 5 && lastPing > 0 {
					percent = 5
				}

				completed := (percent * barWidth) / 100
				remaining := barWidth - completed

				if percent > 70 {
					barColor = "yellow"
				}
				if percent > 90 {
					barColor = "red"
				}

				bar := color(strings.Repeat("█", completed), barColor) +
					color(strings.Repeat("░", remaining), "dim")

				fmt.Printf("   %s [%s] %s\n", status, bar, statusText)

			} else {
				fmt.Println(color("   ● "+t("offline_no_response"), "red"))

				if title == t("internet_ping") {
					fmt.Println(color("   "+t("suggestions")+":", "dim"))
					fmt.Println(color("   - "+t("check_internet"), "dim"))
					fmt.Println(color("   - "+t("try_different_target"), "dim"))
					fmt.Println(color("   - "+t("firewall_block"), "dim"))
				} else {
					fmt.Println(color("   "+t("suggestions")+":", "dim"))
					fmt.Println(color("   - "+t("router_down"), "dim"))
					fmt.Println(color("   - "+t("check_lan_cable"), "dim"))
					fmt.Println(color("   - "+t("wrong_router_ip"), "dim"))
				}
			}
		} else {
			fmt.Println(color("   "+t("target")+": ", "dim") + color(target, "cyan"))
			fmt.Println(color("   "+t("initializing_ping"), "yellow"))
			fmt.Println(color("   "+t("waiting_response"), "dim"))
		}
	} else {
		fmt.Println(color("   "+t("ping_disabled"), "yellow"))
		fmt.Printf("   "+t("press_to_enable")+" %s "+t("to_enable")+"\n", color(toggleKey, "dim"))
	}
}

func (d *DashboardData) updateNetworkInfo() {
	d.InternalIP = getInternalIP(d.Interface)

	if d.ExternalIP == "" || d.ExternalIP == "Unknown" || time.Since(d.LastUpdate) > 5*time.Minute {
		d.ExternalIP = getExternalIP()
	}

	if d.InternalIP != "Unknown" {
		d.NetworkRange = getNetworkRange(d.InternalIP)
		if d.RouterIP == "" {
			d.RouterIP = getRouterIP(d.InternalIP)
		}
	} else {
		d.NetworkRange = "Unknown"
	}

	d.LastUpdate = time.Now()
}
