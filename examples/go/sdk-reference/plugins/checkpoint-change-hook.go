package main

import (
	"context"
	"log"
	"maps"
	"slices"

	"github.com/aws/aws-durable-execution-sdk-go/durable"
)

func newExamplePlugin(_ context.Context, _ durable.InvocationHookInfo) (*durable.Plugin, error) {
	return &durable.Plugin{
		OnOperationChange: func(_ context.Context, info durable.OperationChangeHookInfo) {
			log.Printf("operations changed, ids: %v", slices.Sorted(maps.Keys(info.UpdatedOperations)))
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
