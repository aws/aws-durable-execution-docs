package main

import (
	"context"
	"log"

	"github.com/aws/aws-durable-execution-sdk-go/durable"
)

func newExamplePlugin(_ context.Context, _ durable.InvocationHookInfo) (*durable.Plugin, error) {
	return &durable.Plugin{
		OnOperationStart: func(_ context.Context, info durable.OperationHookInfo) {
			log.Printf("operation %s start, type: %s, replay: %t", info.Name, info.Type, info.IsReplay)
		},
		OnOperationEnd: func(_ context.Context, info durable.OperationHookInfo) {
			log.Printf("operation %s end, status: %s, error: %v", info.Name, info.Status, info.Error)
		},
	}, nil
}

func handler(ctx durable.Context, _ any) (string, error) {
	return durable.Step(ctx, "process", func(durable.StepContext) (string, error) {
		return "done", nil
	})
}

func main() {
	durable.Start(handler, durable.WithPlugins(durable.PluginFactoryFunc(newExamplePlugin)))
}
