package main

import (
	"context"
	"log"

	"github.com/aws/aws-durable-execution-sdk-go/durable"
)

func newExamplePlugin(_ context.Context, _ durable.InvocationHookInfo) (*durable.Plugin, error) {
	return &durable.Plugin{
		WrapOperationAttemptFn: func(ctx context.Context, info durable.AttemptHookInfo, fn func(context.Context) (any, error)) (any, error) {
			log.Printf("wrap attempt %s, attempt: %d", info.Name, info.Attempt)
			return fn(ctx)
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
