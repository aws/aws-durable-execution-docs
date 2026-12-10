package main

import (
	"context"

	"github.com/aws/aws-durable-execution-sdk-go/telemetry"
)

type MemoryExporter struct {
	Records []telemetry.Record
}

func (e *MemoryExporter) Export(_ context.Context, record telemetry.Record) error {
	e.Records = append(e.Records, record)
	return nil
}

func main() {
	exporter := &MemoryExporter{}
	plugin := telemetry.New(telemetry.Config{
		Exporters: []telemetry.Exporter{exporter},
	})
	// Pass plugin.Plugin() to durable.WithPlugins.
	_ = plugin
}
