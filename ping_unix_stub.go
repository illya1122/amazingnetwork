//go:build !darwin && !windows
// +build !darwin,!windows

package main

func rawPing(host string) float64 {
	return 0
}

func pingWithPrivileges(host string) float64 {
	return 0
}
