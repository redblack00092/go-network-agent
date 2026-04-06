package collector

import (
	"sync/atomic"

	"github.com/google/gopacket"
	"github.com/google/gopacket/layers"
	"github.com/google/gopacket/pcap"
)

type PacketCounter struct {
	TCP   atomic.Uint64
	UDP   atomic.Uint64
	Other atomic.Uint64
}

func (pc *PacketCounter) Start(iface string) error {
	handle, err := pcap.OpenLive(iface, 1600, true, pcap.BlockForever)
	if err != nil {
		return err
	}

	go func() {
		defer handle.Close()
		source := gopacket.NewPacketSource(handle, handle.LinkType())
		for packet := range source.Packets() {
			if packet.Layer(layers.LayerTypeTCP) != nil {
				pc.TCP.Add(1)
			} else if packet.Layer(layers.LayerTypeUDP) != nil {
				pc.UDP.Add(1)
			} else {
				pc.Other.Add(1)
			}
		}
	}()

	return nil
}
