//go:build darwin
// +build darwin

package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"net"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
	"time"
)

func rawPing(host string) float64 {
	ipAddr, err := net.ResolveIPAddr("ip4", host)
	if err != nil {
		return 0
	}

	fd, err := syscall.Socket(syscall.AF_INET, syscall.SOCK_RAW, syscall.IPPROTO_ICMP)
	if err != nil {
		return 0
	}
	defer syscall.Close(fd)

	tv := syscall.Timeval{Sec: 2, Usec: 0}
	syscall.SetsockoptTimeval(fd, syscall.SOL_SOCKET, syscall.SO_RCVTIMEO, &tv)

	var msg bytes.Buffer
	binary.Write(&msg, binary.BigEndian, uint8(8))
	binary.Write(&msg, binary.BigEndian, uint8(0))
	binary.Write(&msg, binary.BigEndian, uint16(0))
	binary.Write(&msg, binary.BigEndian, uint16(1))
	binary.Write(&msg, binary.BigEndian, uint16(1))

	checksum := checkSum(msg.Bytes())
	msg.Reset()
	binary.Write(&msg, binary.BigEndian, uint8(8))
	binary.Write(&msg, binary.BigEndian, uint8(0))
	binary.Write(&msg, binary.BigEndian, checksum)
	binary.Write(&msg, binary.BigEndian, uint16(1))
	binary.Write(&msg, binary.BigEndian, uint16(1))
	binary.Write(&msg, binary.BigEndian, uint64(time.Now().UnixNano()))

	start := time.Now()
	addr := syscall.SockaddrInet4{
		Port: 0,
		Addr: ipToArray(ipAddr.IP),
	}
	err = syscall.Sendto(fd, msg.Bytes(), 0, &addr)
	if err != nil {
		return 0
	}

	buf := make([]byte, 1024)
	_, _, err = syscall.Recvfrom(fd, buf, 0)
	elapsed := time.Since(start)

	if err != nil {
		return 0
	}

	return float64(elapsed.Milliseconds())
}

func ipToArray(ip net.IP) [4]byte {
	var ipArray [4]byte
	copy(ipArray[:], ip.To4())
	return ipArray
}

func checkSum(data []byte) uint16 {
	var sum uint32
	for i := 0; i < len(data)-1; i += 2 {
		sum += uint32(data[i])<<8 | uint32(data[i+1])
	}
	if len(data)%2 == 1 {
		sum += uint32(data[len(data)-1]) << 8
	}
	sum = (sum >> 16) + (sum & 0xffff)
	sum += sum >> 16
	return uint16(^sum)
}

func pingWithPrivileges(host string) float64 {
	script := fmt.Sprintf(`#!/bin/bash
result=$(ping -c 1 %s 2>&1 | grep -Eo 'time=[0-9.]+([[:space:]]*ms)?' | grep -Eo '[0-9.]+')
echo $result
`, host)

	tmpFile := "/tmp/amazingnetwork_ping.sh"
	os.WriteFile(tmpFile, []byte(script), 0755)
	defer os.Remove(tmpFile)

	cmd := exec.Command("sudo", "-n", "bash", tmpFile)
	output, err := cmd.Output()
	if err != nil {
		return 0
	}

	result := strings.TrimSpace(string(output))
	if result != "" {
		if latency, err := strconv.ParseFloat(result, 64); err == nil {
			return latency
		}
	}

	return 0
}
