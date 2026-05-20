# Vendor Matrix

| Vendor | Auth | Format | Retention model | Cost model |
|---|---|---|---|---|
| Splunk HEC | HEC token in `Authorization: Splunk ...` | JSON event payload to `/services/collector` | Splunk index retention policy | Ingest volume plus index retention |
| Datadog Logs | API key | JSON log event | Datadog log retention tier | Ingest volume plus retention tier |
| Elastic | API key | JSON document | Index lifecycle policy | Cluster storage and ingest capacity |
| S3+Athena | Bucket credentials or app IAM role | JSONL or partitioned objects | S3 object lock / lifecycle policy | Storage, requests, and Athena scan bytes |
