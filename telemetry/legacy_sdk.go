package telemetry

import "log"

type ThirdPartyStatsD struct{}

func (t *ThirdPartyStatsD) SendGauge(metricName string, val int64, tags []string) {
	log.Printf(" INICIANDO LIBRERIA - metric=%s - val=%v - tags=%v", metricName, val, tags)
}
