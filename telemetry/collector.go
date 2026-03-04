package telemetry

type MetricsCollector interface {
	RecordEvent(name string, value float64)
}
