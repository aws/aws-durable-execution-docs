# DAG specification

!!! warning "Experimental"

    The DAG API is experimental in every SDK. It may change or be removed in a
    future release. The SDK entry points remain unexported until the DAG API is
    released.

## 1. Status and scope

This specification defines a directed acyclic graph, called a DAG, for the five
Durable Execution SDKs that implement it. The SDKs are JavaScript, Python,
Java, Go, and Rust. C# has no DAG API.

A DAG contains named tasks. Each task has one operation. A task can depend on
other tasks. The scheduler starts a task after all its dependencies reach a
terminal state. Independent ready tasks can run concurrently.

The design has four fixed decisions.

- One public method per operation registers a task. Each method calls the
    internal `task` path with a start function for its native operation.
    Section 3.2 defines that path.
- `dag` returns every task outcome in a `DagResult`. Each SDK gives typed access
    to one outcome by task name (section 6.4).
- DAG belongs to the core SDK in all five languages.
- Every public DAG symbol is experimental.

The DAG adds one container operation for the graph. Each task then uses its
native operation. A DAG with `N` single-operation tasks has `N + 1` operations.
A task does not add a wrapper operation.

### 1.1 Terms

A **task** is one named node. It has data dependencies, ordering dependencies, a
trigger rule, an optional `runIf` predicate, and one operation.

A **data dependency** is a task handle in the `deps` argument or in Java's
`reads(...)` call. It supplies an ordering edge and a result to operation
callbacks when the upstream task succeeds.

An **ordering dependency** is a task handle added with `.after(...)`. It
supplies an ordering edge only. It does not add a value to the resolved deps.

A **resolved deps** object contains values for data dependencies that succeeded.
A failed or skipped data dependency has no value.

The **scheduler** evaluates trigger rules, applies `runIf`, starts operations,
and builds the `DagResult`.

### 1.2 Normative language

The words **must**, **must not**, **should**, and **may** describe requirements.
A statement without one of these words still describes the required design when
it uses the present tense.

## 2. Entry points

The entry point runs the graph as a child context. The child context has SubType
`Dag`. Its name is the DAG name. Its result is a `DagResult`.

### 2.1 Signatures

=== "TypeScript"

    ```ts
    context.dag<
      THandles extends Record<string, AnyTaskHandle> = Record<never, never>,
    >(
      name: string,
      register: (dagCtx: DagContext) => THandles | void | Promise<THandles | void>,
      config?: DagConfig,
    ): DurablePromise<DagResult<THandles>>
    ```

=== "Python"

    ```python
    context.dag(
        register: Callable[[DagContext], object | None],
        *,
        name: str,
        config: DagConfig | None = None,
    ) -> DagResult
    ```

=== "Java"

    ```java
    DagResult dag(String name, Consumer<DagContext> register)
    DagResult dag(String name, Consumer<DagContext> register, DagConfig config)
    ```

    The signatures above are the final shape. Section 12 gives the staging of
    the Java entry point.

=== "Go"

    ```go
    func Dag(
        ctx Context,
        name string,
        register func(*DagBuilder) error,
        opts ...DagOption,
    ) (*DagResult, error)
    ```

    The signature above is the final shape. Section 12 gives the staging of
    the Go entry point.

=== "Rust"

    ```rust
    pub fn dag<F>(&self, register: F) -> DagBuilder
    where
        F: FnOnce(&mut DagContext);
    ```

    The Rust builder requires `.name(...)`. It supports `.max_concurrency(...)`,
    `.default_trigger_rule(...)`, and `.nesting(...)`. `max_concurrency`
    defaults to 40 when it is omitted.

The JavaScript `register` callback returns a record of handles. The record
provides result types only. The SDK does not use it to order or identify tasks.
A JavaScript registration callback may be async. Each task method still runs
synchronously when it is called. Registration closes when the callback's
returned promise resolves. When the callback returns `void` or `Promise<void>`,
`THandles` stays `Record<never, never>`, so a task result such as
`result.tasks.someTask?.result` has type `unknown`.

Python, Java, Go, and Rust use their native optional-configuration style. Go
uses package functions because Go methods cannot declare type parameters.

A DAG inside a `context.promise.*` combinator is not supported. To run several
DAGs or a DAG next to other work, use a `map` task or a child-context task.

### 2.2 Entry point and one task

=== "TypeScript"

    ```ts
    const result = await context.dag("diamond", (d) => {
      const fetch = d.step(
        "fetch",
        [],
        async (_deps, _ctx): Promise<number> => 10,
      );
      return { fetch };
    });

    const value = result.tasks.fetch.result;
    ```

=== "Python"

    ```python
    def register(d):
        fetch = d.step(
            lambda deps, step_context: 10,
            name="fetch",
            deps=[],
        )
        return {"fetch": fetch}

    result = context.dag(register, name="diamond")
    value = result.results["fetch"].result
    ```

=== "Java"

    ```java
    DagResult result = context.dag("diamond", d -> {
        var fetch = d.step(
                "fetch", Integer.class, (deps, stepContext) -> 10);
    });
    ```

=== "Go"

    ```go
    result, err := durable.Dag(ctx, "diamond", func(d *durable.DagBuilder) error {
        fetch := dag.Step(d, "fetch", nil,
            func(_ dag.Deps, _ durable.StepContext) (int, error) {
                return 10, nil
            })
        _ = fetch
        return nil
    })
    ```

=== "Rust"

    ```rust
    let result = ctx
        .dag(|d| {
            let fetch = d
                .step(|_deps, _step_context| async { Ok(10) })
                .name("fetch");
            let _ = fetch;
        })
        .name("diamond")
        .await?;
    ```

## 3. Task registration

### 3.1 Public task methods

The public way to add a task is one method per operation on the DAG context.
Each method mirrors the native operation. Each method registers exactly one
task. The task name is the native operation name. A task does not add an
operation of its own.

Every public method calls the internal `task` path in section 3.2. That path
registers the method's operation. So a DAG with `N` single-operation tasks has
`N + 1` operations, including the DAG container.

Code that needs several operations in one task uses `runInChildContext`. The
task has one child-context operation. Its callback receives the child durable
context. The callback calls its operations on that child context.

The DAG context has no `dag` or `parallel` task method. To run a nested DAG or a
parallel inside a task, register a `runInChildContext` task. Its callback
receives resolved deps first and the child durable context second. The callback
calls `dag` or `parallel` on that child context. `map` stays a task method.

The per-language signatures are below. The `deps` argument declares data
dependencies. Java declares them with `.reads(...)` instead. The task
callback types take `deps` first, also when the task has no data dependencies.
Section 3.2 defines the callback argument order and resolved deps access.

The task config carries `runIf`. JavaScript combines it with the operation
config in the method's `config` argument. Python uses the `run_if` keyword. Java
uses `TaskHandle.runIf(...)`. Go uses the `WithRunIf` option. Rust uses the
builder method `.run_if(...)`.

#### TypeScript

```ts
interface TaskConfig<TDeps extends readonly AnyTaskHandle[]> {
  runIf?: (deps: DepsMap<TDeps>) => boolean;
}

export interface DagContext<TLogger extends DurableLogger = DurableLogger> {
  step<TName extends string, TDeps extends readonly AnyTaskHandle[], TResult>(
    name: TName,
    deps: TDeps,
    fn: StepTaskFn<TDeps, TResult>,
    config?: StepConfig<TResult> & TaskConfig<TDeps>,
  ): TaskHandle<TName, TResult>;

  wait<TName extends string, TDeps extends readonly AnyTaskHandle[]>(
    name: TName,
    deps: TDeps,
    duration: Duration,
    config?: TaskConfig<TDeps>,
  ): TaskHandle<TName, void>;

  invoke<
    TName extends string,
    TDeps extends readonly AnyTaskHandle[],
    TIn,
    TOut,
  >(
    name: TName,
    funcId: string,
    deps: TDeps,
    payloadFn: PayloadTaskFn<TDeps, TIn>,
    config?: InvokeConfig<TIn, TOut> & TaskConfig<TDeps>,
  ): TaskHandle<TName, TOut>;

  waitForCondition<
    TName extends string,
    TDeps extends readonly AnyTaskHandle[],
    TState,
  >(
    name: TName,
    deps: TDeps,
    check: CheckTaskFn<TDeps, TState, TLogger>,
    config: WaitForConditionConfig<TState> & TaskConfig<TDeps>,
  ): TaskHandle<TName, TState>;

  runInChildContext<
    TName extends string,
    TDeps extends readonly AnyTaskHandle[],
    TResult,
  >(
    name: TName,
    deps: TDeps,
    fn: ChildTaskFn<TDeps, TResult, TLogger>,
    config?: ChildConfig<TResult> & TaskConfig<TDeps>,
  ): TaskHandle<TName, TResult>;

  map<
    TName extends string,
    TDeps extends readonly AnyTaskHandle[],
    TIn,
    TOut,
  >(
    name: TName,
    deps: TDeps,
    items: MapItems<TDeps, TIn>,
    mapFunc: MapFunc<TIn, TOut, TLogger>,
    config?: MapConfig<TIn, TOut> & TaskConfig<TDeps>,
  ): TaskHandle<TName, BatchResult<TOut>>;

  waitForCallback<
    TName extends string,
    TDeps extends readonly AnyTaskHandle[],
    TResult = string,
  >(
    name: TName,
    deps: TDeps,
    submitter: SubmitterTaskFn<TDeps, TLogger>,
    config?: WaitForCallbackConfig<TResult> & TaskConfig<TDeps>,
  ): TaskHandle<TName, TResult>;
}
```

`MapItems` is an array, or a function that returns an array. The function
receives resolved deps. It runs at task execution time. It must be synchronous
and deterministic.

`PayloadTaskFn` computes the invoke payload from resolved deps. It may return
a value or a promise. It does not receive a durable context.

