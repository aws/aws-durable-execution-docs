use std::sync::{Arc, Mutex};

use aws_durable_execution_sdk_telemetry_exporter::{
    DurableExecutionTelemetry, ExportFuture, TelemetryExporter, TelemetryRecord,
};

#[derive(Clone, Default)]
pub struct MemoryExporter {
    records: Arc<Mutex<Vec<TelemetryRecord>>>,
}

impl TelemetryExporter for MemoryExporter {
    fn export<'a>(&'a self, record: &'a TelemetryRecord) -> ExportFuture<'a> {
        Box::pin(async move {
            self.records
                .lock()
                .expect("memory exporter lock poisoned")
                .push(record.clone());
            Ok(())
        })
    }
}

fn main() {
    let exporter = MemoryExporter::default();
    let _telemetry = DurableExecutionTelemetry::builder()
        .exporter(exporter.clone())
        .build();
}
