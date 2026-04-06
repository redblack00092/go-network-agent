# Go Network Monitoring Agent

AWS VPC 환경에서 네트워크 성능 메트릭을 수집하고 Prometheus Exporter로 노출하는 고성능 모니터링 에이전트입니다.

## 기술 스택
- Go 1.22
- gopacket (패킷 캡처)
- Prometheus Client Go (메트릭 노출)
- AWS EC2 / VPC

## 주요 기능
- /proc/net/dev 기반 네트워크 인터페이스 메트릭 수집
- gopacket 기반 실시간 패킷 캡처 (TCP/UDP/기타 분류)
- goroutine을 활용한 동시성 처리
- Prometheus Exporter (포트 9100)

## 아키텍처
network-agent (EC2) → Prometheus (EC2) → Grafana Dashboard

## 실행 방법
```bash
go build -o network-agent .
sudo ./network-agent
```
