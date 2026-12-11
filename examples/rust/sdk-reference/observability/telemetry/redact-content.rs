use std::time::Duration;

use aws_durable_execution_sdk as durable;
use aws_durable_execution_sdk_telemetry_exporter::{
    ContentConfig, ContentSetting, DurableExecutionTelemetry,
};
use serde::{Deserialize, Serialize};
use serde_json::json;

#[derive(Deserialize)]
#[serde(rename_all = "camelCase")]
struct Event {
    order_id: String,
}

#[derive(Serialize, Deserialize)]
#[serde(rename_all = "camelCase")]
struct Order {
    order_id: String,
    status: String,
}

async fn handler(event: Event, ctx: durable::DurableContext) -> Result<Order, durable::BoxError> {
    let order = ctx
        .step(move |_| async move { Ok(event.order_id) })
        .name("fetch-order")
        .await?;

    ctx.wait(Duration::from_secs(5)).name("cooldown").await?;

    Ok(ctx
        .step(move |_| async move {
            Ok(Order {
                order_id: order,
                status: "processed".to_owned(),
            })
        })
        .name("process")
        .await?)
}

#[tokio::main]
async fn main() -> Result<(), durable::BoxError> {
    let content = ContentConfig::new()
        .input(ContentSetting::transform(|input| {
            Ok(json!({ "orderId": input["orderId"] }))
        }))
        .output(ContentSetting::transform(|output| {
            Ok(json!({ "status": output["status"] }))
        }));

    let telemetry = DurableExecutionTelemetry::builder()
        .sampling_rate(0.1)
        .content(content)
        .build();

    let options = durable::Options::builder().plugin(telemetry).build()?;
    durable::run_with_options(handler, options).await
}
