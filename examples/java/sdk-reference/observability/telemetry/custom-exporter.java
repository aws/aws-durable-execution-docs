import java.util.ArrayList;
import java.util.List;
import software.amazon.lambda.durable.telemetry.DurableExecutionTelemetry;
import software.amazon.lambda.durable.telemetry.DurableExecutionTelemetryConfig;
import software.amazon.lambda.durable.telemetry.DurableExecutionTelemetryRecord;
import software.amazon.lambda.durable.telemetry.TelemetryExporter;

public class CustomExporter {
    public static class MemoryExporter implements TelemetryExporter {
        private final List<DurableExecutionTelemetryRecord> records = new ArrayList<>();

        @Override
        public void export(DurableExecutionTelemetryRecord record) {
            records.add(record);
        }

        public List<DurableExecutionTelemetryRecord> records() {
            return records;
        }
    }

    public static void main(String[] args) {
        MemoryExporter exporter = new MemoryExporter();
        var telemetry = DurableExecutionTelemetry.durableExecutionTelemetry(
                DurableExecutionTelemetryConfig.builder()
                        .addExporter(exporter)
                        .build());
        // Pass telemetry to DurableConfig.Builder.withPlugins.
    }
}
