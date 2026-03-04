package telemetry

type StatsDAdapter struct {
	client *ThirdPartyStatsD
}

func NewStatsDAdapter(client *ThirdPartyStatsD) *StatsDAdapter {
	return &StatsDAdapter{client: client}
}

func (s *StatsDAdapter) RecordEvent(name string, value float64) {

	valueconvert := int64(value)

	defaultTags := []string{"tag01:tag_1", "tag02:tag_2"}

	s.client.SendGauge(name, valueconvert, defaultTags)

}