`SubmitterTaskFn` receives resolved deps, the callback ID, and the native
callback context. `CheckTaskFn` receives resolved deps, state, and the native
check context. `ChildTaskFn` receives resolved deps and the child durable
context.

#### Python

Python uses `name` and `deps` as keyword arguments. `run_if` is keyword-only.

```python
class DagContext:
    def step(
        self,
        func: Callable[[Deps, StepContext], T],
        *,
        name: str,
        deps: Sequence[TaskHandle] = (),
        config: StepConfig | None = None,
        run_if: Callable[[Deps], bool] | None = None,
    ) -> TaskHandle[T]: ...

    def wait(
        self,
        duration: Duration,
        *,
        name: str,
        deps: Sequence[TaskHandle] = (),
        run_if: Callable[[Deps], bool] | None = None,
    ) -> TaskHandle[None]: ...

    def invoke(
        self,
        function_name: str,
        payload: P | Callable[[Deps], P],
        *,
        name: str,
        deps: Sequence[TaskHandle] = (),
        config: InvokeConfig[P, R] | None = None,
        run_if: Callable[[Deps], bool] | None = None,
    ) -> TaskHandle[R]: ...

    def wait_for_condition(
        self,
        check: Callable[[Deps, T, WaitForConditionCheckContext], T],
        config: WaitForConditionConfig[T],
        *,
        name: str,
        deps: Sequence[TaskHandle] = (),
        run_if: Callable[[Deps], bool] | None = None,
    ) -> TaskHandle[T]: ...

    def run_in_child_context(
        self,
        func: Callable[[Deps, DurableContext], T],
        *,
        name: str,
        deps: Sequence[TaskHandle] = (),
        config: ChildConfig | None = None,
        run_if: Callable[[Deps], bool] | None = None,
    ) -> TaskHandle[T]: ...

    def map(
        self,
        items: Sequence[U] | Callable[[Deps], Sequence[U]],
        func: Callable[[DurableContext, U, int, Sequence[U]], T],
        *,
        name: str,
        deps: Sequence[TaskHandle] = (),
        config: MapConfig | None = None,
        run_if: Callable[[Deps], bool] | None = None,
    ) -> TaskHandle[BatchResult[T]]: ...

    def wait_for_callback(
        self,
        submitter: Callable[[Deps, str, WaitForCallbackContext], None],
        *,
        name: str,
        deps: Sequence[TaskHandle] = (),
        config: WaitForCallbackConfig | None = None,
        run_if: Callable[[Deps], bool] | None = None,
    ) -> TaskHandle[Any]: ...
```

#### Java

Java methods have no `deps` argument. They declare data dependencies with
`.reads(...)` from section 3.3. Each method also has a `TypeToken<T>` overload
where it takes `Class<T>`. Each method has an overload with the operation
config.

```java
public final class DagContext {
    <T> TaskHandle<T> step(
            String name, Class<T> type, StepTaskFunction<T> fn);
    <T> TaskHandle<T> step(
            String name, Class<T> type, StepTaskFunction<T> fn, StepConfig config);

    TaskHandle<Void> wait(String name, Duration duration);

    <I, O> TaskHandle<O> invoke(
            String name,
            String functionName,
            PayloadTaskFunction<I> payloadFn,
            Class<O> resultType);
    <I, O> TaskHandle<O> invoke(
            String name,
            String functionName,
            PayloadTaskFunction<I> payloadFn,
            Class<O> resultType,
            InvokeConfig config);

    <T> TaskHandle<T> waitForCondition(
            String name,
            Class<T> stateType,
            CheckTaskFunction<T> check);
    <T> TaskHandle<T> waitForCondition(
            String name,
            Class<T> stateType,
            CheckTaskFunction<T> check,
            WaitForConditionConfig<T> config);

    <T> TaskHandle<T> runInChildContext(
            String name, Class<T> resultType, ChildTaskFunction<T> fn);
    <T> TaskHandle<T> runInChildContext(
            String name,
            Class<T> resultType,
            ChildTaskFunction<T> fn,
            RunInChildContextConfig config);

    <I, O> TaskHandle<MapResult<O>> map(
            String name,
            Collection<I> items,
            Class<O> resultType,
            MapFunction<I, O> mapFunc);
    <I, O> TaskHandle<MapResult<O>> map(
            String name,
            Collection<I> items,
            Class<O> resultType,
            MapFunction<I, O> mapFunc,
            MapConfig config);
    <I, O> TaskHandle<MapResult<O>> map(
            String name,
            MapItemsTaskFunction<I> items,
            Class<O> resultType,
            MapFunction<I, O> mapFunc);
    <I, O> TaskHandle<MapResult<O>> map(
            String name,
            MapItemsTaskFunction<I> items,
            Class<O> resultType,
            MapFunction<I, O> mapFunc,
            MapConfig config);

    <T> TaskHandle<T> waitForCallback(
            String name,
            Class<T> resultType,
            CallbackTaskFunction submitter);
    <T> TaskHandle<T> waitForCallback(
            String name,
            Class<T> resultType,
            CallbackTaskFunction submitter,
            WaitForCallbackConfig config);
}
```

The callback helper types are:

```java
@FunctionalInterface
interface StepTaskFunction<T> {
    T apply(Deps deps, StepContext context);
}

@FunctionalInterface
interface PayloadTaskFunction<I> {
    I apply(Deps deps);
}

@FunctionalInterface
interface CheckTaskFunction<T> {
    WaitForConditionResult<T> check(
            Deps deps, T state, StepContext context);
}

@FunctionalInterface
interface ChildTaskFunction<T> {
    T apply(Deps deps, DurableContext context);
}

@FunctionalInterface
interface MapItemsTaskFunction<I> {
    Collection<I> items(Deps deps);
}

@FunctionalInterface
interface CallbackTaskFunction {
    void submit(Deps deps, String callbackId, StepContext context);
}
```

`MapFunction` keeps its native callback shape. The map items function is the
map task's deps-aware callback.

#### Go

Go uses package functions in the `dag` package, because Go methods cannot
declare type parameters. Section 12 gives the staging of the Go entry point.
Task handles and the builder belong to the `durable` package. Each function
takes the DAG builder as its first argument.

```go
func Step[T any](
    d *durable.DagBuilder,
    name string,
    deps []AnyHandle,
    fn func(Deps, durable.StepContext) (T, error),
    opts ...Option,
) TaskHandle[T]

func Wait(
    d *durable.DagBuilder,
    name string,
    deps []AnyHandle,
    duration time.Duration,
    opts ...Option,
) TaskHandle[Void]

func Invoke[O, I any](
    d *durable.DagBuilder,
    name string,
    functionID string,
    deps []AnyHandle,
    payload func(Deps) (I, error),
    opts ...Option,
) TaskHandle[O]

func WaitForCondition[S any](
    d *durable.DagBuilder,
    name string,
    deps []AnyHandle,
    check func(Deps, durable.StepContext, S) (S, error),
    cfg durable.ConditionConfig[S],
    opts ...Option,
) TaskHandle[S]

func RunInChildContext[O any](
    d *durable.DagBuilder,
    name string,
    deps []AnyHandle,
    fn func(Deps, durable.Context) (O, error),
    opts ...Option,
) TaskHandle[O]

func Map[I, O any](
    d *durable.DagBuilder,
    name string,
    deps []AnyHandle,
    items func(Deps) ([]I, error),
    fn func(durable.Context, I, int) (O, error),
    opts ...Option,
) TaskHandle[BatchResult[O]]

func WaitForCallback[O any](
    d *durable.DagBuilder,
    name string,
    deps []AnyHandle,
    submitter func(Deps, durable.StepContext, string) error,
    opts ...Option,
) TaskHandle[O]
```

`RunInChildContext` is the `runInChildContext` operation. `Map` takes an items
function. The items function receives resolved deps. It returns the items to
map over. This keeps the Go type checks at compile time. `Option` is the common
task option type. It includes `WithRunIf` and the native operation options.

#### Rust

Rust uses builders. Each method returns a task builder. Every task builder has
these common methods:

```rust
pub fn name(self, name: impl Into<String>) -> Self;
pub fn deps(self, deps: &[&dyn AnyTaskHandle]) -> Self;
pub fn after(self, deps: &[&dyn AnyTaskHandle]) -> Self;
pub fn trigger_rule(self, rule: TriggerRule) -> Self;
pub fn run_if<F>(self, predicate: F) -> Self
where
    F: Fn(&Deps) -> bool + Send + Sync + 'static;
```

Each task builder also exposes the native operation's configuration methods.
Task builders do not implement `Future`. They do not expose `.future()`,
`.spawn()`, or execution methods.

The operation methods are:

```rust
impl DagContext {
    pub fn step<O, F, Fut>(&self, f: F) -> StepTaskBuilder<O, F, Fut>
    where
        F: FnOnce(Deps, StepContext) -> Fut + Clone + Send + 'static,
        Fut: Future<Output = Result<O, BoxError>> + Send + 'static;

    pub fn wait(&self, duration: Duration) -> WaitTaskBuilder;

    pub fn invoke<O, I, P>(
        &self,
        function_id: &str,
        payload: P,
    ) -> InvokeTaskBuilder<O, I, P>
    where
        P: FnOnce(Deps) -> Result<I, BoxError> + Send + 'static;

    pub fn wait_for_condition<S, F, Fut>(
        &self,
        check: F,
        initial_state: S,
    ) -> WaitForConditionTaskBuilder<S, F, Fut>
    where
        F: Fn(Deps, StepContext, S) -> Fut + Send + Sync + 'static,
        Fut: Future<Output = Result<S, BoxError>> + Send + 'static;

    pub fn run_in_child_context<O, F, Fut>(
        &self,
        f: F,
    ) -> ChildTaskBuilder<O, F, Fut>
    where
        F: FnOnce(Deps, DurableContext) -> Fut + Send + 'static,
        Fut: Future<Output = Result<O, BoxError>> + Send + 'static;

    pub fn map<I, O, F, Fut, G>(
        &self,
        items: G,
        f: F,
    ) -> MapTaskBuilder<I, O, F, Fut>
    where
        G: FnOnce(Deps) -> Result<Vec<I>, BoxError> + Send + 'static,
        F: Fn(DurableContext, I, usize) -> Fut + Send + Sync + 'static,
        Fut: Future<Output = Result<O, BoxError>> + Send + 'static;

    pub fn wait_for_callback<O, F, Fut>(
        &self,
        submitter: F,
    ) -> WaitForCallbackTaskBuilder<O, F, Fut>
    where
        F: FnOnce(Deps, StepContext, String) -> Fut + Clone + Send + 'static,
        Fut: Future<Output = Result<(), BoxError>> + Send + 'static;
}
```

