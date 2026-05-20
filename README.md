# @plugin/audit-sink

External-SIEM fan-out for Lazuli audit rows. The plugin ships rows written to `lazuli_audit` into an immutable SIEM target so the app process cannot erase its own trail after commit.

Status: in development. v0.1 ships Splunk HEC; Datadog Logs, Elastic, and S3+Athena are declared vendor slots with unimplemented stubs.

## Usage

Import the plugin from generated Go boot code so its `init()` registers `@plugin/audit-sink`, then bind the `AuditSink` slot in `registry.lzi`.

```lzi
bindings
  audit_sink: AuditSink
    adapter @plugin/audit-sink
    endpoint env.SPLUNK_HEC_URL
    auth keys env.SPLUNK_HEC_TOKEN
```

## Environment

| Vendor | Required env | Notes |
|---|---|---|
| Splunk HEC | `SPLUNK_HEC_URL`, `SPLUNK_HEC_TOKEN` | Posts JSON to `/services/collector`. |
| Datadog Logs | `DATADOG_API_KEY` | Stub in v0.1. |
| Elastic | `ELASTIC_URL`, `ELASTIC_API_KEY` | Stub in v0.1. |
| S3+Athena | `S3_AUDIT_BUCKET` | Stub in v0.1. |

## Local Dev

Use Splunk Free with an HEC token, or exercise the S3+Athena shape locally with MinIO once that adapter is implemented. The Go smoke test uses `httptest.Server` and does not require a live SIEM.

## Audit

Closes `lazuli-cyber-owasp-2026-05-20:CRIT-2` by pairing SEC-C2's in-tree `lazuli_audit` write with external fan-out.
