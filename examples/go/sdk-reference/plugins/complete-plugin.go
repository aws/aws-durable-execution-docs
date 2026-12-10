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
		OnInvocationStart: func(_ context.Context, info durable.InvocationHookInfo) {
			log.Printf("invocation start, arn: %s, first invocation: %t", info.ExecutionArn, info.IsFirstInvocation)
		},
		OnInvocationEnd: func(_ context.Context, info durable.InvocationEndHookInfo) {
			log.Printf("invocation end, arn: %s, status: %s", info.ExecutionArn, info.Status)
		},
		OnOperationStart: func(_ context.Context, info durable.OperationHookInfo) {
			log.Printf("operation %s start, type: %s, replay: %t", info.Name, info.Type, info.IsReplay)
		},
		OnOperationEnd: func(_ context.Context, info durable.OperationHookInfo) {
			log.Printf("operation %s end, status: %s, error: %v", info.Name, info.Status, info.Error)
		},
		OnOperationChange: func(_ context.Context, info durable.OperationChangeHookInfo) {
			log.Printf("operations changed, ids: %v", slices.Sorted(maps.Keys(info.UpdatedOperations)))
		},
		OnOperationAttemptStart: func(_ context.Context, info durable.AttemptHookInfo) {
			log.Printf("attempt %s start, attempt: %d", info.Name, info.Attempt)
		},
		OnOperationAttemptEnd: func(_ context.Context, info durable.AttemptEndHookInfo) {
			log.Printf("attempt %s end, attempt: %d, outcome: %s", info.Name, info.Attempt, info.Outcome)
		},
		WrapInvocation: func(ctx context.Context, info durable.InvocationHookInfo, fn func(context.Context) (any, error)) (any, error) {
			log.Printf("wrap invocation, arn: %s", info.ExecutionArn)
			return fn(ctx)
		},
		WrapChildContextFn: func(ctx context.Context, info durable.OperationHookInfo, fn func(context.Context) (any, error)) (any, error) {
			log.Printf("wrap child context %s", info.Name)
			return fn(ctx)
		},
		WrapOperationAttemptFn: func(ctx context.Context, info durable.AttemptHookInfo, fn func(context.Context) (any, error)) (any, error) {
			log.Printf("wrap attempt %s, attempt: %d", info.Name, info.Attempt)
			return fn(ctx)
		},
		EnrichLogContext: func(context.Context) map[string]any {
			return map[string]any{"service": "orders"}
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
