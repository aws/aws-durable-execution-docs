# Step

## Checkpointed results

A step executes the code you provide and checkpoints the result. On replay, the SDK
returns the checkpointed result rather than re-running the code inside the step.

Use steps to encapsulate any code that should not re-run once it has completed.

Wrapping non-deterministic code in steps is the primary way you ensure that your durable
execution is [deterministic](../../getting-started/key-concepts.md#determinism).
Non-deterministic code includes fetching the current time, generating a random number or
UUID, causing side-effects such as writing to disk, or calling an API that might return
a different result on different calls.

When you encapsulate such code in a step it becomes deterministic in your durable
execution because the step doesn’t generate different results on replay.

If a step fails during execution, it retries according to its configured retry strategy.
The step will checkpoint the last error after exhausting all retry attempts.

=== "TypeScript"

    ```typescript
    --8<-- "examples/typescript/operations/steps/add-numbers.ts"
    ```

=== "Python"

    ```python
    --8<-- "examples/python/operations/steps/add-numbers.py"
    ```

=== "Java"

    ```java
    --8<-- "examples/java/operations/steps/add-numbers.java"
    ```

=== "Go"

    ```go
    --8<-- "examples/go/operations/steps/add-numbers.go"
    ```

=== "Rust"

    ```rust
    --8<-- "examples/rust/operations/steps/add-numbers.rs"
    ```

=== "C#"

    ```csharp
    --8<-- "examples/csharp/operations/steps/add-numbers.cs"
    ```

## Method signature

### step

=== "TypeScript"

    ```typescript
    --8<-- "examples/typescript/operations/steps/step-signature.ts"
    ```

    **Parameters:**

    - `name` (optional) A name for the step. Pass `undefined` to omit.
    - `fn` A function that receives a `StepContext` and returns a `Promise<T>`.
    - `config` (optional) A `StepConfig<T>` object.

    **Returns:** `DurablePromise<T>`. Use `await` to get the result.

    **Throws:** `StepError` (a `DurableOperationError` subclass) wrapping the original
    error after retries are exhausted. For an at-most-once step that Lambda interrupted
    before the SDK checkpointed the result, the SDK throws a `StepError` whose
    `cause.name` equals `"StepInterruptedError"`.

=== "Python"

    ```python
    --8<-- "examples/python/operations/steps/step-signature.py"
    ```

    **Parameters:**

    - `func` A callable that receives a `StepContext` and returns `T`.
    - `name` (optional) A name for the step. Defaults to the function's name when using
        `@durable_step`.
    - `config` (optional) A `StepConfig` object.

    **Returns:** `T`, the return value of `func`.

    **Raises:** `StepError` (a `DurableOperationError` subclass) wrapping the original
    exception after retries are exhausted. An at-most-once step interrupted before it
    checkpointed also surfaces as `StepError`, with `error_type` recording
    `StepInterruptedError`. A permanent serializer failure raises `SerDesError`.

=== "Java"

    ```java
    --8<-- "examples/java/operations/steps/step-signature.java"
    ```

    **Parameters:**

    - `name` (required) A name for the step.
    - `resultType` The `Class<T>` or `TypeToken<T>` for deserialization.
    - `func` A `Function<StepContext, T>` to execute.
    - `config` (optional) A `StepConfig` object.

    **Returns:** `T` (sync) or `DurableFuture<T>` (async via `stepAsync()`).

    **Throws:** The original exception re-thrown after deserialization if possible,
    otherwise `StepFailedException`. `StepInterruptedException` if an at-most-once step was
    interrupted.

=== "Go"

    ```go
    --8<-- "examples/go/operations/steps/step-signature.go"
    ```

    **Parameters:**

    - `ctx` (required) The durable `Context`, always the first argument.
    - `name` (required) A name for the step. Pass `""` to omit it.
    - `fn` A `func(durable.StepContext) (O, error)` to execute. The result type
        `O` is inferred from its return value.
    - `opts` (optional) Zero or more `StepOption` values.

    **Returns:** `(O, error)` from `Step`, or `*durable.Future[O]` from
    `StepAsync`. Read the async result with `fut.Result(ctx)`.

    **Errors:** `*durable.StepError` when the step body fails and the retry
    strategy stops. Its `Err` field is a stand-in rebuilt from `ErrorType` and
    `Message`, the same on the first run and on replay. So match on `ErrorType`,
    not with `errors.As` against the body's own error type. An interrupted
    `AtMostOnce` step that the retry strategy stops returns a
    `*durable.StepError` whose `ErrorType` is `"StepInterruptedError"`.
    `errors.As` reaches a `*durable.StepInterruptedError` through it. A result
    the serializer cannot convert fails the step at once, without a retry. The
    `*durable.StepError` then has `ErrorType` `"SerdesError"`. An invalid `WithStepSubType` value returns a
    plain `error` before the step runs.

=== "Rust"

    ```rust
    --8<-- "examples/rust/operations/steps/step-signature.rs"
    ```

    **Parameters:**

    - `f` (required) A closure that receives a `durable::StepContext` and returns a
        future of `Result<O, durable::BoxError>`. The closure must be
        `Clone + Send + 'static`. Captured local values must be owned. The SDK calls a
        fresh clone of the closure for each attempt.
    - `.name(...)` (optional) A name for the step. Omit the call to leave the step
        unnamed.
    - The configuration methods in [StepConfig](#stepconfig) (optional).

    **Returns:** a `StepBuilder`. Use `.await` to run the step and get
    `Result<O, durable::OperationError>`. `.spawn()` starts the step now and returns a
    `durable::DurableFuture<O>` that resolves to the same `Result`. `.future()`
    returns a `DurableFuture<O>` without starting the step, as input for
    `ctx.join_all`, `ctx.try_join_all`, `ctx.race`, and `ctx.select_ok`.

    **Errors:** `durable::OperationError`. Match `err.kind()` against
    `durable::OperationErrorKind`. A failed step gives `OperationErrorKind::Step`,
    whose `kind()` is a `durable::StepErrorKind`:

    - `ExecutionFailed` when the body returns `Err` and the retry strategy stops.
    - `SerializationFailed` when the step's serdes cannot serialize or deserialize the
        result. The step then fails at once, without a retry.
    - `Interrupted` when an `AtMostOncePerRetry` attempt was interrupted before the
        SDK recorded its outcome, and the retry strategy stops. The recorded error
        type is `"StepInterruptedError"`.

    For a recorded body failure or interrupted attempt, `err.wire()` returns the
    recorded error type and message on the first run and on replay. Use `err.kind()` to
    classify every step failure because `wire()` is optional. A live
    `source()` may contain the body's own error. Replay replaces it with a recorded
    failure. A step whose name or subtype differs from its record on replay fails with
    `OperationErrorKind::NonDeterministicExecution`.

=== "C#"

    ```csharp
    --8<-- "examples/csharp/operations/steps/step-signature.cs"
    ```

    **Parameters:**

    - `func` A function that receives an `IStepContext` and a `CancellationToken` and
        returns a `Task<T>` (or `Task` for the no-value overload).
    - `name` (optional) A name for the step. Omit it to infer one from the call site.
    - `config` (optional) A `StepConfig` object.
    - `cancellationToken` (optional) A token linked with the SDK's workflow-shutdown
        signal, forwarded to `func`.

    **Returns:** `Task<T>`, or `Task` for the no-value overload. Use `await` to get the
    result.

    **Throws:** The exception thrown by the step body after retries are exhausted. An
    `OperationCanceledException` that propagates via the linked token is treated as
    cancellation, not a step failure. See [Cancellation](../languages/csharp/index.md#cancellation).

### StepConfig

=== "TypeScript"

    ```typescript
    interface StepConfig<T> {
      retryStrategy?: (error: Error, attemptCount: number) => RetryDecision;
      semantics?: StepSemantics;
      serdes?: Serdes<T>;
    }
    ```

    **Parameters:**

    - `retryStrategy` (optional) A function returning a `RetryDecision`. Use
        `createRetryStrategy()` to build one. See
        [Retry strategies](../error-handling/retries.md).
    - `semantics` (optional) `StepSemantics.AtLeastOnce`, `StepSemantics.AtMostOnce`, or
        `StepSemantics.AtLeastOnceAsync` (experimental). Defaults to the
        `defaultStepSemantics` of `withDurableExecution`, which defaults to
        `StepSemantics.AtLeastOnce`. See [StepSemantics](#stepsemantics).
    - `serdes` (optional) Custom `Serdes<T>` for the step result. See
        [Serialization](../state/serialization.md).

=== "Python"

    ```python
    @dataclass(frozen=True)
    class StepConfig:
        retry_strategy: Callable[[Exception, int], RetryDecision] | None = None
        step_semantics: StepSemantics = StepSemantics.AT_LEAST_ONCE_PER_RETRY
        serdes: SerDes | None = None
    ```

    **Parameters:**

    - `retry_strategy` (optional) A callable returning a `RetryDecision`. Use
        `create_retry_strategy()` to build one. See
        [Retry strategies](../error-handling/retries.md).
    - `step_semantics` (optional) `StepSemantics.AT_LEAST_ONCE_PER_RETRY` (default) or
        `StepSemantics.AT_MOST_ONCE_PER_RETRY`.
    - `serdes` (optional) Custom `SerDes` for the step result. See
        [Serialization](../state/serialization.md).

=== "Java"

    ```java
    StepConfig.builder()
        .retryStrategy(RetryStrategy)          // optional
        .semanticsPerRetry(StepSemantics)      // optional
        .serDes(SerDes)                        // optional
        .build()
    ```

    **Parameters:**

    - `retryStrategy` (optional) A `RetryStrategy` instance. Use
        `RetryStrategies.exponentialBackoff()` to build one. See
        [Retry strategies](../error-handling/retries.md).
    - `semanticsPerRetry` (optional) `StepSemantics.AT_LEAST_ONCE_PER_RETRY`
        (default) or `StepSemantics.AT_MOST_ONCE_PER_RETRY`.
    - `serDes` (optional) Custom `SerDes` for the step result. See
        [Serialization](../state/serialization.md).

=== "Go"

    Pass options to `Step`.

    ```go
    func WithRetry(s RetryStrategy) StepOption
    func WithSemantics(s StepSemantics) StepOption
    func WithStepSerdes(s Serdes) StepOption
    func WithStepSubType(subType string) StepOption
    ```

    **Parameters:**

    - `WithRetry` (optional) A `RetryStrategy`. Build one with
        `durable.NewRetryStrategy`, `durable.ExponentialBackoff`, or
        `durable.LinearBackoff`. The default is `durable.ExponentialBackoff()`. It makes
        6 attempts in total, with a 5-second first delay that doubles on each retry up
        to 60 seconds, and full jitter. So a step retries unless you pass
        `durable.NoRetry()`. See [Retry strategies](../error-handling/retries.md).
    - `WithSemantics` (optional) `durable.AtLeastOnce`, `durable.AtMostOnce`, or
        `durable.AtLeastOnceAsync` (experimental). The default is the
        `durable.WithDefaultStepSemantics` value of the handler, which defaults to
        `durable.AtLeastOnce`. See [StepSemantics](#stepsemantics).
    - `WithStepSerdes` (optional) A custom `Serdes` for the step result. The default is
        the handler-level serializer, which is JSON unless you set `durable.WithSerdes`
        or call `durable.ConfigureSerdes`. See
        [Serialization](../state/serialization.md).
    - `WithStepSubType` (optional) The operation subtype the step records in the
        checkpoint. The default is `"Step"`, and an empty string selects it. A
        subtype has 1 to 32 characters from `A-Z`, `a-z`, `0-9`, hyphen, and
        underscore. The subtypes the SDK records for its own operations are
        reserved. An invalid value makes `Step` return an error. The subtype is
        part of the step's replay identity, so a different subtype on replay
        returns a `*durable.NonDeterministicExecutionError`.

=== "Rust"

    Configure a step with methods on its `StepBuilder` before `.await`.

    ```rust
    impl<O, F, Fut, S> StepBuilder<O, F, Fut, S>
    where
        O: Send + 'static,
        F: FnOnce(StepContext) -> Fut + Clone + Send + 'static,
        Fut: Future<Output = Result<O, BoxError>> + Send + 'static,
    {
        pub fn name(mut self, name: impl Into<String>) -> Self;
        // ...
        pub fn retry_strategy<R>(mut self, strategy: R) -> Self
        where
            R: Fn(&crate::StepError, u32) -> crate::RetryDecision + Send + Sync + 'static;
        // ...
        pub fn retry_strategy_config(mut self, config: crate::builders::RetryStrategyConfig) -> Self;
        // ...
        pub fn serdes<S2>(self, serdes: S2) -> StepBuilder<O, F, Fut, S2>
        where
            S2: Serdes<O>;
        // ...
        pub fn semantics(mut self, semantics: crate::step::StepSemantics) -> Self;
        // ...
        pub fn sub_type(mut self, sub_type: OperationSubType) -> Self;
        // ...
    }
    ```

    **Parameters:**

    - `retry_strategy` (optional) A closure that receives the `durable::StepError` and
        the number of the attempt that just failed, starting at 1, and returns a
        `durable::RetryDecision`. `RetryDecision::retry(delay)` retries after the
        delay, rounded up to whole seconds with a minimum of one second.
        `RetryDecision::Stop` fails the step. See
        [Retry strategies](../error-handling/retries.md).
    - `retry_strategy_config` (optional) The same decision from a
        `durable::builders::RetryStrategyConfig`. When you set neither retry method,
        the step uses `RetryStrategyConfig::default_preset()`. It makes 6 attempts in
        total, with a 5-second first delay that doubles on each retry up to 60
        seconds, and full jitter. So a step retries unless its strategy stops it. A
        second call of either retry method replaces the first.
    - `semantics` (optional) `durable::StepSemantics::AtLeastOncePerRetry` (default)
        or `StepSemantics::AtMostOncePerRetry`.
    - `serdes` (optional) A custom `durable::Serdes<O>` for the step result. The
        default is `durable::JsonSerdes`, which needs the result type to implement
        `Serialize` and `DeserializeOwned`. See
        [Serialization](../state/serialization.md).
    - `sub_type` (optional) The operation subtype the step records in the checkpoint.
        The default is `Step`. `durable::OperationSubType::new` accepts 1 to 32
        characters from `A-Z`, `a-z`, `0-9`, hyphen, and underscore, and returns an
        `InvalidOperationSubType` error for any other value. The subtype is part of
        the step's replay identity, so a different subtype on replay fails with
        `OperationErrorKind::NonDeterministicExecution`.

=== "C#"

    ```csharp
    public sealed class StepConfig
    {
        public IRetryStrategy? RetryStrategy { get; set; }  // null = no retry
        public StepSemantics Semantics { get; set; }        // default AtLeastOncePerRetry
    }
    ```

    **Parameters:**

    - `RetryStrategy` (optional) An `IRetryStrategy`. When null (default), failures are
        not retried. Use the `RetryStrategy` factory (for example
        `RetryStrategy.Exponential(...)`) to build one. See
        [Retry strategies](../error-handling/retries.md).
    - `Semantics` (optional) `StepSemantics.AtLeastOncePerRetry` (default) or
        `StepSemantics.AtMostOncePerRetry`.

    The step result is serialized with the `ILambdaSerializer` registered on
    `ILambdaContext.Serializer`; there is no per-step serializer. See
    [Serialization](../state/serialization.md).

### StepContext

=== "TypeScript"

    ```typescript
    interface StepContext {
      logger: DurableContextLogger;
    }
    ```

    - `logger` A logger enriched with execution context metadata. See
        [Logging](../observability/logging.md).

=== "Python"

    ```python
    @dataclass(frozen=True)
    class StepContext:
        logger: LoggerInterface
        attempt: int          # current attempt, 1-based
    ```

    - `logger` A logger enriched with execution context metadata. See
        [Logging](../observability/logging.md).
    - `attempt` The current attempt number, starting at 1 for the first execution.

=== "Java"

    ```java
    interface StepContext {
        DurableLogger getLogger();
        int getAttempt();      // current retry attempt, 1-based
    }
    ```

    - `getLogger()` A logger enriched with execution context metadata. See
        [Logging](../observability/logging.md).
    - `getAttempt()` The current retry attempt number (1-based).

    Java `StepContext` does not expose replay state. Use `DurableContext.isReplaying()`
    in orchestration code outside the step function.

=== "Go"

    ```go
    type StepContext interface {
        context.Context
        Logger() *slog.Logger
        Attempt() int
    }
    ```

    - `Logger()` Returns the step's `*slog.Logger` from the standard library
        `log/slog`. See [Logging](../observability/logging.md).
    - `Attempt()` The 1-based attempt number of the current execution.

    `StepContext` embeds `context.Context`, so you can pass it directly to AWS
    SDK calls. It exposes no durable operations and no operation ID.

=== "Rust"

    ```rust
    pub struct StepContext {
        // ...
    }

    impl StepContext {
        // ...
        pub fn attempt(&self) -> u32;
        // ...
    }
    ```

    - `attempt()` The current attempt number, starting at 1 for the first attempt.

    `StepContext` exposes no durable operations. Log with the macros of the
    [`tracing`](https://crates.io/crates/tracing) crate. A record inside a step body
    carries the step's `operationId`, `operationName`, and `attempt`. See
    [Logging](../observability/logging.md).

=== "C#"

    ```csharp
    public interface IStepContext
    {
        ILogger Logger { get; }
        int AttemptNumber { get; }   // current retry attempt, 1-based
        string OperationId { get; }
    }
    ```

    - `Logger` A logger enriched with execution context metadata. See
        [Logging](../observability/logging.md).
    - `AttemptNumber` The current retry attempt number (1-based).
    - `OperationId` The deterministic operation ID for this step.

### StepSemantics

=== "TypeScript"

    ```typescript
    enum StepSemantics {
      AtMostOnce = "AT_MOST_ONCE_PER_RETRY",
      AtLeastOnce = "AT_LEAST_ONCE_PER_RETRY",
      AtLeastOnceAsync = "AT_LEAST_ONCE_ASYNC", // experimental
      AtMostOncePerRetry = AtMostOnce, // deprecated
      AtLeastOncePerRetry = AtLeastOnce, // deprecated
    }
    ```

    - `AtLeastOnce` (default) Re-executes the step if the function replays before
        the SDK checkpoints the result. Safe for idempotent operations.
    - `AtMostOnce` Executes the step at most once per retry attempt. If the function
        replays before the SDK checkpoints the result, the SDK skips the step and throws a
        `StepError` whose `cause.name` equals `"StepInterruptedError"`. Use for operations
        with side effects.
    - `AtLeastOnceAsync` (experimental) Works like `AtLeastOnce`, but the step returns its
        result without waiting for the result checkpoint. So later steps start sooner. The
        SDK saves results in order and saves all of them before the invocation ends. The
        step runs again on replay only if the checkpoint call fails or the invocation stops
        before the call finishes, for example at the timeout. Later steps then run again
        too, and the step can return a different value. So keep `AtLeastOnce` on a step
        whose result must stay the same for later steps, such as a generated ID or an
        idempotency key. A failed attempt still waits for its checkpoint. This value may
        change or be removed in a future release.

    `AtLeastOncePerRetry` and `AtMostOncePerRetry` are deprecated aliases of `AtLeastOnce`
    and `AtMostOnce`. They have the same values, so existing code keeps working.

    Version 3.2.0 added `AtLeastOnce`, `AtMostOnce`, and `AtLeastOnceAsync`.

=== "Python"

    ```python
    class StepSemantics(Enum):
        AT_LEAST_ONCE_PER_RETRY = "AT_LEAST_ONCE_PER_RETRY"
        AT_MOST_ONCE_PER_RETRY  = "AT_MOST_ONCE_PER_RETRY"
    ```

    - `AT_LEAST_ONCE_PER_RETRY` (default) Re-execute the step if the function replays before
        the result has checkpointed. Safe for idempotent operations.
    - `AT_MOST_ONCE_PER_RETRY` Execute the step at most once per retry attempt. If the
        function replays before the result has checkpointed, the SDK skips the step and
        raises `StepInterruptedError`. Use for operations with side effects.

=== "Java"

    ```java
    enum StepSemantics {
        AT_LEAST_ONCE_PER_RETRY,
        AT_MOST_ONCE_PER_RETRY
    }
    ```

    - `AT_LEAST_ONCE_PER_RETRY` (default) Re-executes the step if the function replays
        before the result is checkpointed. Safe for idempotent operations.
    - `AT_MOST_ONCE_PER_RETRY` Executes the step at most once per retry attempt. If the
        function replays before the result is checkpointed, the SDK skips the step and
        throws `StepInterruptedException`. Use for operations with side effects.

=== "Go"

    ```go
    type StepSemantics int

    const (
        AtLeastOnce StepSemantics = iota
        AtMostOnce
        AtLeastOnceAsync // experimental
    )

    const (
        AtLeastOncePerRetry = AtLeastOnce // deprecated
        AtMostOncePerRetry  = AtMostOnce  // deprecated
    )
    ```

    - `AtLeastOnce` (default) Re-executes a step whose previous
        invocation was interrupted before it recorded an outcome. Safe for
        idempotent operations.
    - `AtMostOnce` Never re-executes an interrupted attempt. The SDK
        passes a `*durable.StepInterruptedError` to the retry strategy as the
        failed attempt's error, so the interruption consumes one attempt. If the
        strategy retries, the next attempt runs the step body after the retry
        delay. If the strategy stops, `Step` returns a `*durable.StepError`
        whose `ErrorType` is `"StepInterruptedError"`. Use for operations with
        side effects.
    - `AtLeastOnceAsync` (experimental) Works like `AtLeastOnce`, but the step
        returns its result without waiting for its SUCCEED checkpoint. So the step
        has lower latency. The SDK still waits for the RETRY and FAIL checkpoints.
        The SDK queues the SUCCEED checkpoint and sends every queued checkpoint, in
        order, before the invocation reports a result or an error. If the invocation
        ends before the SDK saves the result, the step and the code after it run
        again on replay, and the step can return a different value. So do not use
        this value for a step whose result becomes an idempotency key, a client
        token, or another identifier for a later step. This value may change or be
        removed in a future release.

    `AtLeastOncePerRetry` and `AtMostOncePerRetry` are deprecated aliases of
    `AtLeastOnce` and `AtMostOnce`. They have the same values, so existing code keeps
    working.

=== "Rust"

    ```rust
    pub enum StepSemantics {
        AtLeastOncePerRetry,
        AtMostOncePerRetry,
    }
    ```

    - `AtLeastOncePerRetry` (default) Re-executes a step whose previous invocation was
        interrupted before it recorded an outcome. Safe for idempotent operations.
    - `AtMostOncePerRetry` Never re-executes an interrupted attempt. The SDK passes a
        `durable::StepError` of kind `StepErrorKind::Interrupted` to the retry
        strategy as the failed attempt's error, so the interruption consumes one
        attempt. If the strategy retries, the next attempt runs the step body after
        the retry delay. If the strategy stops, the step fails with that error, and
        the recorded error type is `"StepInterruptedError"`. Use for operations with
        side effects.

    The enum is `#[non_exhaustive]`, so a `match` on it needs a `_` arm.

=== "C#"

    ```csharp
    public enum StepSemantics
    {
        AtLeastOncePerRetry,
        AtMostOncePerRetry
    }
    ```

    - `AtLeastOncePerRetry` (default) Re-executes the step if the Lambda is re-invoked
        before the result is checkpointed. Safe for idempotent operations.
    - `AtMostOncePerRetry` Executes the step at most once per retry attempt. If the Lambda
        is re-invoked before the result is checkpointed, the SDK skips re-execution. Use
        for operations with side effects.

## The Step's function

A step function receives a `StepContext` as its first parameter.

=== "TypeScript"

    Pass any async function directly.

    ```typescript
    --8<-- "examples/typescript/operations/steps/validate-order.ts"
    ```

    Step functions are async. `await` the result of `context.step()`.

=== "Python"

    Use the `@durable_step` decorator. It automatically uses the function's name as the step
    name. Step functions must be synchronous.

    ```python
    --8<-- "examples/python/operations/steps/validate-order.py"
    ```

=== "Java"

    Pass a lambda or method reference directly. Step functions are synchronous. Use
    `stepAsync()` to get a `DurableFuture<T>` you can compose with other async operations.

    ```java
    --8<-- "examples/java/operations/steps/validate-order.java"
    ```

=== "Go"

    A step body is an ordinary synchronous `func(durable.StepContext) (O, error)`. Use
    `durable.StepAsync` to get a `*durable.Future[O]`.

    ```go
    --8<-- "examples/go/operations/steps/validate-order.go"
    ```

=== "Rust"

    A step body is a closure that takes a `durable::StepContext` and returns a
    future. Call your own function from it, and `.await` the builder for the result.
    Use `.spawn()` to start the step and get a `durable::DurableFuture<O>`.

    ```rust
    --8<-- "examples/rust/operations/steps/validate-order.rs"
    ```

=== "C#"

    Pass an `async (ctx, ct) => ...` lambda directly. Step bodies are async; `await`
    the result of `ctx.StepAsync()`.

    ```csharp
    --8<-- "examples/csharp/operations/steps/validate-order.cs"
    ```

### Anonymous step functions

You can also use inline lambdas.

=== "TypeScript"

    ```typescript
    --8<-- "examples/typescript/operations/steps/lambda-step-no-name.ts"
    ```

=== "Python"

    If you use an anonymous function it will not automatically get named like the
    `@durable_step` decorator does.

    ```python
    --8<-- "examples/python/operations/steps/lambda-step-no-name.py"
    ```

=== "Java"

    ```java
    --8<-- "examples/java/operations/steps/lambda-step-no-name.java"
    ```

=== "Go"

    Pass `""` as the name for an unnamed inline step.

    ```go
    --8<-- "examples/go/operations/steps/lambda-step-no-name.go"
    ```

=== "Rust"

    Omit `.name(...)` for an unnamed step.

    ```rust
    --8<-- "examples/rust/operations/steps/lambda-step-no-name.rs"
    ```

=== "C#"

    ```csharp
    --8<-- "examples/csharp/operations/steps/lambda-step-no-name.cs"
    ```

### Pass arguments to the step function

=== "TypeScript"

    Capture arguments in a closure:

    ```typescript
    --8<-- "examples/typescript/operations/steps/multi-argument-step.ts"
    ```

=== "Python"

    Use `@durable_step` and pass arguments when calling the function:

    ```python
    --8<-- "examples/python/operations/steps/multi-argument-step.py"
    ```

=== "Java"

    Capture arguments in a lambda:

    ```java
    --8<-- "examples/java/operations/steps/multi-argument-step.java"
    ```

=== "Go"

    Capture arguments in the closure. The step body takes only a
    `durable.StepContext`.

    ```go
    --8<-- "examples/go/operations/steps/multi-argument-step.go"
    ```

=== "Rust"

    Capture arguments in the closure. The closure must be `Clone + Send + 'static`.
    Captured local values must be owned, and each attempt calls a fresh clone of the
    closure.

    ```rust
    --8<-- "examples/rust/operations/steps/multi-argument-step.rs"
    ```

=== "C#"

    Capture arguments in the closure:

    ```csharp
    --8<-- "examples/csharp/operations/steps/multi-argument-step.cs"
    ```

## Naming steps

Name your steps so they're easy to identify in logs and tests. Use descriptive names
that explain what the step does. Names don't need to be unique, but distinct names make
debugging easier.

=== "TypeScript"

    The name is the first argument. Pass `undefined` to omit it.

=== "Python"

    The `@durable_step` decorator uses the function's name automatically as the step name.
    Override it with the `name` keyword argument.

=== "Java"

    The name is always the first argument. Pass `null` for no name.

=== "Go"

    The name is the second argument, after the context. Pass `""` to omit it.

=== "Rust"

    Set the name with `.name("...")` on the builder. Omit the call to leave the step
    unnamed.

=== "C#"

    The name is the optional `name` argument. Omit it to infer one from the call site.

## Configuration

Configure step behavior using `StepConfig`:

=== "TypeScript"

    ```typescript
    --8<-- "examples/typescript/operations/steps/process-data.ts"
    ```

    To set the semantics of every step that does not set its own, pass
    `defaultStepSemantics` to `withDurableExecution`. It applies to steps in child
    contexts, `map` items, and `parallel` branches too. A step's own `semantics` wins.
    The default is `StepSemantics.AtLeastOnce`.

    ```typescript
    export const handler = withDurableExecution(myHandler, {
      defaultStepSemantics: StepSemantics.AtLeastOnceAsync,
    });
    ```

=== "Python"

    ```python
    --8<-- "examples/python/operations/steps/process-data.py"
    ```

=== "Java"

    ```java
    --8<-- "examples/java/operations/steps/process-data.java"
    ```

=== "Go"

    ```go
    --8<-- "examples/go/operations/steps/process-data.go"
    ```

    To set the semantics of every step that does not set its own, pass
    `durable.WithDefaultStepSemantics` to `durable.Start`. It applies in every
    context, including child contexts and the items of `Map` and `Parallel`. It
    applies to the submitter step of `WaitForCallback` too. A step's own
    `durable.WithSemantics` wins. The default is `durable.AtLeastOnce`.

    ```go
    durable.Start(handler, durable.WithDefaultStepSemantics(durable.AtLeastOnceAsync))
    ```

=== "Rust"

    ```rust
    --8<-- "examples/rust/operations/steps/process-data.rs"
    ```

=== "C#"

    ```csharp
    --8<-- "examples/csharp/operations/steps/process-data.cs"
    ```

## Pass data between steps

Pass data between steps through return values. Do not use shared variables or closure
mutations. Steps return cached results on replay, so mutations to outer variables are
lost.

### wrong way to pass data between steps

=== "TypeScript"

    ```typescript
    --8<-- "examples/typescript/operations/steps/passing-data-wrong.ts"
    ```

=== "Python"

    ```python
    --8<-- "examples/python/operations/steps/passing-data-wrong.py"
    ```

=== "Java"

    ```java
    --8<-- "examples/java/operations/steps/passing-data-wrong.java"
    ```

=== "Go"

    ```go
    --8<-- "examples/go/operations/steps/passing-data-wrong.go"
    ```

=== "Rust"

    A step closure is `'static` and cannot borrow a local variable, so this example
    shares the variable through an `Arc<Mutex<String>>`. The value the step sets is
    still lost on replay.

    ```rust
    --8<-- "examples/rust/operations/steps/passing-data-wrong.rs"
    ```

=== "C#"

    ```csharp
    --8<-- "examples/csharp/operations/steps/passing-data-wrong.cs"
    ```

### correct way to pass data between steps

=== "TypeScript"

    ```typescript
    --8<-- "examples/typescript/operations/steps/passing-data-correct.ts"
    ```

=== "Python"

    ```python
    --8<-- "examples/python/operations/steps/passing-data-correct.py"
    ```

=== "Java"

    ```java
    --8<-- "examples/java/operations/steps/passing-data-correct.java"
    ```

=== "Go"

    ```go
    --8<-- "examples/go/operations/steps/passing-data-correct.go"
    ```

=== "Rust"

    ```rust
    --8<-- "examples/rust/operations/steps/passing-data-correct.rs"
    ```

=== "C#"

    ```csharp
    --8<-- "examples/csharp/operations/steps/passing-data-correct.cs"
    ```

## Nesting steps

You cannot nest steps. Do not attempt to invoke another step from inside a step. If you
want to group or nest operations, use a [child context](child-context.md).

## Concurrency

Do not run steps concurrently. For concurrent operations, see [map](map.md) and
[parallel](parallel.md).

To code your own concurrency use a [child context](child-context.md) to encapsulate each
concurrent code path.

## See also

- [Retries](../error-handling/retries.md)
- [Testing](../../testing/index.md)
- [Wait operations](wait.md)
- [Child contexts](child-context.md)

!!! info "Checkpoint consumption"

    Durable operations consume checkpoints. To understand how this operation affects
    your checkpoint usage, see
    [Checkpoint consumption](https://docs.aws.amazon.com/lambda/latest/dg/durable-execution-sdk.html#durable-operations-checkpoint-consumption).
