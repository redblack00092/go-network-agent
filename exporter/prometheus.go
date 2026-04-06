package exporter

import (
	"log"
	"net/http"
	"time"

	"network-agent/collector"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

type Exporter struct {
	bytesSent   *prometheus.GaugeVec
	bytesRecv   *prometheus.GaugeVec
	packetsSent *prometheus.GaugeVec
	packetsRecv *prometheus.GaugeVec
	errIn       *prometheus.GaugeVec
	errOut      *prometheus.GaugeVec
	dropIn      *prometheus.GaugeVec
	dropOut     *prometheus.GaugeVec
	packetCount *prometheus.GaugeVec
	counter     *collector.PacketCounter
}

func NewExporter(counter *collector.PacketCounter) *Exporter {
	return &Exporter{
		bytesSent:   prometheus.NewGaugeVec(prometheus.GaugeOpts{Name: "go_net_bytes_sent_total", Help: "송신 바이트"}, []string{"interface"}),
		bytesRecv:   prometheus.NewGaugeVec(prometheus.GaugeOpts{Name: "go_net_bytes_recv_total", Help: "수신 바이트"}, []string{"interface"}),
		packetsSent: prometheus.NewGaugeVec(prometheus.GaugeOpts{Name: "go_net_packets_sent_total", Help: "송신 패킷"}, []string{"interface"}),
		packetsRecv: prometheus.NewGaugeVec(prometheus.GaugeOpts{Name: "go_net_packets_recv_total", Help: "수신 패킷"}, []string{"interface"}),
		errIn:       prometheus.NewGaugeVec(prometheus.GaugeOpts{Name: "go_net_errors_in_total", Help: "수신 에러"}, []string{"interface"}),
		errOut:      prometheus.NewGaugeVec(prometheus.GaugeOpts{Name: "go_net_errors_out_total", Help: "송신 에러"}, []string{"interface"}),
		dropIn:      prometheus.NewGaugeVec(prometheus.GaugeOpts{Name: "go_net_drop_in_total", Help: "수신 드롭"}, []string{"interface"}),
		dropOut:     prometheus.NewGaugeVec(prometheus.GaugeOpts{Name: "go_net_drop_out_total", Help: "송신 드롭"}, []string{"interface"}),
		packetCount: prometheus.NewGaugeVec(prometheus.GaugeOpts{Name: "go_captured_packet_count_total", Help: "캡처 패킷"}, []string{"protocol"}),
		counter:     counter,
	}
}

func (e *Exporter) Register() {
	prometheus.MustRegister(
		e.bytesSent, e.bytesRecv,
		e.packetsSent, e.packetsRecv,
		e.errIn, e.errOut,
		e.dropIn, e.dropOut,
		e.packetCount,
	)
}

func (e *Exporter) Collect() {
	for {
		stats, err := collector.GetNetStats()
		if err != nil {
			log.Printf("메트릭 수집 오류: %v", err)
		} else {
			for _, s := range stats {
				e.bytesSent.WithLabelValues(s.Interface).Set(float64(s.BytesSent))
				e.bytesRecv.WithLabelValues(s.Interface).Set(float64(s.BytesRecv))
				e.packetsSent.WithLabelValues(s.Interface).Set(float64(s.PacketsSent))
				e.packetsRecv.WithLabelValues(s.Interface).Set(float64(s.PacketsRecv))
				e.errIn.WithLabelValues(s.Interface).Set(float64(s.ErrIn))
				e.errOut.WithLabelValues(s.Interface).Set(float64(s.ErrOut))
				e.dropIn.WithLabelValues(s.Interface).Set(float64(s.DropIn))
				e.dropOut.WithLabelValues(s.Interface).Set(float64(s.DropOut))
			}
		}

		e.packetCount.WithLabelValues("TCP").Set(float64(e.counter.TCP.Load()))
		e.packetCount.WithLabelValues("UDP").Set(float64(e.counter.UDP.Load()))
		e.packetCount.WithLabelValues("Other").Set(float64(e.counter.Other.Load()))

		time.Sleep(5 * time.Second)
	}
}

func (e *Exporter) Start(port string) {
	go e.Collect()
	http.Handle("/metrics", promhttp.Handler())
	log.Printf("Prometheus exporter 시작 - 포트 %s", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
