package main

import "prometheus/telemetry"

func main() {

	library := &telemetry.ThirdPartyStatsD{}

	adapter := telemetry.NewStatsDAdapter(library)
	var collector telemetry.MetricsCollector = adapter

	collector.RecordEvent("cpu.usage", 87.5)
	collector.RecordEvent("memory.usage", 4096.0)
	collector.RecordEvent("requests.per_second", 230.75)

}
