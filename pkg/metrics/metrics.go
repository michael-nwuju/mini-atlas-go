package metrics

// Package metrics provides placeholders for metrics and observability hooks.
// TODO: Integrate with Prometheus/OpenTelemetry.

type Counter struct {
	Name string
}

func (c *Counter) Inc() {}
