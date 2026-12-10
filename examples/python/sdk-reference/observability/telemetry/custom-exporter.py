from typing import Any

from aws_durable_execution_sdk_python_telemetry_exporter import (
    DurableExecutionTelemetryConfig,
    durable_execution_telemetry,
)


class MemoryExporter:
    max_record_size_bytes: int | None = None

    def __init__(self) -> None:
        self.records: list[dict[str, Any]] = []

    def render(self, record: dict[str, Any]) -> Any:
        return record

    def export(self, record: dict[str, Any]) -> None:
        self.records.append(record)

    def flush(self) -> None:
        pass


exporter = MemoryExporter()
telemetry = durable_execution_telemetry(
    DurableExecutionTelemetryConfig(exporters=[exporter])
)
