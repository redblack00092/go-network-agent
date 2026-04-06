package main

import (
	"log"
	"network-agent/collector"
	"network-agent/exporter"
)

func main() {
	iface := "ens5"

	counter := &collector.PacketCounter{}
	if err := counter.Start(iface); err != nil {
		log.Printf("패킷 캡처 시작 실패: %v", err)
	}

	exp := exporter.NewExporter(counter)
	exp.Register()
	exp.Start("9100")
}
