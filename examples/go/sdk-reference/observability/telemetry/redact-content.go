package main

import (
	"time"

	"github.com/aws/aws-durable-execution-sdk-go/durable"
	"github.com/aws/aws-durable-execution-sdk-go/telemetry"
)

type Result struct {
	OrderID string `json:"orderId"`
	Status  string `json:"status"`
}

func handler(ctx durable.Context, event map[string]string) (Result, error) {
	order, err := durable.Step(ctx, "fetch-order", func(sc durable.StepContext) (string, error) {
		return event["orderId"], nil
	})
	if err != nil {
		return Result{}, err
	}

	if err := durable.Wait(ctx, "cooldown", 5*time.Second); err != nil {
		return Result{}, err
	}

	return durable.Step(ctx, "process", func(sc durable.StepContext) (Result, error) {
		return Result{OrderID: order, Status: "processed"}, nil
	})
}

func main() {
	plugin := telemetry.New(telemetry.Config{
		SamplingRate: 0.1,
		Content: telemetry.ContentConfig{
			InputTransform: func(input any) any {
				fields, _ := input.(map[string]any)
				return map[string]any{"orderId": fields["orderId"]}
			},
			OutputTransform: func(output any) any {
				fields, _ := output.(map[string]any)
				return map[string]any{"status": fields["status"]}
			},
		},
	})
	durable.Start(handler, durable.WithPlugins(plugin))
}