The map builder produces `BatchResult<O>` as the task result. The map items
function receives resolved deps. It returns the items to map over. The map
function keeps its native shape.

### 3.2 Internal task path

Every public task method calls one internal registration path:

```text
task(name, deps, config, start) -> TaskHandle
```

`name` is the operation name. The public method passes it. `deps` contains data
dependencies. `config` contains `runIf` and the native operation config.

`start` runs the method's native operation under the task ID. It uses the
explicit-ID path from section 4.3. The scheduler calls `start` at task
execution time, not during registration.

`task` is internal in every SDK. It is not exported. It is not part of the
public SDK documentation. Only SDK code can call it.

Each public method maps to one native operation:

| Method              | Operation          | Arguments after any deps-aware callback                    |
| ------------------- | ------------------ | ---------------------------------------------------------- |
| `step`              | Step               | Function, optional step config                             |
| `wait`              | Wait               | Duration                                                   |
| `invoke`            | Chained invoke     | Function ID, payload function, optional invoke config      |
| `waitForCondition`  | Wait for condition | Check function, wait-for-condition config                  |
| `runInChildContext` | Child context      | Child function, optional child config                      |
| `map`               | Map                | Items or items function, map function, optional map config |
| `waitForCallback`   | Wait for callback  | Submitter, optional wait-for-callback config               |

Python and Rust use snake_case for multiword method names.

The operation config is the existing native operation config. DAG does not
define a second retry or serialization model. The task name supplies the
operation name.

#### Callback argument order

Every task callback in every SDK receives resolved deps first. Decision 13.7
lists the task callbacks. This also holds when the task has no data
dependencies. A no-deps task receives an empty deps object.

For example, a TypeScript step callback has this form:

```ts
type StepTaskFn<TDeps extends readonly AnyTaskHandle[], TResult> = (
  deps: DepsMap<TDeps>,
  context: StepContext,
) => Promise<TResult>;
```

#### Resolved deps access

A callback reads a data dependency result through its language's deps API. The
API exposes the value only when that dependency is `SUCCEEDED`. A `FAILED` or
`SKIPPED` data dependency has no value.

| Language   | Read a successful dependency result | Result for `FAILED` or `SKIPPED` |
| ---------- | ----------------------------------- | -------------------------------- |
| TypeScript | `deps.fetch`                        | `undefined`                      |
| Python     | `deps[fetch]`                       | Raises `KeyError`                |
| Java       | `deps.get(fetch)`                   | Empty `Optional<T>`              |
| Go         | `durable.Get(deps, fetch)`          | Zero value and a non-nil error   |
| Rust       | `deps.get(&fetch)`                  | `Err(DepsError)`                 |

A trigger rule can start a task with a failed or skipped data dependency. For
example, `ALL_DONE` and `ANY_FAILED` can do this. The callback must handle the
absent value. The SDK must not supply a stale or fabricated value.

**TypeScript.** `DepsMap<TDeps>` has one property per data dependency, keyed by
the handle's task name. The property type is the dependency's result type
unioned with `undefined`. For an empty `deps` list, `DepsMap<readonly []>` is
the empty object type `{}`. A no-deps callback still receives the deps object.

```ts
// fetch: TaskHandle<"fetch", number>
const doubled = d.step(
  "doubled",
  [fetch],
  async (deps, _ctx): Promise<number> => deps.fetch! * 2,
);
```

**Python.** `Deps` is a read-only, handle-keyed accessor:

```python
class Deps:
    def __getitem__(self, handle: TaskHandle[T]) -> T: ...
```

`deps[fetch]` returns the dependency result for a successful dependency. It
raises `KeyError` when the dependency is `FAILED` or `SKIPPED`. The generic
method signature lets a type checker infer `T` from the handle.

**Java.** `Deps` exposes:

```java
<T> Optional<T> get(TaskHandle<T> handle);
```

The optional contains the result only when the dependency succeeded. It is
empty for a `FAILED` or `SKIPPED` dependency.

**Go.** `Get` is a generic package function, because Go methods cannot declare
type parameters:

```go
func Get[T any](deps Deps, h TaskHandle[T]) (T, error)
```

`Get` returns the result and `nil` for a successful dependency. For a `FAILED`
dependency, it returns the zero value and an error that wraps the dependency's
native error. For a `SKIPPED` dependency, it returns the zero value and an
`ErrTaskSkipped` error that carries the task name and skip reason.

**Rust.** `Deps::get` is generic over the handle's result type:

```rust
pub enum DepsError {
    TaskFailed { task: String, source: BoxError },
    TaskSkipped { task: String, reason: SkipReason },
}

impl Deps {
    pub fn get<T: Clone>(&self, handle: &TaskHandle<T>) -> Result<T, DepsError>;
}
```

`get` returns a clone of the result for a successful dependency. It returns
`TaskFailed` for a `FAILED` dependency and `TaskSkipped` for a `SKIPPED`
dependency. `SkipReason` is `UpstreamFailed`, `TriggerRule`, or
`RunIfPredicate`. `DepsError` implements `std::error::Error`, so a callback can
use `deps.get(&fetch)?`.

A failed or skipped data dependency has no entry in resolved deps. A callback
must not receive a stale or fabricated value for it.

A wait duration cannot depend on a task result.

### 3.3 Task config and handles

Task config has one optional member, `runIf`. It must be synchronous and
deterministic. It receives resolved deps. It runs after the trigger rule
permits the task and before the operation starts.

The per-language spelling is in section 3.1. JavaScript combines `runIf` with
the operation config. Python uses the `run_if` keyword. Java uses
`TaskHandle.runIf(...)`. Go uses the `WithRunIf` option. Rust uses the builder
method `.run_if(...)`.

`TaskHandle<TName, TResult>` has these chainable methods:

```ts
type TriggerRule =
  | "ALL_SUCCESS"
  | "ALL_FAILED"
  | "ALL_DONE"
  | "ANY_SUCCESS"
  | "ANY_FAILED"
  | "NONE_FAILED";

interface TaskHandle<TName extends string, TResult> {
  after(...deps: readonly AnyTaskHandle[]): this;
  triggerRule(rule: TriggerRule): this;
}
```

A string literal such as `"NONE_FAILED"` is a valid `TriggerRule`.

Python uses `after(*handles)` and `trigger_rule(rule)`. Go uses `After` and
`TriggerRule`. Rust uses `after` and `trigger_rule`.

`.after(...)` adds ordering dependencies. It does not add values to resolved
deps. The added edges participate in the trigger rule. A later `.triggerRule`
call replaces the earlier rule for that task.

The chainable methods work only while registration is open. Section 3.5
gives the result of a call after registration closes.

Java declares all four chainable methods:

```java
TaskHandle<T> after(TaskHandle<?>... deps);
TaskHandle<T> triggerRule(TriggerRule rule);
TaskHandle<T> reads(TaskHandle<?>... deps);
TaskHandle<T> runIf(Predicate<Deps> predicate);
```

`reads(...)` adds data dependencies after the task method call. It returns the
same handle, like `.after(...)`, so calls can chain. A dependency added with
`reads` is read through `Deps.get(handle)` and counts for the trigger rule
exactly like a dependency in another SDK's `deps` argument. Only Java has
`reads`. `reads` is the general Java data-dependency API for every task method.

`runIf(...)` sets the task predicate. It returns the same handle.

```java
var fetch = d.step(
        "fetch", Integer.class, (deps, stepContext) -> 10);
var doubled = d.step(
        "doubled", Integer.class, (deps, stepContext) ->
                deps.get(fetch).orElseThrow() * 2)
    .reads(fetch);
```

### 3.4 Registration errors

Registration must complete before any task starts. A registration error throws
at once from the call that caused it. No task operation events are written.

| Condition                                                          | Error                       |
| ------------------------------------------------------------------ | --------------------------- |
| Invalid task name                                                  | `DagInvalidTaskNameError`   |
| Duplicate task name                                                | `DagDuplicateTaskError`     |
| Handle from another DAG, or not created by this DAG's registration | `DagForeignDependencyError` |
| Dependency cycle                                                   | `DagCycleError`             |

A foreign dependency is a handle that does not belong to this DAG. The handle
can come from another DAG. It can also be a handle that this DAG's
registration did not create.

`.after(...)` and Java `.reads(...)` can add edges after the task method
returns. Cycle validation must include those edges. The cycle check runs when
registration closes.

Do not catch errors from DAG task methods inside `register`. A caught
registration error leaves the DAG in a state the SDK does not check.

Rust task methods return no error. Rust records a registration failure and
reports it from the awaited DAG operation. When several failures occur, the
DAG reports the first one.

A task method called after registration closes throws
`DagRegistrationClosedError` at the call. Section 3.5 gives the
late-registration cases and the Rust behavior.

Every DAG error is also an operation error. This rule covers every
registration error and `DagPredicateError`. The following table names the
operation error base for each DAG error:

