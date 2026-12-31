# Error handling

## Retry behavior

### Errors inside a step

When your code throws an exception from inside a step, the SDK retries the step
according to its [retry strategy](retries.md). The SDK checkpoints each retry attempt,
ends the Lambda invocation and then the backend re-invokes the Lambda function at the
required time. This means you do not consume compute time while waiting between retry
attempts.

### Errors outside a step

When your code throws an exception from outside a step, the SDK marks the execution as
`FAILED` and returns the error immediately. The SDK does not retry it. Wrap error-prone
code in a [step](../operations/step.md) for automatic retry.

## When retries exhaust

When a step exhausts all retry attempts, the SDK checkpoints the final error and throws
it to your handler. You can catch it there and handle it as required.

=== "TypeScript"

    ```typescript
    --8<-- "examples/typescript/sdk-reference/error-handling/basic-error-handling.ts"
    ```

=== "Python"

    ```python
    --8<-- "examples/python/sdk-reference/error-handling/basic-error-handling.py"
    ```

=== "Java"

    ```java
    --8<-- "examples/java/sdk-reference/error-handling/basic-error-handling.java"
    ```

=== "Go"

    The step body returns an error, and `Step` returns a `*durable.StepError` when no
    retry remains. Match it with `errors.As(err, &stepErr)` and read `stepErr.Message`.
    The wrapped `Err` is a stand-in rebuilt from the record, so matching the step body's
    own error type never succeeds. Return any other error unchanged. It can be the
    signal that the invocation is suspending, which matches no public type.

    ```go
    --8<-- "examples/go/sdk-reference/error-handling/basic-error-handling.go"
    ```

=== "Rust"

    The step body returns an error, and the step returns a `durable::OperationError` whose
    `kind()` is `durable::OperationErrorKind::Step` when no retry remains. When the
    failure reached the execution history, `err.wire()` returns a `durable::WireError`
    with its recorded type and message on the first run and on replay. Return any other
    error unchanged.

    ```rust
    --8<-- "examples/rust/sdk-reference/error-handling/basic-error-handling.rs"
    ```

=== "C#"

    ```csharp
    --8<-- "examples/csharp/sdk-reference/error-handling/basic-error-handling.cs"
    ```

## Replay throws the same error

When the SDK replays a completed operation from its checkpoint, it returns the
checkpointed result without re-running the step body. If the checkpointed result was an
error, the SDK re-throws that same error at the same point in your code. Your handler
sees the same exception it did on the original execution.

## Exception types

Each SDK wraps step failures in its own exception type. The type carries the original
error and the operation details.

