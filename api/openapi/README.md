# OpenAPI baseline

`expensor.openapi.yaml` is the generated OpenAPI document for the Expensor backend. It is committed to the repository on purpose, not treated as a throwaway build artifact.

## Regeneration

Use the Taskfile targets to generate and validate the swagger files.

- `task openapi:generate`
- `task openapi:check`

Regenerate the file whenever the annotated backend API surface changes. Committed drift is not acceptable; `task openapi:check` exists to catch it locally and in CI.

All API responses include `X-Trace-ID` when the HTTP span has a valid trace context. The value is a 32-character lowercase hexadecimal OpenTelemetry trace ID. Cross-origin clients can read both `X-Trace-ID` and `X-Request-ID`. See the [telemetry guide](../../docs/telemetry.md#find-the-trace-and-log) for the lookup workflow.
