package main

import (
	"context"
	"log"

	"github.com/aws/aws-durable-execution-sdk-go/durable"
)

func newExamplePlugin(_ context.Context, _ durable.InvocationHookInfo) (*durable.Plugin, error) {
	return &durable.Plugin{
		WrapInvocation: func(ctx context.Context, info durable.InvocationHookInfo, fn func(context.Context) (any, error)) (any, error) {
			log.Printf("wrap invocation, arn: %s", info.ExecutionArn)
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