=== "TypeScript"

    ```mermaid
    graph TD
      DOE[DurableOperationError]
      DOE --> StepError
      DOE --> CallbackError
      CallbackError --> CallbackExternalError
      CallbackError --> CallbackTimeoutError
      CallbackError --> CallbackSubmitterError
      DOE --> InvokeError
      DOE --> ChildContextError
      DOE --> PromiseCombinatorError
      DOE --> WaitForConditionError
      SIE["StepInterruptedError (retryStrategy callback only)"]
    ```

    ```typescript
    --8<-- "examples/typescript/sdk-reference/error-handling/exception-hierarchy.ts"
    ```

    `DurableOperationError` is the base class for all operation-level failures. Each
    subclass corresponds to a specific operation type. The `cause` property holds the
    original error your code threw.

    `CallbackError` is the parent class for callback failures. `CallbackExternalError`
    reports a failure the external entity sent through
    `SendDurableExecutionCallbackFailure`. `CallbackTimeoutError` signals a callback
    that exceeded its timeout. `CallbackSubmitterError` wraps a failure raised inside
    the submitter function. The SDK throws `CallbackError` directly only for internal
    callback failures that do not match a more specific subclass. Catch `CallbackError`
    to handle every callback failure with a single branch.

    `PromiseCombinatorError` wraps failures from the durable promise combinators
    `context.promise.all`, `context.promise.allSettled`, `context.promise.any`, and
    `context.promise.race`.

    The TypeScript SDK passes `StepInterruptedError` to your
    `retryStrategy(error, attempt)` callback when Lambda interrupts an at-most-once step
    before the SDK checkpoints the result. From `context.step(...)` the SDK throws a
    `StepError` whose `cause.name` equals `"StepInterruptedError"`. See
    [Step interrupted](#step-interrupted) below.

=== "Python"

    ```mermaid
    graph TD
      DEE[DurableExecutionsError]
      DEE --> ValidationError
      DEE --> SerDesError
      DEE --> UnrecoverableError
      DEE --> DOE[DurableOperationError]
      UnrecoverableError --> ExecutionError
      ExecutionError --> NonDeterministicExecutionError
      UnrecoverableError --> InvocationError
      InvocationError --> StepInterruptedError
      InvocationError --> RetryableSerDesError
      DOE --> StepError
      DOE --> InvokeError
      DOE --> ChildContextError
      DOE --> WaitForConditionError
      DOE --> BatchCompletionError
      DOE --> CallbackError
      CallbackError --> CallbackExternalError
      CallbackError --> CallbackTimeoutError
      CallbackError --> CallbackSubmitterError
    ```

    ```python
    --8<-- "examples/python/sdk-reference/error-handling/exception-hierarchy.py"
    ```

    `DurableExecutionsError` is the base class for all SDK exceptions.

    `DurableOperationError` is the base class for per-operation failures. `StepError`,
    `InvokeError`, `ChildContextError`, and `WaitForConditionError` each report a failure
    from the matching operation. `BatchCompletionError` reports a `map` or `parallel`
    batch that a custom completion predicate marked failed. Inspect the failure through
    its `error_type`, `message`, `data`, and `stack_trace` attributes. The SDK
    reconstructs a `DurableOperationError` stand-in carrying those fields on both the
    first run and replay, so the SDK does not preserve the original exception type.

    `CallbackError` is the parent class for callback failures. `CallbackExternalError`
    reports a failure the external entity sent through
    `SendDurableExecutionCallbackFailure`. `CallbackTimeoutError` signals a callback that
    exceeded its timeout. `CallbackSubmitterError` wraps a failure raised inside the
    submitter function. Catch `CallbackError` to handle every callback failure with a
    single branch.

    `SerDesError` reports a permanent serialization or deserialization failure and does
    not retry. `RetryableSerDesError` signals a transient one that fails the invocation
    so the backend retries it.

    `ExecutionError` fails the execution without retry. `InvocationError` causes Lambda to
    retry the entire invocation. Both carry a `termination_reason` attribute.
    `NonDeterministicExecutionError` is a subclass of `ExecutionError` that the SDK raises
    when replay diverges from the recorded execution history.

    `StepInterruptedError` is a subclass of `InvocationError`. The SDK raises it when an
    at-most-once step started but Lambda was interrupted before the SDK checkpointed the
    result. See [Step interrupted](#step-interrupted) below.

=== "Java"

    ```mermaid
    graph TD
      DEE[DurableExecutionException]
      DEE --> UDEE[UnrecoverableDurableExecutionException]
      DEE --> DOE[DurableOperationException]
      DEE --> SerDesException
      UDEE --> IllegalDurableOperationException
      UDEE --> NonDeterministicExecutionException
      DOE --> StepException
      DOE --> CallbackException
      StepException --> StepFailedException
      StepException --> StepInterruptedException
      CallbackException --> CallbackFailedException
    ```

    ```java
    --8<-- "examples/java/sdk-reference/error-handling/exception-hierarchy.java"
    ```

    `DurableExecutionException` is the base class for all SDK exceptions.

    `DurableOperationException` carries the failed `Operation` and its `ErrorObject`. Use
    `getOperation()`, `getErrorObject()`, and `getOperationStatus()` to inspect the failure.

    `StepFailedException` is thrown when a step exhausts all retry attempts.

    `StepInterruptedException` is thrown when an at-most-once step started but Lambda was
    interrupted before the SDK checkpointed the result. See
    [Step interrupted](#step-interrupted) below.

=== "Go"

    ```mermaid
    graph TD
      OE["OperationError"]
      SE[StepError]
      SIE[StepInterruptedError]
      IE[InvokeError]
      CE[CallbackError]
      CCE[ChildContextError]
      WCE[WaitForConditionError]
      RE[RetryError]
      CbE[CombinatorError]
      BE[BatchError]
      BCE[BatchCompletionError]
      NDE[NonDeterministicExecutionError]
      SE -. errors.As .-> OE
      SIE -. errors.As .-> OE
      IE -. errors.As .-> OE
      CE -. errors.As .-> OE
      CCE -. errors.As .-> OE
      WCE -. errors.As .-> OE
      RE -. errors.As .-> OE
      CbE -. errors.As .-> OE
      BE -. errors.As .-> OE
      BCE -. errors.As .-> OE
      NDE -. errors.As .-> OE
      CEE[CallbackExternalError] -->|embeds| CE
      CTE[CallbackTimeoutError] -->|embeds| CE
      CSE[CallbackSubmitterError] -->|embeds| CE
    ```

    ```go
    --8<-- "examples/go/sdk-reference/error-handling/exception-hierarchy.go"
    ```

    `errors.As(err, &opErr)` against `*OperationError` matches any operation failure.
    The dotted edges in the diagram show these `errors.As` matches. Read `opErr.Name`,
    `opErr.ErrorType`, and `opErr.Message`. The wrapped `Err` is a stand-in rebuilt from
    the record, so matching the body's own error type never succeeds.

    The three callback error types embed `CallbackError`, so one `errors.As` against
    `*CallbackError` matches an external failure, a timeout, and a submitter failure.
    `StepInterruptedError` and `StepError` are separate types. See [Step
    interrupted](#step-interrupted). `SerdesError`, `ClientError`, and `CheckpointError`
    are not operation errors, so a bare value of one does not match `*OperationError`. A
    step serdes failure surfaces as a `*StepError` whose `ErrorType` is `"SerdesError"`.
    Sentinels such as `ErrCallbackTimedOut`, `ErrInvokeTimedOut`, `ErrWrongGoroutine`,
    and `ErrWrongContext` match with `errors.Is`.

=== "Rust"

    ```mermaid
    graph TD
      OE[OperationError]
      OEK[OperationErrorKind]
      OE -->|"kind()"| OEK
      OEK --> SE["Step(StepError)"]
      OEK --> WE["Wait(WaitError)"]
      OEK --> IE["Invoke(InvokeError)"]
      OEK --> CE["Callback(CallbackError)"]
      OEK --> WCE["WaitForCondition(WaitForConditionError)"]
      OEK --> CCE["ChildContext(ChildContextError)"]
      OEK --> CbE["Combinator(CombinatorError)"]
      OEK --> NDE["NonDeterministicExecution(NonDeterministicExecutionError)"]
      SE -->|"kind()"| SEK[StepErrorKind]
      CE -->|"kind()"| CEK[CallbackErrorKind]
    ```

    ```rust
    --8<-- "examples/rust/sdk-reference/error-handling/exception-hierarchy.rs"
    ```

    Awaiting a durable operation returns `Result<T, durable::OperationError>`.
    `durable::OperationError::kind()` returns a `durable::OperationErrorKind` with one
    variant per operation type, and each variant holds that operation's error. Each
    operation error has its own `kind()`, such as `durable::StepError::kind()`, which
    returns a `durable::StepErrorKind`. Match on these enums. Every kind enum is
    `#[non_exhaustive]`, so a `match` needs a `_` arm. A non-exhaustive unit variant uses
    `{ .. }`, as in `durable::StepErrorKind::ExecutionFailed { .. }`.

    `durable::OperationError::wire()` returns the recorded failure as a
    `durable::WireError` with its type, message, data, and stack trace when a wire record
    exists. This works on the first run and on replay.
    `std::error::Error::source(&err)` first returns the operation-specific error. That
    error can carry the live cause, or a `durable::ReplayedFailure` with recorded fields
    on replay. Use `kind()` and `wire()` for behavior that must remain the same on replay.
    Print the whole source chain with `{err:#}`.

    `durable::OperationErrorKind::Callback` covers every callback failure. Its
    `durable::CallbackErrorKind` is `ExternalFailure` for a failure the external system
    sent through `SendDurableExecutionCallbackFailure` or a callback that ended
    `CANCELLED` or `STOPPED`, `TimedOut` for an overall timeout, `HeartbeatTimedOut` when
    no heartbeat arrived in time, `SubmitterFailed` for a submitter function that
    exhausted its retries, `DeserializationFailed` for an invalid payload, or `Internal`
    for an SDK or service failure. Match `durable::OperationErrorKind::Callback(_)` to
    handle every callback failure with a single branch.

    `durable::OperationErrorKind::NonDeterministicExecution` reports an operation that
    differs from the execution history or a recorded status that this SDK cannot
    interpret. The SDK fails the execution whatever the handler does with this error.

    `durable::StepErrorKind::Interrupted` reports an at-most-once step that Lambda
    interrupted before the SDK checkpointed the result. See
    [Step interrupted](#step-interrupted) below.

=== "C#"

    ```mermaid
    graph TD
      DEE[DurableExecutionException]
      DEE --> NonDeterministicExecutionException
      DEE --> StepException
      StepException --> StepInterruptedException
      DEE --> ChildContextException
      DEE --> InvokeException
      InvokeException --> InvokeFailedException
      InvokeException --> InvokeTimedOutException
      InvokeException --> InvokeStoppedException
      DEE --> CallbackException
      CallbackException --> CallbackFailedException
      CallbackException --> CallbackTimeoutException
      CallbackException --> CallbackSubmitterException
      DEE --> ParallelException
      DEE --> MapException
      DEE --> WaitForConditionException
      OCE["OperationCanceledException (System)"]
    ```

    ```csharp
    --8<-- "examples/csharp/sdk-reference/error-handling/exception-hierarchy.cs"
    ```

    `DurableExecutionException` is the base class for all SDK exceptions.

    `StepException` is thrown when a step exhausts all retry attempts. Its `ErrorType`,
    `ErrorData`, and `OriginalStackTrace` properties carry the details of the original
    exception. `StepInterruptedException` is a subclass thrown when an at-most-once step
    started but Lambda was interrupted before the SDK checkpointed the result. See
    [Step interrupted](#step-interrupted) below.

    `CallbackException` is the parent class for callback failures. `CallbackFailedException`
    reports a failure the external system sent, `CallbackTimeoutException` signals a
    callback (or heartbeat) timeout, and `CallbackSubmitterException` wraps a failure raised
    inside the submitter delegate. `InvokeException` (and its `InvokeFailedException`,
    `InvokeTimedOutException`, and `InvokeStoppedException` subclasses) reports chained-invoke
    failures.

    `OperationCanceledException` is a standard .NET exception, not a
    `DurableExecutionException`. The SDK surfaces it when the linked `CancellationToken`
    trips (workflow shutdown or cooperative short-circuit); it is treated as cancellation,
    not a step failure.

## Validation errors

The SDK does not retry validation errors. It reports a validation error when you pass an
invalid argument to an SDK operation, such as a negative duration.

=== "TypeScript"

    The SDK throws `TypeError` for invalid configuration values.

    ```typescript
    --8<-- "examples/typescript/sdk-reference/error-handling/validation-error.ts"
    ```

=== "Python"

    The SDK raises `ValidationError` for invalid configuration values.

    ```python
    --8<-- "examples/python/sdk-reference/error-handling/validation-error.py"
    ```

=== "Java"

    The SDK throws `IllegalArgumentException` for invalid configuration values.

    ```java
    --8<-- "examples/java/sdk-reference/error-handling/validation-error.java"
    ```

=== "Go"

    A constructor such as `NewRetryStrategy` returns a plain `error` for an invalid
    configuration, and its `Must` form, such as `MustNewRetryStrategy`, panics. An
    operation such as `Wait`, `Map`, or `Parallel` returns a plain `error` for an
    invalid argument or option. `Start` and `Wrap` panic on an invalid handler option.

    ```go
    --8<-- "examples/go/sdk-reference/error-handling/validation-error.go"
    ```

=== "Rust"

    A constructor that can reject a value returns a `Result`.
    `durable::builders::map_parallel::CompletionConfig::builder().build()` and
    `durable::builders::map_parallel::CompletionConfig::with_tolerated_failure_percentage`
    return a `durable::builders::map_parallel::CompletionConfigValidationError` when the
    tolerated failure percentage is NaN, infinite, or outside 0 to 100. `build()` also
    rejects a completion predicate combined with `min_successful`,
    `tolerated_failure_count`, or `tolerated_failure_percentage`.
    `durable::OperationSubType::new` returns a `durable::InvalidOperationSubType`, and
    `durable::Options::builder().build()` returns a `durable::OptionsValidationError`.

    Setting `max_concurrency(0)` on a map or parallel operation fails the execution, so
    the handler cannot catch it.

    ```rust
    --8<-- "examples/rust/sdk-reference/error-handling/validation-error.rs"
    ```

=== "C#"

    The SDK throws `ArgumentException` (or `ArgumentOutOfRangeException`) for invalid
    configuration values.

    ```csharp
    --8<-- "examples/csharp/sdk-reference/error-handling/validation-error.cs"
    ```

## Step interrupted

When you [configure a step](../operations/step.md#stepconfig) with at-most-once
semantics, the SDK runs the step body at most once per retry attempt. If Lambda is
interrupted after the step body starts but before the SDK checkpoints the result, the
SDK does not re-run that attempt. Instead, it passes a step-interrupted error to the
step's retry strategy. If the strategy retries, the step body runs again.

For operations with side effects that must not run more than once, such as charging a
payment or sending a notification, combine at-most-once semantics with a no-retry
strategy. When you catch a step-interrupted exception, check the external system to
determine whether the operation succeeded before deciding how to proceed.
A timeout or a lost reply from the external system also leaves the result unknown, even
though the step was not interrupted, so check there too before trying again.

=== "TypeScript"

    ```typescript
    --8<-- "examples/typescript/sdk-reference/error-handling/step-interrupted.ts"
    ```

=== "Python"

    ```python
    --8<-- "examples/python/sdk-reference/error-handling/step-interrupted.py"
    ```

=== "Java"

    ```java
    --8<-- "examples/java/sdk-reference/error-handling/step-interrupted.java"
    ```

=== "Go"

    Use `durable.WithSemantics(durable.AtMostOncePerRetry)` for a step with side effects
    that shouldn't run more than once. The SDK counts an interrupted attempt as a failed
    attempt, so the step's retry strategy decides whether a new attempt runs. When no
    retry remains, the step returns a `*StepError` whose `ErrorType` is
    `"StepInterruptedError"`. Match the rebuilt cause with
    `errors.As(err, &interruptedErr)`. `errors.As(err, &stepErr)` matches every step
    failure, so it alone does not identify an interruption.

    ```go
    --8<-- "examples/go/sdk-reference/error-handling/step-interrupted.go"
    ```

=== "Rust"

    Use `.semantics(durable::StepSemantics::AtMostOncePerRetry)` for a step with side
    effects that shouldn't run more than once. The SDK counts an interrupted attempt as
    a failed attempt, so the step's retry strategy decides whether a new attempt runs.
    When no retry remains, the step returns a `durable::OperationError` whose
    `durable::StepErrorKind` is `Interrupted`, and the record's error type is
    `StepInterruptedError`.

    ```rust
    --8<-- "examples/rust/sdk-reference/error-handling/step-interrupted.rs"
    ```

=== "C#"

    ```csharp
    --8<-- "examples/csharp/sdk-reference/error-handling/step-interrupted.cs"
    ```

## Serialization errors

The SDK serializes step results to checkpoint storage. The default serializer handles
standard types for each language. Custom serializers should throw the appropriate
exception type when they encounter a value they cannot handle.

=== "TypeScript"

    When a custom `Serdes` implementation throws during `serialize` or `deserialize`, the
    SDK throws `SerdesFailedError` as an unhandled exception. The durable functions backend
    retries the invocation.

    ```typescript
    --8<-- "examples/typescript/sdk-reference/error-handling/serdes-error.ts"
    ```

=== "Python"

    A custom `SerDes` signals a permanent failure by raising `SerDesError`: the SDK
    returns a `FAILED` status response and does not retry. For a transient failure, such
    as an offloading `SerDes` whose network call times out, raise `RetryableSerDesError`
    instead: the SDK fails the invocation so the backend retries it, rather than surfacing
    the failure to your code.

    ```python
    --8<-- "examples/python/sdk-reference/error-handling/serdes-error.py"
    ```

=== "Java"

    When serialization or deserialization fails, the SDK throws `SerDesException`. The
    executor catches it, returns a `FAILED` status response, and does not retry.

    ```java
    --8<-- "examples/java/sdk-reference/error-handling/serdes-error.java"
    ```

=== "Go"

    A custom `Serdes` returns an error from `Marshal` or `Unmarshal`. By default the
    failure is permanent. The operation fails with a `*SerdesError`, and a step serdes
    failure surfaces as a `*StepError` whose `ErrorType` is `"SerdesError"`. Return
    `durable.RetryableSerdesError(err)` to mark it transient so the backend re-invokes.

    ```go
    --8<-- "examples/go/sdk-reference/error-handling/serdes-error.go"
    ```

=== "Rust"

    A custom [`durable::Serdes`](../state/serialization.md) returns an error from
    `serialize` or `deserialize`. By default the failure is permanent. A step whose
    result fails to serialize records the failure and returns a `durable::OperationError`
    whose `durable::StepErrorKind` is `SerializationFailed`. A permanent failure while
    deserializing a recorded result returns the same kind to the handler and records
    nothing new.

    Wrap the error with `durable::serdes::RetryableSerdesError::new` to mark it transient.
    The SDK then ends the invocation without recording the serdes failure, and the
    backend invokes the function again. After a retryable deserialization failure, the
    next invocation decodes the recorded value again.

    ```rust
    --8<-- "examples/rust/sdk-reference/error-handling/serdes-error.rs"
    ```

=== "C#"

    The step result is serialized with the `ILambdaSerializer` registered on
    `ILambdaContext.Serializer`. When serialization or deserialization fails, the SDK
    surfaces the failure as an unhandled exception, returns a `FAILED` status, and does
    not retry.

    ```csharp
    --8<-- "examples/csharp/sdk-reference/error-handling/serdes-error.cs"
    ```

## See also

- [Retries](retries.md) Configure retry strategies and backoff
- [Steps](../operations/step.md) Step configuration and semantics
- [Serialization](../state/serialization.md) Custom serializers