| DAG error                    | JavaScript base         | Python base             | Java base                   | Go `errors.As` target     | Rust value        |
| ---------------------------- | ----------------------- | ----------------------- | --------------------------- | ------------------------- | ----------------- |
| `DagInvalidTaskNameError`    | `DurableOperationError` | `DurableOperationError` | `DurableOperationException` | `*durable.OperationError` | `OperationError`  |
| `DagDuplicateTaskError`      | `DurableOperationError` | `DurableOperationError` | `DurableOperationException` | `*durable.OperationError` | `OperationError`  |
| `DagForeignDependencyError`  | `DurableOperationError` | `DurableOperationError` | `DurableOperationException` | `*durable.OperationError` | `OperationError`  |
| `DagCycleError`              | `DurableOperationError` | `DurableOperationError` | `DurableOperationException` | `*durable.OperationError` | `OperationError`  |
| `DagPredicateError`          | `DurableOperationError` | `DurableOperationError` | `DurableOperationException` | `*durable.OperationError` | `OperationError`  |
| `DagRegistrationClosedError` | `DurableOperationError` | `DurableOperationError` | `DurableOperationException` | `*durable.OperationError` | execution failure |

Java appends `Exception` to exception type names. Go returns the corresponding
error values. Each Go value matches `*durable.OperationError` through
`errors.As`. Rust returns the corresponding `OperationError` value. Its
`OperationErrorKind` identifies the DAG error.

A late Rust call returns no error. Section 3.5 lists the late Rust calls that
fail the execution.

The SDK must reconstruct these error types from checkpoints. This includes
`DagRegistrationClosedError` in JavaScript, Python, Java, and Go.

### 3.5 Context misuse and late registration

#### Context misuse inside a DAG

The `register` callback receives only the DAG context. A developer can still
reach an outer `DurableContext` through a closure. An operation on that outer
context while the DAG body runs is a developer error. It is the same error as
an operation on a parent context inside a native child context.

The error can happen in three places:

- an operation on the outer context inside `register`;
- an operation on the outer context inside a task callback; and
- an operation on the outer context inside a `runInChildContext` task, instead
    of the child context that the task receives.

The outer operation takes the outer context's next counter ID. Replay of a
completed DAG replays each task through its native operation (section 8.2). A
step task with a checkpoint returns it and does not run its callback again. So
an outer operation inside that callback does not run again, and every later
operation on the outer context gets a different ID. Replay then fails or
returns a wrong result.

The DAG adds no new check. Each SDK keeps its existing behavior for a parent
context used inside a child context:

| SDK    | Behavior                                                                                                                                        |
| ------ | ----------------------------------------------------------------------------------------------------------------------------------------------- |
| JS     | `validateContextUsage` rejects a parent or sibling context. The message starts with `Context usage error` and says `parent or sibling context`. |
| Python | No check. The SDK documents the rule.                                                                                                           |
| Java   | No check. The SDK documents the rule.                                                                                                           |
| Go     | An operation on a context that is not the innermost active context returns `ErrWrongContext`.                                                   |
| Rust   | The SDK records a context-usage error that names the operation and the contexts. The execution fails.                                           |

The DAG documentation states the rule: inside `register` and inside a task, use
only `d` and the context that the task receives.

A step task callback receives a `StepContext`. `StepContext` has no durable
operations. So a step callback cannot call a durable operation on its own
context. A `runInChildContext` task callback receives a child durable context.
It must use that child context for its operations.

JavaScript also has the ESLint rule `no-nested-durable-operations`. The rule
catches the closure case before deploy where it applies. It rejects use of the
same context object inside its own durable operation.

#### Late registration

Registration closes when `register` returns. In JavaScript, it closes when the
callback's returned promise resolves. In JavaScript, Python, Java, and Go,
calling any task method on `d` after that point throws
`DagRegistrationClosedError` at the call.

The error covers these cases:

- a task method called inside a running task;
- a task method called after an `await` in a task callback; and
- a task method called from a stored reference to `d`.

The same error covers the chainable handle methods. After registration
closes, these calls throw `DagRegistrationClosedError`:

- in JavaScript, Python, Java, and Go: `.after` and `.triggerRule`, in each
    language's spelling (section 3.3);
- in Java only: `.reads` and `.runIf`.

In Rust, a late `.name(...)` call or a late method on a named builder or a
handle fails the execution instead, as the Rust paragraph below states.

The DAG documentation states the rule: do not keep the DAG context or a task
handle for registration after `register` returns. A task method or chainable
handle method called after that throws `DagRegistrationClosedError`. In Rust,
the calls that the Rust paragraph below lists fail the execution.

JavaScript, Python, and Go use `DagRegistrationClosedError`. Java uses
`DagRegistrationClosedException`. The error is an operation error. The SDK
reconstructs it from checkpoints like the other DAG errors.

Rust task methods and task builder methods return no error. A Rust task
exists only after `.name(...)`. After registration closes, `.name(...)` and
the methods that change a task record a fatal `DagRegistrationClosedError`
that names the task. The execution fails. These are the methods on a named
builder, such as `.deps(...)`, `.after`, `.run_if`, and the native config
methods `retry_strategy` and `serdes`, and `TaskHandle::after`.
`TaskHandle::name` and `TaskHandle::task_id` never fail. A task callback reads
a dependency through its handle after `register` returns (section 3.2).
`.trigger_rule` follows the same rule when it is added (section 12). This is the same path as the Rust
context-usage error in the table above.

A late Rust task method, such as `d.step(f)`, records nothing. A setter on an
unnamed builder also records nothing. No task exists until `.name(...)`, so
these calls have no task to fail.

In the other SDKs, a late call inside a task callback fails only that task,
unless the callback catches the error. In Rust, a late `.name(...)` call or a
late call that changes a task fails the execution.

## 4. Task names and IDs

### 4.1 Names

A task name must:

- match `^[a-zA-Z0-9_]+$`;
- contain 1 to 100 characters;
- not contain the substring `DAG_NODE_T_`.

The substring check is case-sensitive. It prevents a task name from creating an
ambiguous ID boundary.

A task name allows only `A-Z`, `a-z`, `0-9`, and `_`. A UUID or an ARN contains
other characters, such as `-` and `:`. So a name built from such an ID must be
mapped to the allowed characters by the caller. The DAG documentation states
the rule: the mapping must not map two different IDs to the same name. A
duplicate name fails registration with `DagDuplicateTaskError`.

### 4.2 IDs

The logical task ID is:

```text
{dagId}-DAG_NODE_T_{name}
```

`dagId` is the logical ID of the DAG container. The SDK applies its normal
entity-ID hash before it writes the ID to history. The same rule applies at
every nesting level.

A task ID depends on the DAG scope and task name only. It does not depend on:

- registration order;
- start or completion order;
- retry attempts;
- replay order;
- completion order in another concurrent task.

A nested DAG has a different `dagId`. So the same task name in an outer DAG and
an inner DAG produces different IDs.

The scheduler runs each task operation under this ID through the explicit-ID
path in section 4.3. Task operation IDs do not advance the context's counter.

### 4.3 Explicit-ID operation path

Each SDK has an internal API that runs an existing operation under an ID
supplied by the caller. The operation keeps its native handler, retry behavior,
serdes, and errors. The call does not advance the context's counter. Replay
finds the operation by the supplied ID.

The covered operations and their explicit-ID behavior are:

| Operation                            | Explicit-ID behavior                                                                                                                                       |
| ------------------------------------ | ---------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Step, wait, invoke, waitForCondition | The whole operation runs under the supplied ID.                                                                                                            |
| Child context                        | The child context runs under the supplied ID.                                                                                                              |
| Map                                  | Only the map container takes the supplied ID. Items keep their native counter IDs inside that container.                                                   |
| Callback                             | The wait-for-callback context takes the supplied ID, as a child context does. The callback operation and the submitter step keep the shape in section 7.3. |

For map, the container supplies the task's stable identity in history. The
item IDs remain counter-based within the container, as they are for native
map. For callback, the wait-for-callback context supplies the task's stable
identity. The callback operation and the submitter step keep their native
counter IDs inside that context.

In Rust, `step`, `wait`, `invoke`, `run_in_child_context`,
`wait_for_condition`, `create_callback`, `wait_for_callback`, `map`, and
`parallel` claim their IDs when the builder is created. A combinator claims
its ID on first poll or spawn. `with_retry` claims its ID when its builder
becomes a future, through `into_future`, `.future()`, or `.spawn()`. So `start`
supplies the explicit ID when it creates the native builder. A task
claims no operation ID during registration.

## 5. Scheduling, trigger rules, and skips

### 5.1 Scheduler

The scheduler tracks all registered tasks. A task becomes ready when its last
data or ordering dependency reaches a terminal state. `SUCCEEDED`, `FAILED`,
and `SKIPPED` are the terminal states. A task with no dependencies becomes
ready when registration finishes.

Ready tasks run concurrently up to `maxConcurrency`. The default is 40 when the
DAG config omits it. This default applies to top-level and nested DAGs. An
explicit value wins. A native map task keeps its own concurrency default.

A running task holds one `maxConcurrency` slot until its operation finishes.
This includes a wait, callback, or invoke task that suspends the invocation.
So a DAG with `maxConcurrency` 1 and a long wait task starts no other task
until the wait finishes.

The order in which ready tasks start is not part of the contract. The
completion order of concurrent tasks is not part of the contract.

A failed task does not stop independent tasks. The scheduler drains all work
that can still run. So a DAG runs every task whose trigger rule allows it, even
after another task fails.

A skip writes no operation events. It still releases downstream scheduling, so
a skip can cascade through default `ALL_SUCCESS` tasks.

### 5.2 Trigger rules

