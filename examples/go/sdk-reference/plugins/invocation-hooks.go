package main

import (
	"context"
	"log"

	"github.com/aws/aws-durable-execution-sdk-go/durable"
)

func newExamplePlugin(_ context.Context, _ durable.InvocationHookInfo) (*durable.Plugin, error) {
	return &durable.Plugin{
		OnInvocationStart: func(_ context.Context, info durable.InvocationHookInfo) {
			log.Printf("invocation start, arn: %s, first invocation: %t", info.ExecutionArn, info.IsFirstInvocation)
		},
		OnInvocationEnd: func(_ context.Context, info durable.InvocationEndHookInfo) {
			log.Printf("invocation end, arn: %s, status: %s", info.ExecutionArn, info.Status)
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
