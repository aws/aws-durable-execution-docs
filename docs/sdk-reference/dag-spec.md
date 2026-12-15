# DAG specification

!!! warning "Experimental"

    The DAG API is experimental in every SDK. It may change or be removed in a
    future release. The SDK entry points remain unexported until task T12 of the
    implementation plan.

## 1. Status and scope

This specification defines a directed acyclic graph, called a DAG, for the five
Durable Execution SDKs that implement it. The SDKs are JavaScript, Python,
Java, Go, and Rust. C# has no DAG API in this plan.

A DAG contains named tasks. Each task has one operation. A task can depend on
other tasks. The scheduler starts a task after all its dependencies reach a
terminal state. Independent ready tasks can run concurrently.

The design has four fixed decisions.

- One public method per operation registers a task. Each method calls the
    internal `task` path, which uses an operation builder. The internal path is
    Option C in the task API decision.
- `dag` returns every task outcome in a `DagResult`. This is Option X with typed
    access in the result API decision. Option Z is not included.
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

An **ordering dependency** is a task handle added with `.after(...)`. It supplies
an ordering edge only. It does not add a value to the resolved deps.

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
      THandles extends Record<string, AnyTaskHandle> = Record<string, never>,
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

=== "Go"

    ```go
    func Dag(
        ctx Context,
        name string,
        register func(*DagBuilder) error,
        opts ...DagOption,
    ) (*DagResult, error)
    ```

=== "Rust"

    ```rust
    pub fn dag<F>(&self, register: F) -> DagBuilder
    where
        F: FnOnce(&mut DagContext);
    ```

    The Rust builder requires `.name(...)`. It supports `.max_concurrency(...)`,
    `.completion(...)`, `.default_trigger_rule(...)`, and `.nesting(...)`.
    `max_concurrency` defaults to 40 when it is omitted.

The JavaScript `register` callback returns a record of handles. The record
provides result types only. The SDK does not use it to order or identify tasks.
A JavaScript registration callback may be async. Each task method still runs
synchronously when it is called. Registration closes when the callback's
returned promise resolves.

Python, Java, Go, and Rust use their native optional-configuration style. Go
uses package functions because Go methods cannot declare type parameters.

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

    const value = result.tasks.fetch?.result;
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
creates one operation descriptor. So a DAG with `N` single-operation tasks has
`N + 1` operations, including the DAG container.

Code that needs several operations in one task uses `runInChildContext`. The
task has one child-context operation. Its callback receives the child durable
context. The callback calls its operations on that child context.

