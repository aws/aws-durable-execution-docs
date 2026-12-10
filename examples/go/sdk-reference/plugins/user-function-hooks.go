package main

import (
	"context"
	"log"

	"github.com/aws/aws-durable-execution-sdk-go/durable"
)

func newExamplePlugin(_ context.Context, _ durable.InvocationHookInfo) (*durable.Plugin, error) {
	return &durable.Plugin{
		OnOperationAttemptStart: func(_ context.Context, info durable.AttemptHookInfo) {
			log.Printf("attempt %s start, attempt: %d", info.Name, info.Attempt)
		},
		OnOperationAttemptEnd: func(_ context.Context, info durable.AttemptEndHookInfo) {
			log.Printf("attempt %s end, attempt: %d, outcome: %s", info.Name, info.Attempt, info.Outcome)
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
