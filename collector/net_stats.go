package collector

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type NetStats struct {
	Interface   string
	BytesSent   uint64
	BytesRecv   uint64
	PacketsSent uint64
	PacketsRecv uint64
	ErrIn       uint64
	ErrOut      uint64
	DropIn      uint64
	DropOut     uint64
}

func GetNetStats() ([]NetStats, error) {
	file, err := os.Open("/proc/net/dev")
	if err != nil {
		return nil, fmt.Errorf("cannot open /proc/net/dev: %w", err)
	}
	defer file.Close()

	var stats []NetStats
	scanner := bufio.NewScanner(file)

	// 헤더 2줄 스킵
	scanner.Scan()
	scanner.Scan()

	for scanner.Scan() {
		line := scanner.Text()
		fields := strings.Fields(line)
		if len(fields) < 17 {
			continue
		}

		iface := strings.TrimSuffix(fields[0], ":")

		toUint64 := func(s string) uint64 {
			v, _ := strconv.ParseUint(s, 10, 64)
			return v
		}

		stats = append(stats, NetStats{
			Interface:   iface,
			BytesRecv:   toUint64(fields[1]),
			PacketsRecv: toUint64(fields[2]),
			ErrIn:       toUint64(fields[3]),
			DropIn:      toUint64(fields[4]),
			BytesSent:   toUint64(fields[9]),
			PacketsSent: toUint64(fields[10]),
			ErrOut:      toUint64(fields[11]),
			DropOut:     toUint64(fields[12]),
		})
	}

	return stats, nil
}