The trigger rule uses the terminal states of all upstream data and ordering
dependencies.

An upstream task **counts as failed** in two cases:

- its status is `FAILED`; or
- its status is `SKIPPED` with skip reason `UPSTREAM_FAILED`.

A `SKIPPED` upstream with skip reason `RUN_IF_PREDICATE` or `TRIGGER_RULE` does
not count as failed. Section 5.3 defines the skip reasons.

The six rules are:

| Rule          | Runs when                                                              | Empty upstream set |
| ------------- | ---------------------------------------------------------------------- | ------------------ |
| `ALL_SUCCESS` | Every upstream task succeeded                                          | Runs               |
| `ALL_FAILED`  | Every upstream task counts as failed, and at least one upstream exists | Does not run       |
| `ALL_DONE`    | Every upstream task is terminal                                        | Runs               |
| `ANY_SUCCESS` | At least one upstream task succeeded                                   | Does not run       |
| `ANY_FAILED`  | At least one upstream task counts as failed                            | Does not run       |
| `NONE_FAILED` | No upstream task counts as failed                                      | Runs               |

All six rules require all upstream tasks to be terminal before evaluation.
`ANY_SUCCESS` and `ANY_FAILED` use the same scheduler barrier, then test
whether any upstream has the requested state. `ANY_FAILED` and `ALL_FAILED`
require at least one upstream.

A trigger-rule value outside these six is invalid. The SDK does not check for
it (decision 13.12).

`ALL_SUCCESS` is the default. `defaultTriggerRule` in DAG config changes the
default for tasks that do not call `.triggerRule(...)`.

### 5.3 `runIf` and skip reasons

A skipped task has one of three skip reasons:

| Skip reason        | Meaning                                                                 |
| ------------------ | ----------------------------------------------------------------------- |
| `UPSTREAM_FAILED`  | The trigger rule is not met, and at least one upstream counts as failed |
| `TRIGGER_RULE`     | The trigger rule is not met, and no upstream counts as failed           |
| `RUN_IF_PREDICATE` | The trigger rule is met, and `runIf` returned false                     |

The scheduler evaluates the trigger rule first. If the rule is not met, the task
is `SKIPPED`. Its skip reason is `UPSTREAM_FAILED` when at least one upstream
counts as failed. Otherwise its skip reason is `TRIGGER_RULE`.

If the trigger rule is met and `runIf` returns false, the task is `SKIPPED` with
skip reason `RUN_IF_PREDICATE`. Its operation does not start.

`UPSTREAM_FAILED` is a skip reason, not a task status. The task status is
`SKIPPED`. A failure therefore propagates through a chain of skips. For example:

1. `charge` fails.
1. `fulfill` uses `ALL_SUCCESS` on `charge`. Its rule is not met, and `charge`
    counts as failed. So `fulfill` is `SKIPPED` with skip reason
    `UPSTREAM_FAILED`.
1. `notify` uses `NONE_FAILED` on `fulfill`. `fulfill` counts as failed. So
    `notify` is `SKIPPED` with skip reason `UPSTREAM_FAILED`.
1. `refund` uses `ANY_FAILED` on `fulfill`. `fulfill` counts as failed. So
    `refund` runs.

```ts
const result = await context.dag("order", (d) => {
  const charge = d.step("charge", [], async (_deps, _ctx) => {
    throw new Error("card declined");
  });
  const fulfill = d.step("fulfill", [charge], async (_deps, _ctx) => "shipped");
  const notify = d
    .step("notify", [fulfill], async (_deps, _ctx) => "sent")
    .triggerRule("NONE_FAILED");
  const refund = d
    .step("refund", [fulfill], async (_deps, _ctx) => "refunded")
    .triggerRule("ANY_FAILED");
  return { charge, fulfill, notify, refund };
});
// charge: FAILED
// fulfill: SKIPPED, UPSTREAM_FAILED
// notify: SKIPPED, UPSTREAM_FAILED
// refund: SUCCEEDED
```

If `runIf` throws, the DAG fails at once with `DagPredicateError`. The task
whose predicate threw gets no terminal state. The scheduler starts no new task.
The DAG container fails without waiting for running tasks. The DAG adds no
stop logic of its own. Running tasks get what a failed native child context
already does to the operations under it:

- JavaScript aborts `StepContext.signal` for those operations and drops every
    checkpoint they send after the failure.
- Python rejects every checkpoint those operations send after the failure.
- Rust stops the work still running in the scope when the body ends.
- Java and Go apply their own native child-context rules.

Replay of the failed container returns the recorded error and
reads no task checkpoint (section 8.2). Compensation tasks must not run
because of this failure. Decision 13.25 gives the reasons.

A throwing predicate is a deterministic code error. It is not a failed task
outcome. So the DAG does not convert it to `COMPLETED_WITH_FAILURES`.

A skip writes no operation checkpoint. So until the DAG checkpoint exists, the
scheduler evaluates trigger rules and `runIf` again on each invocation. The
DAG documentation states the rule: `runIf` and every input that a trigger rule
or `runIf` reads must be deterministic. The predicate code must also stay the
same across the invocations of one execution.

### 5.4 Operation failures

A native operation failure makes the task `FAILED`. The task error is the native
operation error, such as `StepError`, `InvokeError`, or `ChildContextError`.
The scheduler still drains other runnable tasks.

The DAG operation itself succeeds and returns `DagResult` when task failures
were drained. The caller can inspect `failed()` or call `throwIfError()`.

## 6. `DagResult`

### 6.1 Task outcomes

A task outcome has these fields:

| Field        | Meaning                                                                     |
| ------------ | --------------------------------------------------------------------------- |
| `name`       | Task name                                                                   |
| `status`     | `SUCCEEDED`, `FAILED`, or `SKIPPED`                                         |
| `result`     | Result of a successful task                                                 |
| `error`      | Native error of a failed task                                               |
| `skipReason` | `UPSTREAM_FAILED`, `TRIGGER_RULE`, or `RUN_IF_PREDICATE` for a skipped task |

The scheduler drains every task, so every registered task has an outcome when
the DAG returns. A skipped task has an outcome even though it has no operation
checkpoint. `name` and `status` are always present. Only the status-dependent
field is present: `result` for `SUCCEEDED`, `error` for `FAILED`, and
`skipReason` for `SKIPPED`.

### 6.2 Common result members

Every SDK exposes these concepts:

- `successCount`, the number of `SUCCEEDED` tasks;
- `failureCount`, the number of `FAILED` tasks;
- `skippedCount`, the number of `SKIPPED` tasks;
- `totalCount`, the number of registered tasks;
- `completionReason`;
- `succeeded()`, `failed()`, and `skipped()` collections;
- `throwIfError()`.

Every registered task has an outcome. So `totalCount` equals the sum of
`successCount`, `failureCount`, and `skippedCount`.

`succeeded()`, `failed()`, and `skipped()` return task outcomes in registration
order. Each outcome includes the task name. The per-task result collection
holds every outcome. Read that collection with `result.tasks[name]` in
TypeScript, `result.results[name]` in Python, `result.getTask(name, type)` in
Java, `durable.TaskByName[T](result, name)` in Go, or `result.task(name)` in
Rust.

`throwIfError()` throws the first failed task's native error in registration
order. It returns normally when no task failed. Skips do not make it throw.

A DAG has no completion config. To finish when enough of several attempts
succeed, use a `map` task with `minSuccessful` or another map completion
config. The map task then succeeds or fails as one DAG task.

A `DagResult` is not a serializable value. So a step, a child context, or a
handler that runs a DAG returns the values it needs from the DAG. It does not
return the `DagResult` object itself.

### 6.3 Completion reasons

The completion reasons are:

| Reason                    | Meaning                                                 |
| ------------------------- | ------------------------------------------------------- |
| `ALL_COMPLETED`           | All registered tasks became terminal and no task failed |
| `COMPLETED_WITH_FAILURES` | All registered tasks became terminal and a task failed  |

`COMPLETED_WITH_FAILURES` does not throw by itself. An empty DAG returns
`ALL_COMPLETED`, with all counts equal to zero.

### 6.4 Per-language access

=== "TypeScript"

    `register` returns a record of handles. `DagResult` maps those handles to
    typed task outcomes:

    ```ts
    const result = await context.dag("diamond", (d) => {
      const fetch = d.step(
        "fetch",
        [],
        async (_deps, _ctx): Promise<number> => 10,
      );
      const doubled = d.step(
        "doubled",
        [fetch],
        async (deps, _ctx): Promise<number> => deps.fetch! * 2,
      );
      return { fetch, doubled };
    });

    result.tasks.doubled.result; // number | undefined
    result.tasks.doubled.status; // TaskStatus
    result.tasks["other"]?.result; // unknown
    ```

    Each task entry is a `TaskExecution<T>`:

    ```ts
    type TaskStatus = "SUCCEEDED" | "FAILED" | "SKIPPED";

    type SkipReason = "UPSTREAM_FAILED" | "TRIGGER_RULE" | "RUN_IF_PREDICATE";

    interface TaskExecution<T> {
      readonly name: string;
      readonly status: TaskStatus;
      readonly result: T | undefined;
      readonly error: DurableOperationError | undefined;
      readonly skipReason: SkipReason | undefined;
    }
    ```

    `error` holds the native operation error as a `DurableOperationError`, the
    base class of every operation error.

    The runtime object is `DagResult<THandles>`:

    ```ts
    type ResultOf<H> = H extends TaskHandle<string, infer R> ? R : never;

    type IsUnion<T, TAll = T> = T extends unknown
      ? [TAll] extends [T] ? false : true
      : never;

    // One fixed string. `string`, a pattern, or a union gives `never`.
    type FixedName<N extends string> =
      Record<never, never> extends Record<N, unknown> ? never
      : true extends IsUnion<N> ? never
      : N;

    interface DagResult<
      THandles extends Record<string, AnyTaskHandle> = Record<never, never>,
    > {
      readonly tasks: {
        readonly [K in keyof THandles as THandles[K] extends TaskHandle<
          infer TName,
          unknown
        >
          ? FixedName<TName>
          : never]: TaskExecution<ResultOf<THandles[K]>>;
      } & Readonly<Record<string, TaskExecution<unknown> | undefined>>;

      succeeded(): TaskExecution<unknown>[];
      failed(): TaskExecution<unknown>[];
      skipped(): TaskExecution<unknown>[];
      readonly successCount: number;
      readonly failureCount: number;
      readonly skippedCount: number;
      readonly totalCount: number;
      readonly completionReason: DagCompletionReason;
      throwIfError(): void;
    }
    ```

    The SDK builds `tasks` with `Object.create(null)`. So task names such as
    `__proto__` and `constructor` are ordinary keys. The SDK fills `tasks` by
    task name. So the type keys each returned handle by its task name, not by
    its key in the returned record, as `DepsMap` does. That entry is required,
    because every registered task has a key. The type adds it only when the
    name is one fixed string. A name built at run time, such as
    `` `charge_${id}` ``, or a name such as `flag ? "fast" : "slow"`, adds no
    typed entry, because the type cannot tell which name the task has. Every
    other name uses the open `Record` part, which can be `undefined`.
    `result`, `error`, and `skipReason` are `undefined` unless the status is
    `SUCCEEDED`, `FAILED`, or `SKIPPED`, respectively. The SDK exposes task
    outcomes only through `tasks`.

