use std::time::Duration;

use aws_durable_execution_sdk as durable;
use aws_durable_execution_sdk_telemetry_exporter::{
    DurableExecutionTelemetry, DynamoDbExporter, EmitMode, EventBridgeExporter, S3Exporter,
};
use serde::Deserialize;

#[derive(Deserialize)]
struct Event {
    id: String,
}

async fn handler(event: Event, ctx: durable::DurableContext) -> Result<String, durable::BoxError> {
    let data = ctx
        .step(move |_| async move { Ok(event.id) })
        .name("fetch-data")
        .await?;

    ctx.wait(Duration::from_secs(5)).name("cooldown").await?;

    Ok(ctx
        .step(move |_| async move { Ok(format!("processed {data}")) })
        .name("process")
        .await?)
}

#[tokio::main]
async fn main() -> Result<(), durable::BoxError> {
    let telemetry = DurableExecutionTelemetry::builder()
        .emit_mode(EmitMode::OnComplete)
        .sampling_rate(1.0)
        .exporter(S3Exporter::builder("durable-execution-telemetry-archive").build()?)
        .exporter(DynamoDbExporter::builder("durable-execution-telemetry-live").build()?)
        .exporter(EventBridgeExporter::builder().build()?)
        .build();

    let options = durable::Options::builder().plugin(telemetry).build()?;
    durable::run_with_options(handler, options).await
}
