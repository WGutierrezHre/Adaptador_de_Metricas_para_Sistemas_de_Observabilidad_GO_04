package telemetry

import (
	"bytes"
	"fmt"
	"log"
	"strings"
	"testing"
)

// HELPER
func captureLog(fn func()) string {
	var buf bytes.Buffer
	log.SetOutput(&buf)
	log.SetFlags(0)
	fn()
	log.SetFlags(log.LstdFlags)
	return buf.String()
}

// PRUEBA UNITARIA
func TestAdapterTranslation(t *testing.T) {
	client := &ThirdPartyStatsD{}
	adapter := NewStatsDAdapter(client)

	output := captureLog(func() {
		adapter.RecordEvent("cpu_usage", 85.5)
	})
	t.Logf("Log capturado: \n%s", output)

	if !strings.Contains(output, "val=85") {
		t.Errorf(" ERROR - se esperaba val=85, se obtuvo: %q", output)
	}
	if !strings.Contains(output, "metric=cpu_usage") {
		t.Errorf(" ERROR - se esperaba metric=cpu_usage, se obtuvo: %q", output)
	}
	if !strings.Contains(output, "tag01:tag_1") || !strings.Contains(output, "tag02:tag_2") {
		t.Errorf(" ERROR - tags por defecto no encontrados, se obtuvo: %q", output)
	}
	t.Log(" SE TRADUJO CORRECTAMENTE")
}

// PRUEBA DE INTEGRACIÓN
type MonitoringService struct {
	collector MetricsCollector
}

func NewMonitoringService(c MetricsCollector) *MonitoringService {
	return &MonitoringService{collector: c}
}

func (m *MonitoringService) RecordBatch(event map[string]float64) {
	for name, value := range event {
		m.collector.RecordEvent(name, value)
	}
}

func TestObservabilityPipeline(t *testing.T) {
	client := &ThirdPartyStatsD{}
	adapter := NewStatsDAdapter(client)
	service := NewMonitoringService(adapter)

	const totalEvents = 100
	events := make(map[string]float64, totalEvents)
	for i := 0; i < totalEvents; i++ {
		key := fmt.Sprintf("metric_%03d", i)
		events[key] = float64(i) + 0.9
	}

	var output string
	var panicErr interface{}

	func() {
		defer func() {
			panicErr = recover()
		}()
		output = captureLog(func() {
			service.RecordBatch(events)
		})
	}()

	if panicErr != nil {
		t.Fatalf(" ERROR - se lanzo un panic con los 100 eventos: %v", panicErr)
	}
	got := strings.Count(output, "INICIANDO LIBRERIA")
	if got != totalEvents {
		t.Fatalf(" ERROR: se esperaban %d logs, se obtuvieron %d. Output:\n%s", totalEvents, got, output)
	}

	lines := strings.Split(strings.TrimSpace(output), "\n")
	for i, line := range lines {
		idx := strings.Index(line, "val=")
		if idx == -1 {
			t.Fatalf(" ERROR: línea %d no contiene val=: %s", i+1, line)
		}
		rest := line[idx+len("val="):]
		end := strings.Index(rest, " - tags=")
		if end == -1 {
			t.Fatalf(" ERROR: línea %d no tiene el formato esperado: %s", i+1, line)
		}
		valStr := rest[:end]
		if strings.Contains(valStr, ".") {
			t.Errorf(" ERROR: línea %d val tiene decimales conversion fallida: %s", i+1, line)
		}
	}
	t.Log(" EVENTOS REGISTRADOS CORRECTAMENTE")
}
