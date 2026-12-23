import {
  durableExecutionTelemetry,
  type DurableExecutionTelemetryRecord,
  type TelemetryExporter,
} from "@aws/durable-execution-sdk-js-telemetry-exporter";

export class MemoryExporter implements TelemetryExporter {
  readonly records: DurableExecutionTelemetryRecord[] = [];

  async export(record: DurableExecutionTelemetryRecord): Promise<void> {
    this.records.push(record);
  }
}

export const telemetry = durableExecutionTelemetry({
  exporters: [new MemoryExporter()],
});
