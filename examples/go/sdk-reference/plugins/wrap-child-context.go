package main

import (
	"context"
	"log"

	"github.com/aws/aws-durable-execution-sdk-go/durable"
)

func newExamplePlugin(_ context.Context, _ durable.InvocationHookInfo) (*durable.Plugin, error) {
	return &durable.Plugin{
		WrapChildContextFn: func(ctx context.Context, info durable.OperationHookInfo, fn func(context.Context) (any, error)) (any, error) {
			log.Printf("wrap child context %s", info.Name)
			return fn(ctx)
		},
	}, nil
}

func handler(ctx durable.Context, _ any) (string, error) {
	return durable.RunInChildContext(ctx, "process", func(durable.Context) (string, error) {
		return "done", nil
	})
}

func main() {
	durable.Start(handler, durable.WithPlugins(durable.PluginFactoryFunc(newExamplePlugin)))
}
