package main

import (
	"sync"
	"time"
)

type NetworkDevice struct {
	IP       string
	Hostname string
	MAC      string
	Status   string
}

type DashboardData struct {
	Interface   string
	RefreshRate int

	PingActive  bool
	PingTarget  string
	PingResults []float64
	PingAvg     float64

	RouterPingActive  bool
	RouterIP          string
	RouterPingResults []float64
	RouterPingAvg     float64

	PingMu      sync.Mutex
	PingRunning bool

	PingDelay time.Duration

	ScanActive bool
	Devices    []NetworkDevice

	ScanMu         sync.Mutex
	ScanRunning    bool
	ScanInProgress bool

	ScanInterval time.Duration

	InternalIP   string
	ExternalIP   string
	NetworkRange string

	LastUpdate time.Time
	LastScan   time.Time

	ScanRequest chan struct{}
}