=== "Python"

    ```python
    value = result.results["merge"].result
    execution = result.results["merge"]
    ```

    `TaskExecution` is:

    ```python
    @dataclass(frozen=True)
    class TaskExecution(Generic[T]):
        name: str
        status: TaskStatus
        result: T | None
        error: DurableOperationError | None
        skip_reason: SkipReason | None
    ```

    `DurableOperationError` is the base class of `StepError`, `InvokeError`,
    `ChildContextError`, and the other operation errors. It derives from
    `DurableExecutionsError`, the base class of all SDK exceptions.

    `TaskStatus` and `SkipReason` are string enums with the values in section
    6.1. `DagResult.results` is a `dict[str, TaskExecution]` with one key per
    registered task. `result`, `error`, and `skip_reason` are `None` unless the
    status is `SUCCEEDED`, `FAILED`, or `SKIPPED`, respectively. The result
    also exposes `success_count`, `failure_count`, `skipped_count`,
    `total_count`, `completion_reason`, `succeeded()`, `failed()`,
    `skipped()`, and `throw_if_error()`.

=== "Java"

    ```java
    Optional<TaskExecution<Integer>> execution =
        result.getTask("merge", Integer.class);
    ```

    `TaskExecution` is:

    ```java
    public record TaskExecution<T>(
            String name,
            TaskStatus status,
            Optional<T> result,
            Optional<DurableOperationException> error,
            Optional<SkipReason> skipReason) {}
    ```

    `DurableOperationException` is in
    `software.amazon.lambda.durable.exception`. It is the base class of
    `StepException`, `InvokeException`, `ChildContextFailedException`, and the
    other operation exceptions.

    `getTask` returns an empty optional only when no task has that name:

    ```java
    <T> Optional<TaskExecution<T>> getTask(String name, Class<T> type);
    <T> Optional<TaskExecution<T>> getTask(String name, TypeToken<T> type);
    ```

    `TaskStatus` uses `SUCCEEDED`, `FAILED`, and `SKIPPED`. `SkipReason` uses
    `UPSTREAM_FAILED`, `TRIGGER_RULE`, and `RUN_IF_PREDICATE`. Java also
    exposes `succeeded()`, `failed()`, `skipped()`, `successCount()`,
    `failureCount()`, `skippedCount()`, `totalCount()`, `completionReason()`,
    and `throwIfError()`.

=== "Go"

    ```go
    execution, ok := durable.TaskByName[int](result, "merge")
    ```

    `TaskExecution` and `TaskByName` are:

    ```go
    type TaskExecution[T any] struct {
        Name       string
        Status     TaskStatus
        Result     T
        Err        error
        SkipReason SkipReason
    }

    func TaskByName[T any](res *DagResult, name string) (TaskExecution[T], bool)
    ```

    `TaskByName` returns `false` only when no task has that name. `Result` is
    the zero value unless the task succeeded. `Err` is nil unless the task
    failed. For a failed task, `Err` holds the native operation error, such as
    `*StepError`, `*InvokeError`, or `*ChildContextError`. `errors.As` also
    matches every operation error as `*durable.OperationError`. `SkipReason`
    is the zero value unless the task was skipped. `TaskStatus` and
    `SkipReason` use the values in section 6.1. `DagResult` also exposes
    `Succeeded()`, `Failed()`, `Skipped()`, `SuccessCount()`,
    `FailureCount()`, `SkippedCount()`, `TotalCount()`, `CompletionReason()`,
    and `ThrowIfError() error`.

=== "Rust"

    ```rust
    let execution: Option<TaskExecution<i32>> = result.task("merge");
    ```

    `TaskExecution` and the `DagResult::task` accessor are:

    ```rust
    pub struct TaskExecution<T> {
        pub name: String,
        pub status: TaskStatus,
        pub result: Option<T>,
        pub error: Option<OperationError>,
        pub skip_reason: Option<SkipReason>,
    }

    impl DagResult {
        pub fn task<T: DeserializeOwned>(&self, name: &str) -> Option<TaskExecution<T>>;
    }
    ```

    `task` returns `None` only when no task has that name. `result`, `error`,
    and `skip_reason` are `Some` only for `Succeeded`, `Failed`, and `Skipped`,
    respectively. `T` follows the SDK's serdes convention and implements
    `DeserializeOwned`. The task error uses `OperationError`, the error type
    that every Rust operation future returns. `TaskStatus` uses `Succeeded`,
    `Failed`, and `Skipped`. `SkipReason` uses `UpstreamFailed`,
    `TriggerRule`, and `RunIfPredicate`. `DagResult` also exposes
    `succeeded()`, `failed()`, `skipped()`, `success_count()`,
    `failure_count()`, `skipped_count()`, `total_count()`,
    `completion_reason()`, and `throw_if_error()`.

Typed access uses the task name. It does not take a task handle.

## 7. Execution history

### 7.1 DAG container

The DAG container emits `ContextStarted`, then `ContextSucceeded` or
`ContextFailed`. Its SubType is `Dag`. Its `Name` is the DAG name. Its `Id` is
the DAG container ID.

Task operations use the DAG container as `ParentId`. A task name is the native
operation name. There is no per-task wrapper.

### 7.2 Native operations

| Task kind          | Native history under the DAG container                                                                             |
| ------------------ | ------------------------------------------------------------------------------------------------------------------ |
| Step               | `StepStarted` and a terminal step event, SubType `Step`, name = task name                                          |
| Wait               | `WaitStarted` and `WaitSucceeded`, SubType `Wait`, name = task name                                                |
| Invoke             | `ChainedInvokeStarted` and a terminal invoke event, name = task name                                               |
| Wait for condition | Step events, SubType `WaitForCondition`, name = task name                                                          |
| Child context      | Context events, SubType `RunInChildContext`, name = task name                                                      |
| Map                | Context events, SubType `Map`, name = task name                                                                    |
| Callback           | A `WaitForCallback` context, name = task name, with the native callback operation and submitter step (section 7.3) |

Map iterations follow the native map history rules. `nesting` controls whether
those child contexts are checkpointed or virtual. The DAG scheduler does not
add another wrapper around them.

A child context failure is recorded as `ChildContextError`, as it is for a
standalone child context.

### 7.3 Callback task

The wait-for-callback context takes the task ID directly. The callback
operation and the submitter step keep their native shape inside it:

```text
ContextStarted   SubType=WaitForCallback  Name=<task>  Id=<task id>  ParentId=<dag>
  CallbackStarted SubType=Callback                                   ParentId=<waitForCallback>
  StepStarted     SubType=Step                                       ParentId=<waitForCallback>
```

The inner step runs the submitter. The callback operation has no name of its
own. The task name belongs to the wait-for-callback context.

### 7.4 Nested DAG or parallel inside a task

A nested DAG or a parallel runs inside a `runInChildContext` task (section 3.1).
The task is a `RunInChildContext` context under the DAG container. Its name is
the task name. The nested `dag` or `parallel` call adds its native container
under that child context, with the native counter ID of the child context. The
task result is the child callback's return value. If the task runs its
callback again during replay, the nested DAG replays by section 8.2.

## 8. Checkpoint format and replay

### 8.1 Checkpoint format

The DAG container has one checkpoint format. The checkpoint stores task
statuses only. It stores no task result and no task error. The payload has this
JSON schema:

```json
{
  "tasks": [
    { "name": "fetch", "status": "SUCCEEDED" },
    { "name": "charge", "status": "FAILED" },
    {
      "name": "fulfill",
      "status": "SKIPPED",
      "skipReason": "UPSTREAM_FAILED"
    }
  ],
  "successCount": 1,
  "failureCount": 1,
  "skippedCount": 1,
  "totalCount": 3,
  "completionReason": "COMPLETED_WITH_FAILURES"
}
```

The `tasks` array is in registration order. It has one entry per registered
task.

The entry fields are:

- `name`, a string;
- `status`, one of `SUCCEEDED`, `FAILED`, or `SKIPPED`;
- `skipReason`, required for `SKIPPED` and absent otherwise, one of
    `UPSTREAM_FAILED`, `TRIGGER_RULE`, or `RUN_IF_PREDICATE`.

The top-level fields are `successCount`, `failureCount`, `skippedCount`, and
`totalCount`, all non-negative integers, and `completionReason`, one of the
strings in section 6.3.

