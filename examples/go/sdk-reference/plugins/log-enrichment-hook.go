package main

import (
	"context"

	"github.com/aws/aws-durable-execution-sdk-go/durable"
)

func newExamplePlugin(_ context.Context, _ durable.InvocationHookInfo) (*durable.Plugin, error) {
	return &durable.Plugin{
		EnrichLogContext: func(context.Context) map[string]any {
			return map[string]any{"service": "orders"}
		},
	}, nil
}

func handler(ctx durable.Context, _ any) (string, error) {
	return durable.Step(ctx, "process", func(sc durable.StepContext) (string, error) {
		sc.Logger().Info("processing order")
		return "done", nil
	})
}

func main() {
	durable.Start(handler, durable.WithPlugins(durable.PluginFactoryFunc(newExamplePlugin)))
}