The per-language signatures are below. The `deps` argument declares data
dependencies. Java declares them with `.reads(...)` instead. The callback
types take `deps` first, also when the task has no data dependencies. Section
3.2 defines the callback argument order and resolved deps access.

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

  parallel<
    TName extends string,
    TDeps extends readonly AnyTaskHandle[],
    TOut,
  >(
    name: TName,
    deps: TDeps,
    branches: (
      | ParallelFunc<TOut, TLogger>
      | NamedParallelBranch<TOut, TLogger>
    )[],
    config?: ParallelConfig<TOut> & TaskConfig<TDeps>,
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

  dag<
    TName extends string,
    TDeps extends readonly AnyTaskHandle[],
    THandles extends Record<string, AnyTaskHandle> = Record<string, never>,
  >(
    name: TName,
    deps: TDeps,
    register: (
      subDagCtx: DagContext<TLogger>,
    ) => THandles | void | Promise<THandles | void>,
    config?: DagConfig & TaskConfig<TDeps>,
  ): TaskHandle<TName, DagResult<THandles>>;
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

    def parallel(
        self,
        functions: Sequence[
            Callable[[DurableContext], T] | ParallelBranch[T]
        ],
        *,
        name: str,
        deps: Sequence[TaskHandle] = (),
        config: ParallelConfig | None = None,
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

    def dag(
        self,
        register: Callable[[DagContext], object | None],
        *,
        name: str,
        deps: Sequence[TaskHandle] = (),
        config: DagConfig | None = None,
        run_if: Callable[[Deps], bool] | None = None,
    ) -> TaskHandle[DagResult]: ...
```

#### Java

Java methods have no `deps` argument. They declare data dependencies with
`.reads(...)` from section 3.3. Each method also has a `TypeToken<T>` overload
where it takes `Class<T>`. Each method has an overload with the operation
config.

```java
public interface DagContext {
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

    ParallelTaskHandle parallel(String name);
    ParallelTaskHandle parallel(String name, ParallelConfig config);

    <T> TaskHandle<T> waitForCallback(
            String name,
            Class<T> resultType,
            CallbackTaskFunction submitter);
    <T> TaskHandle<T> waitForCallback(
            String name,
            Class<T> resultType,
            CallbackTaskFunction submitter,
            WaitForCallbackConfig config);

    TaskHandle<DagResult> dag(
            String name, Consumer<DagContext> register);
    TaskHandle<DagResult> dag(
            String name, Consumer<DagContext> register, DagConfig config);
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

`ParallelTaskHandle` extends `TaskHandle<ParallelResult>`. It mirrors the
native `ParallelDurableFuture`. `parallel(name)` registers the task. The caller
then adds branches with `branch(...)`. Data dependencies use `.reads(...)` on
the returned handle, like the other Java task methods. `ParallelTaskHandle`
overrides the inherited chainable methods so they return `ParallelTaskHandle`:

```java
public interface ParallelTaskHandle extends TaskHandle<ParallelResult> {
    @Override
    ParallelTaskHandle after(TaskHandle<?>... deps);
    @Override
    ParallelTaskHandle triggerRule(TriggerRule rule);
    @Override
    ParallelTaskHandle reads(TaskHandle<?>... deps);
    @Override
    ParallelTaskHandle runIf(Predicate<Deps> predicate);

    <T> ParallelBranchHandle<T> branch(
            String name, Class<T> resultType, Function<DurableContext, T> fn);
    <T> ParallelBranchHandle<T> branch(
            String name, TypeToken<T> resultType, Function<DurableContext, T> fn);
    <T> ParallelBranchHandle<T> branch(
            String name,
            Class<T> resultType,
            Function<DurableContext, T> fn,
            ParallelBranchConfig config);
    <T> ParallelBranchHandle<T> branch(
            String name,
            TypeToken<T> resultType,
            Function<DurableContext, T> fn,
            ParallelBranchConfig config);
}
```

A branch is part of the parallel task. It has no task handle. `branch(...)`
returns a `ParallelBranchHandle<T>` instead:

```java
public interface ParallelBranchHandle<T> {}
```

`ParallelBranchHandle<T>` carries the branch result type. It is not a
dependency. `ParallelResult` remains the parallel task result, with aggregate
counts and statuses. A parallel task can have branches with different result
types. So `ParallelResult` cannot carry each branch value. The branch handle
supplies the result type for the `Deps.get` read path below.

`Deps` reads a branch value from a dependent task. The dependent task must
include the parallel task in `reads(...)`:

```java
var p = d.parallel("p");
var count = p.branch("count", Integer.class, ctx -> 10);
var label = p.branch("label", String.class, ctx -> "items");
var summary = d.step(
        "summary", String.class,
        (deps, ctx) -> deps.get(label).orElseThrow() + ": "
                + deps.get(count).orElseThrow())
    .reads(p);
```

`deps.get(count)` returns the branch value. Section 3.2 defines the
`Deps.get(ParallelBranchHandle<T>)` overload and its empty-result cases.

`DagResult` has no branch accessor. Section 6.4 gives the Java result API.

The covariant overrides keep the parallel type through the chain:

```java
var fetch = d.step("fetch", Integer.class, (deps, ctx) -> 10);
ParallelBranchHandle<String> a = d.parallel("p")
        .after(fetch)
        .triggerRule(TriggerRule.ALL_SUCCESS)
        .reads(fetch)
        .runIf(deps -> deps.get(fetch).isPresent())
        .branch("a", String.class, ctx -> "x");
```

`MapFunction` and the parallel branch functions keep their native callback
shapes. They do not receive the task's resolved deps.

#### Go

Go uses package functions in the `dag` package, because Go methods cannot
declare type parameters. The entry point remains `durable.Dag`. Task handles
and the builder belong to the `durable` package. Each function takes the DAG
builder as its first argument.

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

func Parallel[O any](
    d *durable.DagBuilder,
    name string,
    deps []AnyHandle,
    branches []Branch[O],
    opts ...Option,
) TaskHandle[BatchResult[O]]

func WaitForCallback[O any](
    d *durable.DagBuilder,
    name string,
    deps []AnyHandle,
    submitter func(Deps, durable.StepContext, string) error,
    opts ...Option,
) TaskHandle[O]

func SubDag(
    d *durable.DagBuilder,
    name string,
    deps []AnyHandle,
    register func(sub *durable.DagBuilder) error,
    opts ...Option,
) TaskHandle[*DagResult]
```

`RunInChildContext` is the `runInChildContext` operation. `SubDag` is the
nested `dag` operation. `SubDag` is the one naming exception. The name
`dag.Dag` would repeat the package name. `Map` takes an items function. The
items function receives resolved deps. It returns the items to map over. This
keeps the Go type checks at compile time. `Option` is the common task option
type. It includes `WithRunIf`, the native operation options, and the nested DAG
options.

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

    pub fn parallel<Branches, O>(
        &self,
        branches: Branches,
    ) -> ParallelTaskBuilder<O>
    where
        Branches: IntoIterator<Item = Branch<O>>;

    pub fn wait_for_callback<O, F, Fut>(
        &self,
        submitter: F,
    ) -> WaitForCallbackTaskBuilder<O, F, Fut>
    where
        F: FnOnce(Deps, StepContext, String) -> Fut + Clone + Send + 'static,
        Fut: Future<Output = Result<(), BoxError>> + Send + 'static;

    pub fn dag<F>(&self, register: F) -> DagTaskBuilder
    where
        F: FnOnce(&mut DagContext) + Send + 'static;
}
```

The map and parallel builders produce `BatchResult<O>` as the task result. The
map items function receives resolved deps. It returns the items to map over.
The map and parallel item functions keep their native shapes. The nested DAG
builder exposes the DAG configuration methods.

### 3.2 Internal task path and operation builder

Every public task method calls one internal registration path:

```text
task(name, deps, build, config?) -> TaskHandle
```

`name` identifies the task. `deps` contains data dependencies. `build` receives
the internal operation builder and returns one operation descriptor. `config`
contains `runIf`.

The public method supplies the descriptor for its operation. For example, the
public `step` method calls `task(name, deps, (op) => op.step(fn, config))`. The
other public methods map to their matching builder operation.

The `task` path, the operation builder, and the operation descriptor type are
internal in every SDK. They are not exported. They are not part of the public
SDK documentation. Only SDK code can call the `task` path.

The one-operation errors are internal for the same reason. A public method
supplies exactly one operation by construction. So `NONE`, `MULTIPLE`, and
`FOREIGN` can only come from SDK code. They cannot come from developer code.

The builder runs once for each `task` call. It runs synchronously during that
call. It receives only the operation builder. It does not receive resolved deps.
The SDK checks its result before `task` returns.

`build` must return the descriptor created by this invocation's operation
builder. The descriptor must come from a method call on that same builder. A
second operation method call on one builder fails immediately.

The operation builder creates a descriptor. It does not start the operation.
The scheduler starts the selected native operation later, under the task ID.

The common operations are:

| Method              | Operation          | Arguments after any deps-aware callback                    |
| ------------------- | ------------------ | ---------------------------------------------------------- |
| `step`              | Step               | Function, optional step config                             |
| `wait`              | Wait               | Duration                                                   |
| `invoke`            | Chained invoke     | Function ID, payload function, optional invoke config      |
| `waitForCondition`  | Wait for condition | Check function, wait-for-condition config                  |
| `runInChildContext` | Child context      | Child function, optional child config                      |
| `map`               | Map                | Items or items function, map function, optional map config |
| `parallel`          | Parallel           | Branches, optional parallel config                         |
| `callback`          | Wait for callback  | Submitter, optional wait-for-callback config               |
| `dag`               | Nested DAG         | Registration callback, optional DAG config                 |

Python and Rust use snake_case for multiword method names.

The operation config is the existing native operation config. DAG does not
define a second retry or serialization model. The task name supplies the
operation name. The descriptor must not expose a way to set another name.

#### Callback argument order

Every operation callback in every SDK receives resolved deps first. This also
holds when the task has no data dependencies. A no-deps task receives an empty
deps object. So every operation callback has one shape in every language.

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
<T> Optional<T> get(ParallelBranchHandle<T> branch);
```

The task overload's optional contains the result only when the dependency
succeeded. It is empty for a `FAILED` or `SKIPPED` dependency.

The branch overload reads one branch of a parallel task. The parallel task
must be a data dependency of the callback's task. The optional is present only
when the parallel task `SUCCEEDED` and the named branch succeeded. It is empty
for every other parallel-task status, including `STARTED`, and for a branch
that did not succeed. It is also empty when the parallel task is not a data
dependency. A trigger rule such as `ALL_DONE` can run a task whose parallel
dependency did not succeed. The callback then sees an empty optional, the same
as `get(TaskHandle<T>)` for a `FAILED` or `SKIPPED` dependency. The branch
handle supplies the result type `T`.

The branch value comes from the branch's own child operation record, the same
way native Java `ParallelDurableFuture` branch futures replay. A
completed-DAG replay does not run `register`, so it performs no branch read.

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
dependency. `SkipReason` is `TRIGGER_RULE` or `RUN_IF_PREDICATE`. `DepsError`
implements `std::error::Error`, so a callback can use `deps.get(&fetch)?`.

A failed or skipped data dependency has no entry in resolved deps. A callback
must not receive a stale or fabricated value for it.

A wait duration cannot depend on a task result. A parallel branch keeps the
native branch function shape. It does not receive the task's resolved deps.

#### TypeScript operation builder

```ts
interface TaskOperationBuilder<
  TDeps extends readonly AnyTaskHandle[],
  TLogger extends DurableLogger = DurableLogger,
> {
  step<TResult>(
    fn: StepTaskFn<TDeps, TResult>,
    config?: StepConfig<TResult>,
  ): TaskOperation<TResult>;

  wait(duration: Duration): TaskOperation<void>;

  invoke<TIn, TOut>(
    funcId: string,
    payloadFn: PayloadTaskFn<TDeps, TIn>,
    config?: InvokeConfig<TIn, TOut>,
  ): TaskOperation<TOut>;

  callback<TResult = string>(
    submitter: SubmitterTaskFn<TDeps, TLogger>,
    config?: WaitForCallbackConfig<TResult>,
  ): TaskOperation<TResult>;

  waitForCondition<TState>(
    check: CheckTaskFn<TDeps, TState, TLogger>,
    config: WaitForConditionConfig<TState>,
  ): TaskOperation<TState>;

  runInChildContext<TResult>(
    fn: ChildTaskFn<TDeps, TResult, TLogger>,
    config?: ChildConfig<TResult>,
  ): TaskOperation<TResult>;

  map<TIn, TOut>(
    items: MapItems<TDeps, TIn>,
    mapFunc: MapFunc<TIn, TOut, TLogger>,
    config?: MapConfig<TIn, TOut>,
  ): TaskOperation<BatchResult<TOut>>;

  parallel<TOut>(
    branches: (
      | ParallelFunc<TOut, TLogger>
      | NamedParallelBranch<TOut, TLogger>
    )[],
    config?: ParallelConfig<TOut>,
  ): TaskOperation<BatchResult<TOut>>;

  dag<
    THandles extends Record<string, AnyTaskHandle> = Record<string, never>,
  >(
    register: (
      subDagCtx: DagContext<TLogger>,
    ) => THandles | void | Promise<THandles | void>,
    config?: DagConfig,
  ): TaskOperation<DagResult<THandles>>;
}
```

`MapItems` is an array, or a function that returns an array. The function
receives resolved deps. It runs at task execution time. It must be synchronous
and deterministic.

`PayloadTaskFn` computes the invoke payload from resolved deps. It may return a
value or a promise. It does not receive a durable context.

`SubmitterTaskFn` receives resolved deps, callback ID, and the native callback
context. `CheckTaskFn` receives resolved deps, state, and the native check
context. `ChildTaskFn` receives resolved deps and the child durable context.

#### Python operation builder

```python
class TaskOperationBuilder:
    def step(
        self,
        fn: Callable[[Deps, StepContext], T],
        config: StepConfig | None = None,
    ) -> TaskOperation[T]: ...

    def wait(self, duration: Duration) -> TaskOperation[None]: ...

    def invoke(
        self,
        function_name: str,
        payload: Callable[[Deps], P],
        config: InvokeConfig[P, R] | None = None,
    ) -> TaskOperation[R]: ...

    def callback(
        self,
        submitter: Callable[[Deps, str, WaitForCallbackContext], None],
        config: WaitForCallbackConfig | None = None,
    ) -> TaskOperation[Any]: ...

    def wait_for_condition(
        self,
        check: Callable[[Deps, T, WaitForConditionCheckContext], T],
        config: WaitForConditionConfig[T],
    ) -> TaskOperation[T]: ...

    def run_in_child_context(
        self,
        func: Callable[[Deps, DurableContext], T],
        config: ChildConfig | None = None,
    ) -> TaskOperation[T]: ...

    def map(
        self,
        items: Sequence[U] | Callable[[Deps], Sequence[U]],
        func: Callable[[DurableContext, U, int, Sequence[U]], T],
        config: MapConfig | None = None,
    ) -> TaskOperation[BatchResult[T]]: ...

    def parallel(
        self,
        functions: Sequence[
            Callable[[DurableContext], T] | ParallelBranch[T]
        ],
        config: ParallelConfig | None = None,
    ) -> TaskOperation[BatchResult[T]]: ...

    def dag(
        self,
        register: Callable[[DagContext], object | None],
        config: DagConfig | None = None,
    ) -> TaskOperation[DagResult]: ...
```

The map function and parallel branch functions keep their native callback
shape. The items function receives resolved deps.

#### Java operation builder

Java passes `Deps` first to task operation callbacks. `Deps.get(handle)` returns
`Optional<T>`. The optional is empty when that data dependency did not succeed.

```java
interface TaskOperationBuilder {
    <T> TaskOperation<T> step(Class<T> type, StepTaskFunction<T> fn);
    <T> TaskOperation<T> step(Class<T> type, StepTaskFunction<T> fn, StepConfig config);

    TaskOperation<Void> wait(Duration duration);

    <I, O> TaskOperation<O> invoke(
            String functionName,
            Class<O> resultType,
            PayloadTaskFunction<I> payloadFn,
            InvokeConfig config);

    <T> TaskOperation<T> callback(
            Class<T> resultType,
            CallbackTaskFunction submitter,
            WaitForCallbackConfig config);

    <T> TaskOperation<T> waitForCondition(
            Class<T> stateType,
            CheckTaskFunction<T> check,
            WaitForConditionConfig<T> config);

    <T> TaskOperation<T> runInChildContext(
            Class<T> resultType,
            ChildTaskFunction<T> fn,
            RunInChildContextConfig config);

    <I, O> TaskOperation<MapResult<O>> map(
            Collection<I> items,
            Class<O> resultType,
            MapFunction<I, O> mapFunc,
            MapConfig config);

    <I, O> TaskOperation<MapResult<O>> map(
            MapItemsTaskFunction<I> items,
            Class<O> resultType,
            MapFunction<I, O> mapFunc,
            MapConfig config);

    ParallelTaskOperation parallel(ParallelConfig config);

    TaskOperation<DagResult> dag(
            Consumer<DagContext> register,
            DagConfig config);
}
```

`ParallelTaskOperation` is the internal parallel descriptor. Its `branch(...)`
methods match `ParallelTaskHandle` in section 3.1. They return the same
`ParallelBranchHandle<T>` values. The callback helper types
have these shapes:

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
interface CallbackTaskFunction {
    void submit(Deps deps, String callbackId, StepContext context);
}

@FunctionalInterface
interface CheckTaskFunction<T> {
    WaitForConditionResult<T> check(Deps deps, T state, StepContext context);
}

@FunctionalInterface
interface ChildTaskFunction<T> {
    T apply(Deps deps, DurableContext context);
}

@FunctionalInterface
interface MapItemsTaskFunction<I> {
    Collection<I> items(Deps deps);
}
```

Each operation method also has an overload that omits optional config.
`MapFunction` and parallel branches keep their native callback shapes. Java may
also accept `TypeToken<T>` wherever it accepts `Class<T>` for an operation result.

#### Go operation functions

Go uses package functions because methods cannot declare type parameters:

```go
func task[T any](
    d *DagBuilder,
    name string,
    deps []AnyHandle,
    build func(op *taskOp) taskOperation[T],
    opts ...TaskOption,
) TaskHandle[T]

func opStep[T any](
    op *taskOp,
    fn func(Deps, StepContext) (T, error),
    opts ...StepOption,
) taskOperation[T]

func opWait(op *taskOp, duration time.Duration) taskOperation[Void]

func opInvoke[O, I any](
    op *taskOp,
    functionID string,
    payload func(Deps) (I, error),
    opts ...InvokeOption,
) taskOperation[O]

func opCallback[O any](
    op *taskOp,
    submitter func(Deps, StepContext, string) error,
    opts ...WaitForCallbackOption,
) taskOperation[O]

func opWaitForCondition[S any](
    op *taskOp,
    check func(Deps, StepContext, S) (S, error),
    cfg ConditionConfig[S],
) taskOperation[S]

func opRunInChildContext[O any](
    op *taskOp,
    fn func(Deps, Context) (O, error),
    opts ...ChildOption,
) taskOperation[O]

func opMap[I, O any](
    op *taskOp,
    items func(Deps) ([]I, error),
    fn func(Context, I, int) (O, error),
    opts ...BatchOption,
) taskOperation[BatchResult[O]]

func opParallel[O any](
    op *taskOp,
    branches []Branch[O],
    opts ...BatchOption,
) taskOperation[BatchResult[O]]

func opSubDag(
    op *taskOp,
    register func(*DagBuilder) error,
    opts ...DagOption,
) taskOperation[*DagResult]
```

`opRunInChildContext` is the `runInChildContext` operation. `opSubDag` is the
nested `dag` operation. `opMap` takes an items function. The items function
receives resolved deps. This keeps the Go type checks at compile time.

#### Rust operation builder

Rust task operation descriptors do not implement `Future`. They expose only
configuration methods. They do not expose `.name()`, `.future()`, `.spawn()`,
or `.await`. This prevents a registration callback from starting an operation.

```rust
pub(crate) struct TaskOperationBuilder<'a> { /* ... */ }

impl<'a> TaskOperationBuilder<'a> {
    pub(crate) fn step<O, F, Fut>(&self, f: F) -> StepTaskOperation<O>
    where
        F: FnOnce(Deps, StepContext) -> Fut + Clone + Send + 'static,
        Fut: Future<Output = Result<O, BoxError>> + Send + 'static;

    pub(crate) fn wait(&self, duration: Duration) -> WaitTaskOperation;

    pub(crate) fn invoke<O, I, P>(&self, function_id: &str, payload: P) -> InvokeTaskOperation<O>
    where
        P: FnOnce(Deps) -> Result<I, BoxError> + Send + 'static;

    pub(crate) fn callback<O, F, Fut>(&self, submitter: F) -> CallbackTaskOperation<O>
    where
        F: FnOnce(Deps, StepContext, String) -> Fut + Clone + Send + 'static,
        Fut: Future<Output = Result<(), BoxError>> + Send + 'static;

    pub(crate) fn wait_for_condition<S, F, Fut>(
        &self,
        check: F,
        initial_state: S,
    ) -> WaitForConditionTaskOperation<S>
    where
        F: Fn(Deps, StepContext, S) -> Fut + Send + Sync + 'static,
        Fut: Future<Output = Result<S, BoxError>> + Send + 'static;

    pub(crate) fn run_in_child_context<O, F, Fut>(&self, f: F) -> ChildTaskOperation<O>
    where
        F: FnOnce(Deps, DurableContext) -> Fut + Send + 'static,
        Fut: Future<Output = Result<O, BoxError>> + Send + 'static;

    pub(crate) fn map<I, O, F, Fut, G>(
        &self,
        items: G,
        f: F,
    ) -> MapTaskOperation<I, O>
    where
        G: FnOnce(Deps) -> Result<Vec<I>, BoxError> + Send + 'static,
        F: Fn(DurableContext, I, usize) -> Fut + Send + Sync + 'static,
        Fut: Future<Output = Result<O, BoxError>> + Send + 'static;

    pub(crate) fn parallel<O>(
        &self,
        branches: Vec<Branch<O>>,
    ) -> ParallelTaskOperation<O>;

    pub(crate) fn dag<F>(&self, register: F) -> DagTaskOperation
    where
        F: FnOnce(&mut DagContext) + Send + 'static;
}
```

Each descriptor exposes the native operation's configuration methods, except
`.name()`, `.future()`, `.spawn()`, and execution methods. The wait-for-condition
descriptor exposes the native wait-strategy methods. The map and parallel
descriptors expose their native completion, nesting, concurrency, serdes, and
summary methods. The nested DAG descriptor exposes the DAG configuration
methods.

The `map` and `parallel` descriptors produce `BatchResult<O>` as the task
result. The value stored in `DagResult` for these tasks is
`BatchResult<O>`. This matches the native `await_batch()` and `spawn_batch()`
output. Native `.await`, `.spawn()`, and `IntoFuture` produce `Vec<O>` for map
and parallel instead. A DAG task keeps the full batch result, so it retains
item statuses, counts, and errors.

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
interface TaskHandle<TName extends string, TResult> {
  after(...deps: readonly AnyTaskHandle[]): this;
  triggerRule(rule: TriggerRule): this;
}
```

Python uses `after(*handles)` and `trigger_rule(rule)`. Go uses `After` and
`TriggerRule`. Rust uses `after` and `trigger_rule`.

`.after(...)` adds ordering dependencies. It does not add values to resolved
deps. The added edges participate in the trigger rule. A later `.triggerRule`
call replaces the earlier rule for that task.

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
`reads`.

`runIf(...)` sets the task predicate. It returns the same handle.

A handle subtype overrides all four methods when the chain must keep the subtype.
`ParallelTaskHandle` is the only such subtype in this specification. It returns
`ParallelTaskHandle` from all four methods. Section 3.1 shows the overrides and a
compile-valid parallel chain.

```java
var fetch = d.step(
        "fetch", Integer.class, (deps, stepContext) -> 10);
var doubled = d.step(
        "doubled", Integer.class, (deps, stepContext) ->
                deps.get(fetch).orElseThrow() * 2)
    .reads(fetch);
```

### 3.4 Registration errors

Registration must complete before any task starts. These errors fail the DAG
operation with no task operation events:

| Condition                                     | Error                                      |
| --------------------------------------------- | ------------------------------------------ |
| Invalid task name                             | `DagInvalidTaskNameError`                  |
| Duplicate task name                           | `DagDuplicateTaskError`                    |
| Dependency from another DAG                   | `DagForeignDependencyError`                |
| Unknown dependency                            | `DagUnknownDependencyError`                |
| Dependency cycle                              | `DagCycleError`                            |
| Builder produced no operation                 | `DagTaskOperationError`, reason `NONE`     |
| Builder called two operation methods          | `DagTaskOperationError`, reason `MULTIPLE` |
| Builder returned another builder's descriptor | `DagTaskOperationError`, reason `FOREIGN`  |

The three builder errors can only come from SDK code, as section 3.2 explains.

Late registration fails with `DagRegistrationClosedError`. It can happen after
tasks have started. It fails the DAG when the SDK detects it. Task operation
events that were already written remain in history. Section 3.5 gives the
late-registration cases.

Every DAG error is also an operation error. This rule covers every
registration error, `DagPredicateError`, and `DagCompletionError`. The
following table
names the operation error base for each DAG error:

| DAG error                    | JavaScript base         | Python base             | Java base                   | Go `errors.As` target     | Rust value       |
| ---------------------------- | ----------------------- | ----------------------- | --------------------------- | ------------------------- | ---------------- |
| `DagInvalidTaskNameError`    | `DurableOperationError` | `DurableOperationError` | `DurableOperationException` | `*durable.OperationError` | `OperationError` |
| `DagDuplicateTaskError`      | `DurableOperationError` | `DurableOperationError` | `DurableOperationException` | `*durable.OperationError` | `OperationError` |
| `DagForeignDependencyError`  | `DurableOperationError` | `DurableOperationError` | `DurableOperationException` | `*durable.OperationError` | `OperationError` |
| `DagUnknownDependencyError`  | `DurableOperationError` | `DurableOperationError` | `DurableOperationException` | `*durable.OperationError` | `OperationError` |
| `DagCycleError`              | `DurableOperationError` | `DurableOperationError` | `DurableOperationException` | `*durable.OperationError` | `OperationError` |
| `DagTaskOperationError`      | `DurableOperationError` | `DurableOperationError` | `DurableOperationException` | `*durable.OperationError` | `OperationError` |
| `DagPredicateError`          | `DurableOperationError` | `DurableOperationError` | `DurableOperationException` | `*durable.OperationError` | `OperationError` |
| `DagCompletionError`         | `DurableOperationError` | `DurableOperationError` | `DurableOperationException` | `*durable.OperationError` | `OperationError` |
| `DagRegistrationClosedError` | `DurableOperationError` | `DurableOperationError` | `DurableOperationException` | `*durable.OperationError` | `OperationError` |

Java appends `Exception` to exception type names. Go returns the corresponding
error values. Each Go value matches `*durable.OperationError` through
`errors.As`. Rust returns the corresponding `OperationError` value. Its
`OperationErrorKind` identifies the DAG error.

The SDK must reconstruct these error types from checkpoints. This includes
`DagRegistrationClosedError`. A nested DAG registration or predicate error
fails the nested task with the original error type.

### 3.5 Context misuse and late registration

#### Context misuse inside a DAG

The `register` callback receives only the DAG context. A developer can still
reach an outer `DurableContext` through a closure. Calling any operation on
that outer context while the DAG body runs fails the execution with the SDK's
context-usage error.

This rule covers three cases:

- an operation on the outer context inside `register`;
- an operation on the outer context inside a task callback; and
- an operation on the outer context inside a `runInChildContext` task, instead
    of the child context that the task receives.

The SDK behavior is:

| SDK    | Context-usage behavior                                                                                                                          |
| ------ | ----------------------------------------------------------------------------------------------------------------------------------------------- |
| JS     | `validateContextUsage` rejects a parent or sibling context. The message starts with `Context usage error` and says `parent or sibling context`. |
| Python | The current SDK main has no equivalent guard. T2 adds a check with the same outcome.                                                            |
| Java   | The current SDK main has no equivalent guard. T2 adds a check with the same outcome.                                                            |
| Go     | An operation on a context that is not the innermost active context returns `ErrWrongContext`.                                                   |
| Rust   | The SDK records a context-usage error that names the operation and the contexts. The execution fails.                                           |

A step task callback receives a `StepContext`. `StepContext` has no durable
operations. So a step callback cannot call a durable operation on its own
context. A `runInChildContext` task callback receives a child durable context.
It must use that child context for its operations.

JavaScript also has the ESLint rule `no-nested-durable-operations`. The rule
catches the closure case before deploy where it applies. It rejects use of the
same context object inside its own durable operation. It does not replace the
runtime check.

#### Late registration

Registration closes when `register` returns. In JavaScript, it closes when the
callback's returned promise resolves. Calling any task method on `d` after that
point throws `DagRegistrationClosedError`. It fails the DAG.

The error covers these cases:

- a task method called inside a running task;
- a task method called after an `await` in a task callback; and
- a task method called from a stored reference to `d`.

JavaScript, Python, and Go use `DagRegistrationClosedError`. Java uses
`DagRegistrationClosedException`. Rust returns the corresponding
`OperationError` value, identified by `OperationErrorKind`. The error is an
operation error. The SDK reconstructs it from checkpoints like the other DAG
errors.

## 4. Task names and IDs

### 4.1 Names

A task name must:

- match `^[a-zA-Z0-9_]+$`;
- contain 1 to 100 characters;
- not contain the substring `DAG_NODE_T_`.

The substring check is case-sensitive. It prevents a task name from creating an
ambiguous ID boundary.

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

T1 supplies the internal explicit-ID path. T2 constructs these IDs. Task
operation IDs do not advance the context's counter.

### 4.3 Explicit-ID operation path (T1)

T1 adds an internal API that runs an existing operation under an ID supplied by
the caller. The operation keeps its native handler, retry behavior, serdes, and
errors. The call does not advance the context's counter. Replay finds the
operation by the supplied ID.

The covered operations and their explicit-ID behavior are:

| Operation                            | Explicit-ID behavior                                                                                                                        |
| ------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------- |
| Step, wait, invoke, waitForCondition | The whole operation runs under the supplied ID.                                                                                             |
| Child context                        | The child context runs under the supplied ID.                                                                                               |
| Map, parallel                        | Only the map or parallel container takes the supplied ID. Items and branches keep their native counter IDs inside that container.           |
| Callback                             | The outer callback container takes the supplied ID. The wait-for-callback operation and its inner operations keep the shape in section 7.3. |

For map and parallel, the container supplies the task's stable identity in
history. The item and branch IDs remain counter-based within the container, as
they are for native map and parallel. The same rule applies to callback's inner
operations.

In Rust, `step`, `wait`, `invoke`, `run_in_child_context`,
`wait_for_condition`, `create_callback`, `wait_for_callback`, `map`, and
`parallel` claim their IDs when the builder is created. A combinator claims
its ID on first poll or spawn. `with_retry` claims its ID when its builder
becomes a future, through `into_future`, `.future()`, or `.spawn()`. So T1
supplies the explicit ID when the operation builder is created. A task
descriptor itself claims no ID during registration.

## 5. Scheduling, trigger rules, and skips

### 5.1 Scheduler

The scheduler tracks all registered tasks. A task becomes ready when its last
data or ordering dependency reaches a terminal state. `SUCCEEDED`, `FAILED`,
and `SKIPPED` are terminal. `STARTED` is not terminal. A task with no
dependencies becomes ready when registration finishes.

Ready tasks run concurrently up to `maxConcurrency`. The default is 40 when the
DAG config omits it. This default applies to top-level and nested DAGs. An
explicit value wins. A native map or parallel task keeps its own concurrency
default.

When several tasks become ready at the same moment, the scheduler starts them
in registration order, up to `maxConcurrency`. If `maxConcurrency` prevents
some of them from starting, the remaining tasks start in registration order as
slots become available. The start events of tasks that become ready together
follow registration order and are part of the contract. The completion order of
concurrent tasks is not part of the contract.

A failed task does not stop independent tasks. The scheduler drains all work
that can still run. A default DAG therefore runs every task whose trigger rule
allows it, even after another task fails.

A skip writes no operation events. It still releases downstream scheduling, so
a skip can cascade through default `ALL_SUCCESS` tasks.

### 5.2 Trigger rules

The trigger rule uses the terminal states of all upstream data and ordering
dependencies. The six rules are:

| Rule          | Runs when                                                    | Empty upstream set |
| ------------- | ------------------------------------------------------------ | ------------------ |
| `ALL_SUCCESS` | Every upstream task succeeded                                | Runs               |
| `ALL_FAILED`  | Every upstream task failed, and at least one upstream exists | Does not run       |
| `ALL_DONE`    | Every upstream task is terminal                              | Runs               |
| `ANY_SUCCESS` | At least one upstream task succeeded                         | Does not run       |
| `ANY_FAILED`  | At least one upstream task failed                            | Does not run       |
| `NONE_FAILED` | No upstream task failed                                      | Runs               |

`ALL_SUCCESS`, `ALL_FAILED`, `ALL_DONE`, and `NONE_FAILED` require all upstream
tasks to be terminal before evaluation. `ANY_SUCCESS` and `ANY_FAILED` use the
same scheduler barrier, then test whether any upstream has the requested state.
`ANY_FAILED` and `ALL_FAILED` require at least one upstream.

`ALL_SUCCESS` is the default. `defaultTriggerRule` in DAG config changes the
default for tasks that do not call `.triggerRule(...)`.

### 5.3 `runIf` and skip reasons

The scheduler evaluates the trigger rule first. If the rule is not met, the task
is `SKIPPED` with skip reason `TRIGGER_RULE`.

If the trigger rule is met and `runIf` returns false, the task is `SKIPPED` with
skip reason `RUN_IF_PREDICATE`. Its operation does not start.

If `runIf` throws, the DAG aborts with `DagPredicateError`. The task gets no
terminal state. The scheduler starts no more tasks. The DAG container records
the failure. Compensation tasks must not run because of this abort. A nested
DAG reports `DagPredicateError` as the failed nested task's error.

A throwing predicate is a deterministic code error. It is not a failed task
outcome. So the DAG does not convert it to `COMPLETED_WITH_FAILURES`.

### 5.4 Operation failures

A native operation failure makes the task `FAILED`. The task error is the native
operation error, such as `StepError`, `InvokeError`, or `ChildContextError`.
The scheduler still drains other runnable tasks unless early completion stops
it.

The DAG operation itself succeeds and returns `DagResult` when task failures
were drained. The caller can inspect `failed()` or call `throwIfError()`.

## 6. `DagResult`

### 6.1 Task outcomes

A task outcome has these fields:

| Field        | Meaning                                                 |
| ------------ | ------------------------------------------------------- |
| `name`       | Task name                                               |
| `status`     | `SUCCEEDED`, `FAILED`, `SKIPPED`, or `STARTED`          |
| `result`     | Result of a successful task                             |
| `error`      | Native error of a failed task                           |
| `skipReason` | `TRIGGER_RULE` or `RUN_IF_PREDICATE` for a skipped task |

`STARTED` means that the task was running when early completion ended the DAG.
A task that never started has no outcome. A skipped task has an outcome even
though it has no operation checkpoint. `name` and `status` are always present.
Only the status-dependent field is present: `result` for `SUCCEEDED`, `error`
for `FAILED`, and `skipReason` for `SKIPPED`.

### 6.2 Common result members

Every SDK exposes these concepts:

- `successCount`, the number of `SUCCEEDED` tasks;
- `failureCount`, the number of `FAILED` tasks;
- `skippedCount`, the number of `SKIPPED` tasks;
- `totalCount`, the number of registered tasks;
- `completionReason`;
- `succeeded()`, `failed()`, and `skipped()` collections;
- `throwIfError()`.

`totalCount` includes registered tasks that never started. `STARTED` and
never-started tasks do not count as successes, failures, or skips. So the three
outcome counts can be less than `totalCount` after early completion.

`succeeded()`, `failed()`, and `skipped()` return task outcomes in registration
order. Each outcome includes the task name. A `STARTED` outcome appears only in
the per-task result collection. Read
that collection with `result.tasks[name]` in TypeScript,
`result.results[name]` in Python, `result.getTask(name, type)` in Java,
`durable.TaskByName[T](result, name)` in Go, or `result.task(name)` in Rust.

`throwIfError()` throws the first failed task's native error in registration
order. When no task failed and `completionReason` is
`CUSTOM_COMPLETION_FAILED`, it throws the DAG completion error described below.
It returns normally in every other case. Skips and `STARTED` outcomes do not
make it throw.

A custom completion predicate can mark the DAG as failed without failing any
task. Native map and parallel surface this case with a batch completion error.
DAG uses its own completion error:

| SDK    | DAG completion error     |
| ------ | ------------------------ |
| JS     | `DagCompletionError`     |
| Python | `DagCompletionError`     |
| Java   | `DagCompletionException` |
| Go     | `DagCompletionError`     |
| Rust   | `DagCompletionError`     |

The error carries `completionReason`, which is `CUSTOM_COMPLETION_FAILED`.
Java uses the `Exception` suffix, as section 3.4 requires. The SDK reconstructs
this error from the checkpointed `completionReason`. The checkpoint does not
store it as a separate task error. A completed DAG replays `completionReason`
from its DAG checkpoint, and `throwIfError()` constructs the same error.

### 6.3 Completion reasons

The completion reasons are:

| Reason                        | Meaning                                                    |
| ----------------------------- | ---------------------------------------------------------- |
| `ALL_COMPLETED`               | All registered tasks became terminal and no task failed    |
| `COMPLETED_WITH_FAILURES`     | All runnable work drained and at least one task failed     |
| `MIN_SUCCESSFUL_REACHED`      | `minSuccessful` stopped the scheduler early                |
| `FAILURE_TOLERANCE_EXCEEDED`  | A configured failure tolerance stopped the scheduler early |
| `CUSTOM_COMPLETION_SUCCEEDED` | `shouldComplete` stopped the scheduler with success        |
| `CUSTOM_COMPLETION_FAILED`    | `shouldComplete` stopped the scheduler with failure        |

`COMPLETED_WITH_FAILURES` does not throw by itself. `CUSTOM_COMPLETION_FAILED`
does not require a failed task. `throwIfError()` throws the DAG completion
error for that reason even when every task succeeded or was skipped. An empty
DAG returns `ALL_COMPLETED`, with all counts equal to zero.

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

    result.tasks.doubled?.result; // number | undefined
    result.tasks.doubled?.status; // TaskStatus | undefined
    result.tasks["other"]?.result; // unknown
    ```

    Each task entry is a `TaskExecution<T>`:

    ```ts
    type TaskStatus = "SUCCEEDED" | "FAILED" | "SKIPPED" | "STARTED";

    type SkipReason = "TRIGGER_RULE" | "RUN_IF_PREDICATE";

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

    interface DagResult<
      THandles extends Record<string, AnyTaskHandle> = Record<string, never>,
    > {
      readonly tasks: {
        readonly [K in keyof THandles]?: TaskExecution<ResultOf<THandles[K]>>;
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
    `__proto__` and `constructor` are ordinary keys. A task that never started
    has no key. `result`, `error`, and `skipReason` are `undefined` unless the
    status is `SUCCEEDED`, `FAILED`, or `SKIPPED`, respectively. The SDK
    exposes task outcomes only through `tasks`.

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
    6.1. `DagResult.results` is a `dict[str, TaskExecution]`. A missing key
    means the task never started. `result`, `error`, and `skip_reason` are
    `None` unless the status is `SUCCEEDED`, `FAILED`, or `SKIPPED`,
    respectively. The result also exposes `success_count`, `failure_count`,
    `skipped_count`, `total_count`, `completion_reason`, `succeeded()`,
    `failed()`, `skipped()`, and `throw_if_error()`.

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

    `DurableOperationException` is in `software.amazon.lambda.durable.exception`.
    It is the base class of `StepException`, `InvokeException`,
    `ChildContextFailedException`, and the other operation exceptions.

    `getTask` returns an empty optional only when the task never started:

    ```java
    <T> Optional<TaskExecution<T>> getTask(String name, Class<T> type);
    <T> Optional<TaskExecution<T>> getTask(String name, TypeToken<T> type);
    ```

    A `STARTED` task returns a present `TaskExecution` whose three optional
    fields are empty. `TaskStatus` uses `SUCCEEDED`, `FAILED`, `SKIPPED`, and
    `STARTED`. `SkipReason` uses `TRIGGER_RULE` and `RUN_IF_PREDICATE`. Java
    also exposes `succeeded()`, `failed()`, `skipped()`, `successCount()`,
    `failureCount()`, `skippedCount()`, `totalCount()`, `completionReason()`,
    and `throwIfError()`.

    A parallel branch is not a task. `DagResult` has no branch accessor. Java
    reads a branch value only inside a dependent task, through
    `deps.get(branchHandle)` (section 3.2). The other SDKs read a branch value
    from the parallel task's `BatchResult`. Java keeps `ParallelResult` to
    aggregate counts and statuses, so `DagResult` stores no branch values.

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

    `TaskByName` returns `false` only when the task never started. It returns
    `true` for a `STARTED` task. `Result` is the zero value unless the task
    succeeded. `Err` is nil unless the task failed. For a failed task, `Err`
    holds the native operation error, such as `*StepError`, `*InvokeError`, or
    `*ChildContextError`. `errors.As` also matches every operation error as
    `*durable.OperationError`. `SkipReason` is the zero value unless the task
    was skipped. `TaskStatus` and `SkipReason` use the values in section 6.1.
    `DagResult` also exposes `Succeeded()`, `Failed()`, `Skipped()`,
    `SuccessCount()`, `FailureCount()`, `SkippedCount()`, `TotalCount()`,
    `CompletionReason()`, and `ThrowIfError() error`.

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

    `task` returns `None` only when the task never started. It returns `Some`
    with `TaskStatus::Started` for a running task that early completion
    abandoned. `result`, `error`, and `skip_reason` are `Some` only for
    `Succeeded`, `Failed`, and `Skipped`, respectively. `T` follows the SDK's
    serdes convention and implements `DeserializeOwned`. The task error uses
    `OperationError`, the error type that every Rust operation future returns.
    `TaskStatus` uses `Succeeded`, `Failed`, `Skipped`, and `Started`.
    `SkipReason` uses `TriggerRule` and `RunIfPredicate`. `DagResult` also
    exposes `succeeded()`, `failed()`, `skipped()`, `success_count()`,
    `failure_count()`, `skipped_count()`, `total_count()`,
    `completion_reason()`, and `throw_if_error()`.

Typed access uses the task name. It does not use a handle after `dag()`
returns. A completed DAG can replay from its checkpoint without running
`register`, so a handle variable outside `register` may be unassigned.

## 7. Execution history

### 7.1 DAG container

The DAG container emits `ContextStarted`, then `ContextSucceeded` or
`ContextFailed`. Its SubType is `Dag`. Its `Name` is the DAG name. Its `Id` is
the DAG container ID.

Task operations use the DAG container as `ParentId`. A task name is the native
operation name. There is no per-task wrapper.

### 7.2 Native operations

| Task kind          | Native history under the DAG container                                    |
| ------------------ | ------------------------------------------------------------------------- |
| Step               | `StepStarted` and a terminal step event, SubType `Step`, name = task name |
| Wait               | `WaitStarted` and `WaitSucceeded`, SubType `Wait`, name = task name       |
| Invoke             | `ChainedInvokeStarted` and a terminal invoke event, name = task name      |
| Wait for condition | Step events, SubType `WaitForCondition`, name = task name                 |
| Child context      | Context events, SubType `RunInChildContext`, name = task name             |
| Map                | Context events, SubType `Map`, name = task name                           |
| Parallel           | Context events, SubType `Parallel`, name = task name                      |
| Callback           | The two-level callback shape in section 7.3                               |
| Nested DAG         | Context events, SubType `Dag`, name = task name                           |

Map iterations and parallel branches follow the native map and parallel history
rules. `nesting` controls whether those child contexts are checkpointed or
virtual. The DAG scheduler does not add another wrapper around them.

A child context failure is recorded as `ChildContextError`, as it is for a
standalone child context. A nested DAG registration or predicate error is an
operation error and retains its original DAG error type.

### 7.3 Callback task

A callback task has an outer container and the native wait-for-callback shape:

```text
ContextStarted   SubType=Callback         Name=<task>  ParentId=<dag>
  ContextStarted SubType=WaitForCallback  Name=<task>  ParentId=<callback container>
    CallbackStarted SubType=Callback                   ParentId=<waitForCallback>
    StepStarted     SubType=Step                       ParentId=<waitForCallback>
```

The inner step runs the submitter. The callback operation has no name of its
own. The task name belongs to the outer container and the wait-for-callback
operation.

### 7.4 Nested DAG

The nested task is a `Dag` container under the outer DAG container. Its name is
the task name. Inner task operations have the nested container as `ParentId`.
The nested task result is a `DagResult`.

## 8. Checkpoint format and replay

### 8.1 Normal result

The DAG container checkpoints a serialized `DagResult`. The payload has this
JSON schema:

```json
{
  "tasks": [
    {
      "name": "fetch",
      "status": "SUCCEEDED",
      "resultKind": "plain",
      "result": 10
    },
    {
      "name": "charge",
      "status": "FAILED",
      "error": {
        "errorType": "StepError",
        "errorMessage": "card declined",
        "errorData": null,
        "stackTrace": ["..."]
      }
    },
    {
      "name": "refund",
      "status": "SKIPPED",
      "skipReason": "TRIGGER_RULE"
    },
    {
      "name": "enrich",
      "status": "STARTED"
    }
  ],
  "successCount": 1,
  "failureCount": 1,
  "skippedCount": 1,
  "totalCount": 4,
  "completionReason": "MIN_SUCCESSFUL_REACHED"
}
```

The `tasks` array is in registration order. It has one entry per task that
started or was skipped. A task that never started has no entry.

The entry fields are:

- `name`, a string;
- `status`, one of `SUCCEEDED`, `FAILED`, `SKIPPED`, or `STARTED`;
- `resultKind`, required for `SUCCEEDED`, one of `plain`, `map`, `parallel`, or
    `dag`;
- `result`, required for `SUCCEEDED`, the serialized result or `null` for a
    void operation;
- `error`, required for `FAILED`, the serialized native error;
- `skipReason`, required for `SKIPPED`, one of `TRIGGER_RULE` or
    `RUN_IF_PREDICATE`.

`resultKind` tells the SDK how to deserialize `result`. `plain` is the native
operation result. `map` and `parallel` are the serialized `BatchResult`. `dag`
is a serialized `DagResult` using this schema. The error object has
`errorType` (string or null), `errorMessage` (string or null), `errorData`
(string or null), and `stackTrace` (an array of strings or null). Each SDK maps
these fields to its native error type.

The top-level fields are `successCount`, `failureCount`, `skippedCount`, and
`totalCount`, all non-negative integers, and `completionReason`, one of the
strings in section 6.3. The serialized payload must preserve native result and
error types through the SDK's serdes.

A completed DAG replays from this checkpoint without running `register`.

### 8.2 Large results

The checkpoint size limit is the SDK's existing checkpoint limit.

When the serialized `DagResult` exceeds that limit, the DAG checkpoint stores an
SDK-owned envelope instead of the per-task results and errors. The envelope has
this JSON schema:

```json
{
  "tasks": [
    { "name": "fetch", "status": "SUCCEEDED" },
    { "name": "charge", "status": "FAILED" },
    {
      "name": "refund",
      "status": "SKIPPED",
      "skipReason": "TRIGGER_RULE"
    }
  ],
  "startedTaskNames": ["enrich"],
  "successCount": 1,
  "failureCount": 1,
  "skippedCount": 1,
  "totalCount": 4,
  "completionReason": "MIN_SUCCESSFUL_REACHED"
}
```

The `tasks` array has one entry for every terminal task, in registration order.
It records `name` and `status`, plus `skipReason` for a skipped task. It does
not contain `result`, `error`, or `resultKind`. A failed task's error is read
from its own operation checkpoint during replay.

`startedTaskNames` contains the names of tasks whose status is `STARTED`, in
registration order. The field is present even when it is empty, and its
presence identifies the envelope. A task that never started appears in neither
`tasks` nor `startedTaskNames`.

The checkpoint also requests child replay, using the SDK's existing
`ReplayChildren` mechanism or its equivalent.

On replay, every SDK runs the DAG body again. This rule includes JavaScript. The
SDK runs `register` and the scheduler again. Each task operation reads its own
checkpoint instead of running its body. Tasks with no operation checkpoint
recompute their skip state from the deterministic registration and predicates.
The scheduler starts no task that the envelope does not record as terminal or
list in `startedTaskNames`. A `STARTED` task's operation can finish during the
rerun. Its downstream tasks do not start, even when that completion makes them
ready.

The rerun runs `register` again. A reading task whose body runs in the rerun,
such as a `STARTED` task whose operation finishes, reads the branch value from
that branch's child operation record. The envelope adds no branch payload.

The SDK then builds the `DagResult` from the envelope, not from the rerun's
outcomes:

1. The envelope counts and `completionReason` replace the computed counts and
    reason.
1. For each entry in the envelope's `tasks`, the status and skip reason come
    from the envelope. A `SUCCEEDED` task's result comes from that task's own
    operation checkpoint. A `FAILED` task's error comes from its own operation
    checkpoint. Registration supplies the task kind, so the SDK can deserialize
    the result without a `resultKind` field in the envelope.
1. Each name in `startedTaskNames` has status `STARTED`. It keeps that status
    even when its operation checkpoint finished during the original run. It has
    no result or error.
1. A task absent from the envelope has no outcome. It stays absent even when
    the rerun computes a skip state for it. For example, the envelope records
    `enrich` in `startedTaskNames`, and `notify` depends on `enrich`. The
    `enrich` operation finishes during the rerun. `notify` is absent from the
    envelope, so the scheduler does not start it, and the `DagResult` omits it.

These rules preserve early completion and the never-started omissions. They
also make the large-result guarantee hold. Every terminal status and skip
reason is in the envelope. Every successful result and failed error is in the
task's own checkpoint. The envelope does not need to duplicate those payloads.

An SDK must not reconstruct a large `DagResult` only from per-task checkpoints
without rerunning the body. That would give JavaScript different behavior from
the other SDKs.

## 9. Configuration and completion

### 9.1 DAG config

`DagConfig` has these fields:

| Field                | Meaning                                                                    |
| -------------------- | -------------------------------------------------------------------------- |
| `maxConcurrency`     | Maximum number of task operations running at once. Default 40 when omitted |
| `completionConfig`   | Early-completion rules                                                     |
| `defaultTriggerRule` | Default trigger rule for tasks without an explicit rule                    |
| `nesting`            | Default nesting for map and parallel tasks                                 |

`nesting` uses the existing `NESTED` and `FLAT` values. A map or parallel
operation config can override it.

`maxConcurrency` defaults to 40 when the config omits it, for top-level and
nested DAGs. An explicit value wins. Map and parallel tasks keep their own
native defaults. DAG adds no validation of the value.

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

### 9.2 Completion config

`completionConfig` reuses the existing map and parallel completion concepts:

- `minSuccessful`;
- `toleratedFailureCount`;
- `toleratedFailurePercentage`;
- `shouldComplete`, where the SDK supports custom completion for map and
    parallel.

`shouldComplete` is mutually exclusive with the threshold fields. The existing
SDK validation rules apply to each field. The SDKs do not share one validation
range. For example, JavaScript accepts `minSuccessful: 0`. DAG adds no
validation rule.

A DAG without `completionConfig` drains all runnable tasks. Its completion
reason is `ALL_COMPLETED` when no task failed, or `COMPLETED_WITH_FAILURES` when
at least one task failed.

The scheduler evaluates a configured completion rule after each task becomes
terminal. A rule can complete the DAG before all tasks start. Then the scheduler
starts no new tasks.

For a custom predicate, the scheduler passes a DAG-specific completion
snapshot. Native map and parallel completion status types are not reused. Those
types count successful and failed items only, and cannot represent skipped or
started tasks.

The TypeScript shape is:

```ts
interface DagCompletionSnapshot {
  readonly successCount: number;
  readonly failureCount: number;
  readonly skippedCount: number;
  readonly startedCount: number;
  readonly totalCount: number;
  readonly taskStatuses: Readonly<Record<string, TaskStatus>>;
}
```

The counts have these meanings:

- `successCount`, `failureCount`, and `skippedCount` count tasks in those
    terminal states;
- `startedCount` counts tasks that are running at the evaluation point;
- `totalCount` counts all registered tasks.

`taskStatuses` has one entry for every task that has a status at the evaluation
point, including `STARTED` tasks. A task that never started is absent. The SDK
builds the JavaScript object with `Object.create(null)`, so every valid task
name is an ordinary key.

The per-language snapshot types are:

| SDK    | Snapshot type           | Per-task status access                          |
| ------ | ----------------------- | ----------------------------------------------- |
| JS     | `DagCompletionSnapshot` | `taskStatuses[taskName]`                        |
| Python | `DagCompletionSnapshot` | `task_statuses[task_name]`                      |
| Java   | `DagCompletionSnapshot` | `taskStatuses().get(taskName)`                  |
| Go     | `DagCompletionSnapshot` | `TaskStatuses[taskName]`                        |
| Rust   | `DagCompletionSnapshot` | `task_status(task_name)`, returning an `Option` |

Python uses the field names `success_count`, `failure_count`, `skipped_count`,
`started_count`, `total_count`, and `task_statuses`. Go uses the exported field
names `SuccessCount`, `FailureCount`, `SkippedCount`, `StartedCount`,
`TotalCount`, and `TaskStatuses`. Rust uses the same snake_case fields as
Python and exposes `task_status`. Java exposes the TypeScript field names as
record accessors.

`shouldComplete` returns the SDK's native completion decision type. A
completing decision with success sets `CUSTOM_COMPLETION_SUCCEEDED`. A
completing decision with failure sets `CUSTOM_COMPLETION_FAILED`. The predicate
must be deterministic and must not start durable operations.

### 9.3 Early completion outcomes

After early completion:

- tasks already running have status `STARTED`;
- tasks that never started have no outcome;
- successful, failed, and skipped tasks keep their outcomes;
- `totalCount` remains the number of registered tasks;
- the completion reason records the rule that stopped the scheduler.

A task that is running when the DAG completes can have a native operation
checkpoint in progress. Its `DagResult` status is still `STARTED`.

## 10. Error behavior

Registration and predicate errors fail the DAG operation. They do not produce a
successful `DagResult` for that DAG.

A nested DAG is also a task operation in its parent DAG. A nested registration
or predicate error fails that task. The task error keeps the original DAG error
type. Section 3.4 makes each DAG error an operation error. So the parent task's
`error` field can hold the original DAG error.

Task operation errors are task outcomes. They do not fail the DAG operation
when the scheduler can return a `DagResult`. The caller chooses whether to call
`throwIfError()`.

A failed DAG container records its error. Error reconstruction must preserve
each DAG error type and each task's native operation error type.

## 11. Experimental marking

Every public DAG symbol must carry the language's experimental marking from the
first implementation PR:

| SDK    | Required marking                                                                                 |
| ------ | ------------------------------------------------------------------------------------------------ |
| JS     | `@experimental` TSDoc tag                                                                        |
| Python | `Experimental; may change or be removed in a future release.` in the docstring                   |
| Java   | `@Experimental` from `software.amazon.lambda.durable.annotations.Experimental`                   |
| Go     | `// EXPERIMENTAL: this ... is experimental and may be changed or removed ...` in the doc comment |
| Rust   | `/// Experimental: this ... may change or be removed in a future release.` in the doc comment    |

The marking applies to entry points, builders, handles, result types, config
types, errors, enums, helper functions, and operation descriptor types. It also
applies while `dag` is unexported.

## 12. Implementation map

Every implementation task uses the following sections:

| Task | Required sections                                                             |
| ---- | ----------------------------------------------------------------------------- |
| T1   | Sections 4.2 and 4.3 for explicit IDs; section 7 for native operation history |
| T2   | Sections 2, 3.1, 3.2, 3.3, 3.4, 3.5, 4, and 10                                |
| T3   | Sections 5.1, 5.4, 6, 7.1, 7.2, 8.1, and 9.1                                  |
| T4   | Sections 3.3, 5.1, and 6.3                                                    |
| T5   | Sections 5.2, 5.3, 6.1, and 6.2                                               |
| T6   | Sections 3.1, 3.2, 7.2, and 8                                                 |
| T7   | Sections 3.1, 3.2, 7.2, and 9.1                                               |
| T8   | Sections 3.1, 3.2, and 7.3                                                    |
| T9   | Sections 3.1, 3.2, 3.4, 4.2, 7.4, and 10                                      |
| T10  | Sections 6.1, 6.3, 8.2, and 9                                                 |
| T11  | Section 6.4 and each operation callback shape in section 3.2                  |
| T12  | Sections 1, 2, 11, and the examples in section 2.2                            |

## 13. Decisions

This section records the decisions that the earlier open questions held. Each
decision is part of this specification. No open items remain.

### 13.1 Large-result replay

Every SDK, including JavaScript, reruns the DAG body when a result exceeds the
checkpoint size limit. The envelope keeps every task's status, skip reason, and
`startedTaskNames`. Results and errors come from each task's own checkpoint.
A Java task that reads a branch during the rerun reads the branch's child
operation record. The envelope stores no branch values.
Each SDK exposes one per-task outcome lookup. It distinguishes `STARTED` from a
task that never started.

### 13.2 Trigger rule names and empty upstreams

The six trigger rules are `ALL_SUCCESS`, `ALL_DONE`, `ALL_FAILED`,
`ANY_FAILED`, `ANY_SUCCESS`, and `NONE_FAILED`. The empty-upstream table in
section 5.2 stands.

### 13.3 Default concurrency

`maxConcurrency` defaults to 40 when it is omitted, for top-level and nested
DAGs. An explicit value wins. Map and parallel tasks keep their native
defaults.

### 13.4 Java dependency convenience

Java task methods have no `deps` argument. Java declares data dependencies with
`TaskHandle.reads(handle...)`. The dependency is read through
`Deps.get(handle)` and counts for trigger rules exactly like a `deps` argument
in another SDK.

### 13.5 Cross-run task-ID conformance

The conformance suite gets a generic cross-run check in the runner, in a
separate conformance PR, and the ID-stability pair (scenarios 13-3 and 13-4)
uses it. The conformance runner defines the check's input format.

### 13.6 Event-count assertions

The conformance suite asserts no event counts. It does not use
`ExpectedEventCount`.

### 13.7 Callback shape with no deps

Every operation callback in every SDK takes `deps` first, including JavaScript
and tasks with no deps. A no-deps task receives an empty deps object, and
JavaScript has no native-shape overload.

### 13.8 One public method per operation

The public task API has one method per operation on the DAG context. Each
method calls the internal `task(name, deps, build, config?)` path. That path,
the operation builder, and the operation descriptor type stay internal in
every SDK. Go uses package functions in the `dag` package because Go methods
cannot declare type parameters.

The reasons are:

1. A method per operation reads like the native operation. It needs no import.
    It appears in autocomplete on the DAG context.
1. A public `task` method needs a builder call inside it. That is two calls for
    one task.
1. Decision 13.7 removed the no-deps callback overloads. Those overloads were
    the main cost of per-operation methods.
1. A public `task` next to the methods gives two public ways to add one task.
    So `task` stays internal. It can become public later without breaking
    callers.

The internal path keeps the one-operation checks. A public method supplies
exactly one operation by construction. So the `NONE`, `MULTIPLE`, and `FOREIGN`
errors can only come from SDK code.