A task's native operation keeps its result or error, as it does outside a
DAG. So the DAG checkpoint size grows with the number of tasks, not with
result sizes. The DAG checkpoint always requests child replay, using the SDK's
existing `ReplayChildren` mechanism or its equivalent. The SDK writes the DAG
checkpoint when the DAG returns a `DagResult`. Section 8.2 says how replay
rebuilds each task outcome.

### 8.2 Replay

A completed DAG has a DAG checkpoint. Every SDK replays a completed DAG with
the same steps:

1. The SDK runs `register`. Registration supplies each task's kind, result
    type, and dependencies.
1. The SDK compares the list of task names that `register` added with the
    list in the DAG checkpoint. The comparison is in registration order. If the
    names or their order differ, replay fails with the SDK's existing
    non-deterministic execution error.
1. The SDK replays each `SUCCEEDED` and `FAILED` task through its native
    operation's replay. It replays tasks in dependency order, so an upstream
    task replays before its dependents. Each task receives resolved deps built
    from its upstream outcomes.
1. The `SKIPPED` outcomes, the counts, and `completionReason` come from the DAG
    checkpoint. A skipped task has no operation checkpoint.

Replay never starts a `SKIPPED` task. It evaluates no trigger rule and no
`runIf`.

Native replay covers every kind of task:

- An operation with a checkpoint returns its checkpointed result or error.
- A child context or a map whose checkpoint requests `ReplayChildren` runs its
    callback again in replay mode. A virtual child context also runs its
    callback again. The operations inside the callback replay from their own
    checkpoints.
- A task can fail before its operation starts. For example, an invoke payload
    function or a map items function throws. Replay runs that code again, and
    the task fails the same way.

Code outside an operation must be deterministic, as everywhere in a durable
function. So code that replay runs again produces the same outcome. If native
replay of a task gives a different status than the DAG checkpoint, replay fails
with the SDK's existing non-deterministic execution error. For example, the
checkpoint says `SUCCEEDED`, but a payload function that replay runs again now
throws.

When a child-context task runs its callback again, a nested `ctx.dag` inside it
replays by these same steps.

A failed DAG container replays like a failed native child context. It returns
its recorded error. It does not run `register`.

A DAG container that has neither a DAG checkpoint nor a recorded failure has
not completed. On the next invocation the SDK runs `register` and the
scheduler again. Each task operation that already has a checkpoint replays
from it, as the native operation does. The scheduler evaluates trigger rules
and `runIf` again, so section 5.3 requires them to be deterministic.

## 9. Configuration

### 9.1 DAG config

`DagConfig` has these fields:

| Field                | Meaning                                                                    |
| -------------------- | -------------------------------------------------------------------------- |
| `maxConcurrency`     | Maximum number of task operations running at once. Default 40 when omitted |
| `defaultTriggerRule` | Default trigger rule for tasks without an explicit rule                    |
| `nesting`            | Default nesting for map tasks                                              |

`nesting` uses the existing `NESTED` and `FLAT` values. A map operation config
can override it.

`maxConcurrency` defaults to 40 when the config omits it, for top-level and
nested DAGs. An explicit value wins. Map tasks keep their own native defaults.

`maxConcurrency` must be a whole number of at least 1. Any other value is
invalid. Java rejects a value below 1 at build time, because its repository
rule requires build-time validation of invalid values. The other SDKs document
the rule and add no check.

Go exposes these as `DagOption` values. Rust exposes them as builder methods.
Java uses its builder pattern. Python uses a `DagConfig` dataclass. The
per-language `maxConcurrency` shapes are:

| SDK    | Config shape                            |
| ------ | --------------------------------------- |
| JS     | `maxConcurrency?: number`               |
| Python | `max_concurrency: Optional[int] = None` |
| Java   | `DagConfig.builder().maxConcurrency(n)` |
| Go     | A `DagOption` that sets the limit       |
| Rust   | `.max_concurrency(n)`                   |

`DagConfig` has no completion config. A DAG always runs every task that its
trigger rules allow. To finish when enough of several attempts succeed, use
`minSuccessful` or another completion config on a `map` task (section 6.2).

## 10. Error behavior

Registration and predicate errors fail the DAG operation. They do not produce a
successful `DagResult` for that DAG.

This holds when the registration error leaves `register`. Catching an error
from a DAG task method inside `register` is developer misuse that section 3.4
forbids. After a caught registration error, the SDK keeps the partial graph.
It still checks that graph for cycles when registration closes (decision
13.17). Rust task methods return no error, so Rust always reports the
first registration failure from the DAG.

An error that the `register` callback itself throws reaches the caller as the
native child-context error, as it does for a `runInChildContext` callback. The
DAG registration errors in section 3.4 keep their own types.

A nested DAG runs inside a `runInChildContext` task (section 3.1). A nested
registration or predicate error fails the nested `dag` call. If the child
callback does not catch that error, the task fails with the native child-context
error, as section 7.2 states.

Task operation errors are task outcomes. They do not fail the DAG operation
when the scheduler can return a `DagResult`. The caller chooses whether to call
`throwIfError()`.

A failed DAG container records its error. Replay returns that error and does
not run `register` (section 8.2). Error reconstruction must preserve each DAG
error type and each task's native operation error type.

## 11. Experimental marking

Every public DAG symbol must carry the language's experimental marking from the
change that adds the symbol:

| SDK    | Required marking                                                                                 |
| ------ | ------------------------------------------------------------------------------------------------ |
| JS     | `@experimental` TSDoc tag                                                                        |
| Python | `Experimental; may change or be removed in a future release.` in the docstring                   |
| Java   | `@Experimental` from `software.amazon.lambda.durable.annotations.Experimental`                   |
| Go     | `// EXPERIMENTAL: this ... is experimental and may be changed or removed ...` in the doc comment |
| Rust   | `/// Experimental: this ... may change or be removed in a future release.` in the doc comment    |

The marking applies to entry points, builders, handles, result types, config
types, errors, enums, and helper functions. It also applies while `dag` is
unexported.

## 12. Implementation map

Every implementation task uses the following sections:

| Task | Required sections                                                             |
| ---- | ----------------------------------------------------------------------------- |
| T1   | Sections 4.2 and 4.3 for explicit IDs; section 7 for native operation history |
| T2   | Sections 2, 3.1, 3.2, 3.3, 3.4, 3.5, 4, 10, and 13.9                          |
| T3   | Sections 5.1, 5.4, 6, 7.1, 7.2, 8, and 9.1                                    |
| T4   | Sections 3.3, 5.1, and 6.3                                                    |
| T5   | Sections 5.2, 5.3, 6.1, and 6.2                                               |
| T6   | Sections 3.1, 3.2, 7.2, and 8                                                 |
| T7   | Sections 3.1, 3.2, 7.2, 7.4, and 9.1                                          |
| T8   | Sections 3.1, 3.2, and 7.3                                                    |
| T9   | Sections 3.1, 7.4, and 10 for a nested DAG inside a child-context task        |
| T10  | None. Section 9 has no completion config, and section 8 has one format        |
| T11  | Section 6.4 and each operation callback shape in section 3.2                  |
| T12  | Sections 1, 2, 11, and the examples in section 2.2                            |

The SDKs add the DAG in stages. Each stage uses the final definitions in this
specification.

- The registration change adds task registration and `.after`. It adds no
    trigger-rule API, no trigger-rule validation, and no trigger-rule error.
- The trigger-rule change adds `triggerRule`, the `TriggerRule` type, and
    `defaultTriggerRule`. In Rust, it adds `.trigger_rule` and
    `.default_trigger_rule(...)`.
- The scheduler change makes the Java entry point public, and `dag` returns
    `DagResult`. Until then, the Java entry point is package-private and
    returns `void`.
- The public export change exports Go `durable.Dag`. Until then, the Go entry
    point is reachable only through the `internal/dag` package.

## 13. Decisions

This section records the decisions that the earlier open questions held. Each
decision is part of this specification. No open items remain.

### 13.1 Replay of a completed DAG

Every SDK, including JavaScript, replays a completed DAG the same way. The SDK
runs `register`. It replays each `SUCCEEDED` or `FAILED` task through its
native operation's replay, upstream tasks first. It reads each skip from the
DAG checkpoint. It never starts a `SKIPPED` task and evaluates no trigger rule
or `runIf`. A failed DAG container returns its recorded error (section 8.2).
Decision 13.20 gives the reason. Each SDK exposes one per-task outcome
lookup.

### 13.2 Trigger rule names and empty upstreams

The six trigger rules are `ALL_SUCCESS`, `ALL_DONE`, `ALL_FAILED`,
`ANY_FAILED`, `ANY_SUCCESS`, and `NONE_FAILED`. The empty-upstream table in
section 5.2 stands. `ALL_FAILED`, `ANY_FAILED`, and `NONE_FAILED` test whether
an upstream counts as failed. `ALL_SUCCESS`, `ANY_SUCCESS`, and `ALL_DONE` do
not use that test. Decision 13.18 gives the reason.

### 13.3 Default concurrency

`maxConcurrency` defaults to 40 when it is omitted, for top-level and nested
DAGs. An explicit value wins. Map tasks keep their native defaults.

### 13.4 Java dependency convenience

Java task methods have no `deps` argument. Java declares data dependencies with
`TaskHandle.reads(handle...)`. The dependency is read through
`Deps.get(handle)` and counts for trigger rules exactly like a `deps` argument
in another SDK.

### 13.5 Cross-run task-ID conformance

The conformance runner gets a generic cross-run check, and the ID-stability
pair (scenarios 13-3 and 13-4) uses it. The conformance runner defines the
check's input format.

### 13.6 Event-count assertions

The conformance suite asserts no event counts. It does not use
`ExpectedEventCount`.

