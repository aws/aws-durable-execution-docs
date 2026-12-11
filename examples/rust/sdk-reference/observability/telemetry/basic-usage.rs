use std::time::Duration;

use aws_durable_execution_sdk as durable;
use aws_durable_execution_sdk_telemetry_exporter::DurableExecutionTelemetry;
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
    let options = durable::Options::builder()
        .plugin(DurableExecutionTelemetry::builder().build())
        .build()?;
    durable::run_with_options(handler, options).await
}
