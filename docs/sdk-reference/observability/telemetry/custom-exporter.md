# Write a custom exporter

Use a custom exporter when the built-in destinations do not fit your storage or delivery
system. A custom exporter implements the same interface as the built-in exporters. You can
register it next to them, and it receives the same record.

## Implement export

`export` is the only required method in TypeScript, Java, Go, and Rust. Python also
requires `render` and `flush`. The plugin calls `export` once for each record it emits
for the exporter.

The examples below keep records in memory so you can inspect them in a test. Replace the
body of `export` with the code that writes to your destination.

=== "TypeScript"

    ```typescript
    --8<-- "examples/typescript/sdk-reference/observability/telemetry/custom-exporter.ts"
    ```

=== "Python"

    ```python
    --8<-- "examples/python/sdk-reference/observability/telemetry/custom-exporter.py"
    ```

=== "Java"

    ```java
    --8<-- "examples/java/sdk-reference/observability/telemetry/custom-exporter.java"
    ```

=== "Go"

    ```go
    --8<-- "examples/go/sdk-reference/observability/telemetry/custom-exporter.go"
    ```

=== "Rust"

    ```rust
    --8<-- "examples/rust/sdk-reference/observability/telemetry/custom-exporter.rs"
    ```

=== "C#"

    The C# SDK does not include the Durable Execution Telemetry Exporter yet.

## Register the exporter

Each example also creates the plugin with the exporter. Add that plugin to your handler
configuration:

- **TypeScript**: Pass the plugin in the `plugins` array of `withDurableExecution`.
- **Python**: Pass the plugin in the `plugins` list of `@durable_execution`.
- **Java**: Pass the plugin to `DurableConfig.Builder.withPlugins`.
- **Go**: Pass `plugin.Plugin()` to `durable.WithPlugins`.
- **Rust**: Pass the plugin to `OptionsBuilder::plugin`.

Build the plugin factory once per handler, not once per invocation. The factory owns the
scheduler that serializes export and flush calls.

## Handle delivery failures

Return or throw an error when delivery fails. The plugin logs the failure and does not
retry the record. The failure does not fail the durable execution or stop the other
exporters. Add your own retry or dead-letter handling if you need it. Do not log
credentials or record payloads.

## Flush buffered records

If `export` buffers records, use `flush` to send the buffer before the invocation
returns. The plugin calls `flush` at the end of each sampled-in invocation, after the
records for that invocation. It can call `flush` more than once, and one flush can cover
records from more than one execution in the same environment. Return promptly because
the invocation waits for it. Leave `flush` empty when `export` writes each record
immediately.

The plugin does not call `export` and `flush` at the same time for one factory. Two
factories that share one exporter can call it at the same time.

## Set a size limit and measure the payload

A destination can reject a record that is too large. Set a size limit to let the plugin
trim a copy for this exporter before it calls `export`.

| Language   | Size limit                         | Payload measurement             |
| ---------- | ---------------------------------- | ------------------------------- |
| TypeScript | `maxRecordSizeBytes`               | `render(record)`                |
| Python     | `max_record_size_bytes`            | `render(record)`                |
| Java       | `maxRecordSizeBytes()`             | `render(record)`                |
| Go         | `SizeLimiter.MaxRecordSizeBytes()` | `RenderingSizeLimiter.Render()` |
| Rust       | `max_record_size_bytes()`          | `measured_text(record)`         |

If your exporter wraps the record in a request envelope, use the render or measurement
hook so the limit measures what you send. Otherwise, the plugin measures the record's
JSON. A trimmed record has `truncated: true`, and the plugin records what it dropped.

## Redact sensitive data

The plugin runs content transforms before it calls an exporter. Use them to remove or
replace input, output, and operation results before the record leaves your function. See
[Content](exporter.md#content).

## See also

- [Durable Execution Telemetry Exporter](exporter.md)
- [Durable Execution Telemetry](index.md)
- [Plugins](../plugins.md)