### 13.7 Callback shape with no deps

The deps-first rule applies to each task's own callback: the step function,
the child function, the check function, the submitter, the invoke payload
function, and the map items function. Each of these callbacks takes `deps`
first in every SDK, including JavaScript and tasks with no deps. A no-deps task
receives an empty deps object, and JavaScript has no native-shape overload.

The map function is not a task callback. It is an item callback of the native
map operation, so it keeps its native shape. A map task with static items has
no task callback. The DAG context has no `parallel` task method, so no parallel
branch function is a task callback.

### 13.8 One public method per operation

The public task API has one method per operation on the DAG context. Each
method calls the internal `task(name, deps, config, start)` path. That path
stays internal in every SDK. Go uses package functions in the `dag` package
because Go methods cannot declare type parameters.

The reasons are:

1. A method per operation reads like the native operation. It needs no import.
    It appears in autocomplete on the DAG context.
1. A public `task` method needs a second call to choose the operation. That is
    two calls for one task.
1. Decision 13.7 removed the no-deps callback overloads. Those overloads were
    the main cost of per-operation methods.
1. A public `task` next to the methods gives two public ways to add one task.
    So `task` stays internal. It can become public later without breaking
    callers.

The internal path adds no operation check. A public method supplies exactly
one operation by construction. Decision 13.9 records the reason.

### 13.9 Internal task path without an operation builder

Each public method calls `task(name, deps, config, start)`. `start` runs the
method's native operation under the task ID through section 4.3. `task` stays
internal in every SDK. It is not exported and not documented.

A public method adds exactly one operation. So the builder checks cannot fail.
The internal path has no operation builder. The task name is the operation
name, and the public method passes it.

### 13.10 Callback task without an outer container

The native wait-for-callback operation is already a named child context. It
takes the task ID directly, as map does. The extra container changed
serialization, error types, and replay events. So the callback task has one
`WaitForCallback` context. The callback operation and the submitter step keep
their native shape and counter IDs inside it.

### 13.11 No new context-usage check for DAG

An outer-context operation inside a DAG is the same developer error as a
parent-context operation inside a native child context. Python and Java have no
check for that error in native child contexts. JS, Go, and Rust have one, and it
also covers the DAG context. So the DAG adds no check. Each SDK keeps its native
behavior, and the DAG documentation states the rule.

### 13.12 Trigger-rule API staging

`triggerRule`, the `TriggerRule` type, and `defaultTriggerRule` are added in
a later stage than task registration (section 12). Sections 3.3, 5.2, and 9.1
keep their final definitions. The stage that adds task registration adds no
trigger-rule validation and no trigger-rule error.

### 13.13 Late registration after `register` returns

A task method called after registration closes throws
`DagRegistrationClosedError` at the call. Section 3.5 lists the chainable
handle methods that throw the same error. Java uses
`DagRegistrationClosedException`. In Rust, a late `.name(...)` call or a late
call that changes a task fails the execution instead (section 3.5). The DAG
context and task handles must not be used for registration after `register`
returns. The SDK adds no replay handling.

### 13.14 Java entry point staging and concrete types

The Java entry point stays package-private and returns `void` until a later
stage (section 12). The final signature returns `DagResult`. `DagContext`
and `TaskHandle` are concrete classes, because the Java repository avoids an
interface with one implementation.

### 13.15 Go entry point visibility

`durable.Dag` stays internal until a later stage (section 12). Until then,
the entry point is reachable only through the `internal/dag` package. Task
handles and the builder belong to the `durable` package.

### 13.16 Java `maxConcurrency` validation

`maxConcurrency` must be a whole number of at least 1. A value below 1 is
invalid. Java rejects it at build time, because its repository rule requires
build-time validation of invalid values. The other SDKs document the rule and
add no check.

### 13.17 Developer misuse inside `register` is documented, not guarded

A caught registration error leaves a partial graph. The SDK keeps it and
adds no first-error record. When registration closes, the SDK still runs the
cycle check on that graph, as it does for every DAG. So a caught duplicate
followed by a cycle fails with `DagCycleError`. The documentation
states the rule: do not catch errors from DAG task methods inside `register`.
This keeps fewer states and matches 13.11.

Rust task methods return no error. So Rust records the first registration
failure and reports it from the DAG (section 3.4). The first paragraph applies
to JavaScript, Python, Java, and Go.

### 13.18 `UPSTREAM_FAILED` skip reason

A task skipped by its trigger rule after an upstream failure had the same skip
reason as a task skipped for any other trigger-rule reason. So `ANY_FAILED`
did not run after such a skip, and a failure did not reach a compensation task
two levels down. The DAG adds the skip reason `UPSTREAM_FAILED` and the term
"counts as failed" (section 5.2). It adds no task status. All six trigger rules
stay. So the DAG keeps three task states and gains one skip reason.

### 13.19 One checkpoint format

The DAG checkpoint stores only per-task `name`, `status`, and `skipReason`,
plus counts and `completionReason`. Each task's native operation already
keeps its result or error. So the DAG checkpoint does not need a copy, and it
needs no size threshold. One format means one replay path. The DAG checkpoint
always requests `ReplayChildren`.

### 13.20 Replay without a scheduler

A completed DAG replays by running `register` and then replaying each
`SUCCEEDED` and `FAILED` task through its native operation (section 8.2).
Replay never starts a `SKIPPED` task and evaluates no trigger rule or `runIf`.

The reasons are:

1. The DAG checkpoint already records which tasks ran. So the scheduler has
    nothing to decide during replay.
1. Native replay already handles every case. An operation with a checkpoint
    returns it. A `ReplayChildren` or virtual child context runs its callback
    again in replay mode. A task that failed before its operation started runs
    that code again and fails the same way.
1. So the DAG adds no replay path of its own. It adds two determinism checks
    against the DAG checkpoint: the task-name list and each task's status.
    Both use the SDK's existing non-deterministic execution error. The
    earlier rule made a `SUCCEEDED` or `FAILED` task with no operation
    checkpoint a replay error. That rule was wrong for a child context that
    requests `ReplayChildren` and for a task that failed before its operation
    started. So it is removed.

The earlier rerun rules let a started task finish during replay and kept its
downstream tasks from starting. Those rules existed only for early completion
and the large-result format. Both are removed. So replay has one path in every
SDK.

### 13.21 No `dag` or `parallel` task methods

The DAG context has no `dag` or `parallel` task method. A `runInChildContext`
task can call `ctx.dag` or `ctx.parallel` on its child context. That gives the
same behavior with an operation that already exists. The removal also removes
the Java `ParallelTaskHandle`, `ParallelBranchHandle`, `branch(...)`, and
`Deps.get(ParallelBranchHandle)`. So no parallel branch function is a task
callback, and every task callback takes deps first (decision 13.7). Java
`.reads(...)` stays, because it is the general Java data-dependency API for
every task method (decision 13.4). `map` stays a task method.

### 13.22 No DAG completion config

A DAG always runs every task that its trigger rules allow. The DAG has no
`completionConfig`, `minSuccessful`, tolerated failures, `shouldComplete`,
`DagCompletionSnapshot`, `DagCompletionError`, or `STARTED` task status. The
completion reasons are `ALL_COMPLETED` and `COMPLETED_WITH_FAILURES`.
`throwIfError()` throws the first failed task's native error. To finish when
enough of several attempts succeed, use completion config on a `map` task. So
every registered task has an outcome, and the DAG has fewer states and one
replay path.

### 13.23 Start order is not part of the contract

Ready tasks run concurrently up to `maxConcurrency`. The order in which ready
tasks start is not part of the contract. A start-order rule constrained every
SDK's scheduler and needed its own conformance tests. The completion order of
concurrent tasks was already outside the contract. So start order is also
outside the contract.

### 13.24 Documented rules

These rules are stated in the documentation. The SDK adds no check for them:

- `runIf` and every trigger-rule input must be deterministic. The scheduler
    evaluates skips again on each invocation until the DAG checkpoint exists.
- The `runIf` code must stay the same across the invocations of one
    execution.
- A task name allows only `A-Z`, `a-z`, `0-9`, and `_`. A caller that builds
    names from IDs such as UUIDs or ARNs maps them to those characters. The
    mapping must not create duplicate names. The spec prescribes no encoding.
- A wait, callback, or invoke task holds a `maxConcurrency` slot until it
    finishes.
- `maxConcurrency` must be a whole number of at least 1. Java still rejects a
    value below 1 at build time (decision 13.16).
- A trigger-rule value outside `TriggerRule` is invalid. The SDK does not check
    for it, and there is no trigger-rule error (decision 13.12).
- An error that `register` throws reaches the caller as the native
    child-context error. DAG registration errors keep their own types.
- A `DagResult` is not a serializable value. Return the values you need from a
    DAG, not the `DagResult` object itself.
- A DAG inside a `context.promise.*` combinator is not supported. Use a `map`
    task or a child-context task instead.

One request is declined. Deps values keep the `undefined` type under every
trigger rule. The type cannot depend on the trigger rule, because the rule is
chosen at runtime. So a callback checks the value or uses a non-null
assertion.

### 13.25 A throwing `runIf` predicate

When `runIf` throws, the DAG fails at once with `DagPredicateError`. The DAG
container fails without waiting for running tasks. The DAG adds no stop logic.
Running tasks get what a failed native child context does in each SDK
(section 5.3).

The reasons are:

1. The native child-context failure already handles operations that still run
    under it. So the DAG needs no new signal or API on task callbacks.
1. Replay of a failed DAG container returns its recorded error. It does not
    run `register` and reads no task checkpoint (section 8.2). So a task that
    finishes after the failure changes no DAG outcome.
1. A throwing predicate is a code error. It fails the DAG whether the running
    tasks finish or not. So waiting for them adds a state and changes no DAG
    outcome.
