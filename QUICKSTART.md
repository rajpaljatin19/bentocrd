# Quick Start Guide

## Prerequisites
- Kubernetes 1.20+
- kubectl configured
- Docker (for building images)
- Go 1.21+ (for development)

## 5-Minute Quick Start

### 1. Deploy the CRD

```bash
# Install the BentoPipeline CRD
kubectl apply -f config/crd/bases/bento.bentocrd.dev_bentopipelines.yaml

# Verify CRD installation
kubectl get crds | grep bentopipeline
```

### 2. Deploy the Controller

```bash
# Build and deploy controller
make docker-build docker-push IMG=<your-registry>/bentocrd:v0.1.0
make deploy IMG=<your-registry>/bentocrd:v0.1.0

# Verify controller is running
kubectl get pods -n bentocrd-system
```

### 3. Create Your First Pipeline

```bash
# Create a simple Kafka to HTTP pipeline
kubectl apply -f - <<EOF
apiVersion: bento.bentocrd.dev/v1beta1
kind: BentoPipeline
metadata:
  name: quickstart
spec:
  replicas: 1
  
  input:
    type: kafka
    config:
      addresses:
        - kafka-broker:9092
      topics:
        - quickstart
      consumer_group: bentocrd-quickstart
  
  output:
    type: http_client
    config:
      url: https://httpbin.org/post
      verb: POST
  
  pipeline:
    definition: |
      root = this
      root.timestamp = now()
EOF
```

### 4. Monitor Your Pipeline

```bash
# Watch pipeline status
kubectl get bentopipeline quickstart --watch

# Detailed status
kubectl describe bp quickstart

# Check pod logs
kubectl logs -l bentopipeline=quickstart -f
```

### 5. Check Metrics (if enabled)

```bash
# Enable metrics
kubectl patch bp quickstart -p '{"spec":{"metrics":true}}'

# Port-forward to prometheus endpoint
kubectl port-forward -l bentopipeline=quickstart 4195:4195

# In another terminal
curl http://localhost:4195/metrics | grep benthos
```

## Common Examples

### Example 1: File to File (Local Development)

```yaml
apiVersion: bento.bentocrd.dev/v1beta1
kind: BentoPipeline
metadata:
  name: file-processor
spec:
  replicas: 1
  
  input:
    type: file
    config:
      paths:
        - /data/input/*.json
  
  output:
    type: file
    config:
      path: /data/output/processed-${!timestamp_unix}.json
  
  pipeline:
    definition: |
      root = this
      root.processed = true
      root.processed_at = now()
```

### Example 2: GCP Pub/Sub with Secrets

```yaml
apiVersion: v1
kind: Secret
metadata:
  name: gcp-sa
type: Opaque
stringData:
  key.json: |
    {
      "type": "service_account",
      "project_id": "my-project",
      ...
    }
---
apiVersion: bento.bentocrd.dev/v1beta1
kind: BentoPipeline
metadata:
  name: gcp-pubsub
spec:
  replicas: 2
  
  input:
    type: gcp_pubsub
    config:
      project: my-project
      subscription: my-sub
  
  output:
    type: gcp_pubsub
    config:
      project: my-project
      topic: output-topic
  
  pipeline:
    definition: |
      root = if this.has("data") {
        this.data.from_base64() | from_json()
      } else {
        this
      }
  
  env:
    - name: GOOGLE_APPLICATION_CREDENTIALS
      value: /var/secrets/gcp/key.json
  
  secretRef:
    name: gcp-sa
    keys:
      key.json: /var/secrets/gcp/key.json
```

### Example 3: Kafka to BigQuery

```yaml
apiVersion: bento.bentocrd.dev/v1beta1
kind: BentoPipeline
metadata:
  name: kafka-to-bq
spec:
  replicas: 3
  
  input:
    type: kafka
    config:
      addresses:
        - kafka-bootstrap:9092
      topics:
        - events
      consumer_group: bq-consumer
  
  output:
    type: google_cloud_bigquery
    config:
      project: my-project
      dataset: events_dataset
      table: raw_events
      auto_create_table: true
  
  pipeline:
    definition: |
      # Parse Avro/JSON messages
      root = this | from_json()
      
      # Add ingestion timestamp
      root.ingestion_timestamp = now()
      root.pipeline_version = "1.0"
      
      # Type conversions
      root.user_id = this.user_id.string()
      root.event_timestamp = this.timestamp.number()
      
      # Filter invalid records
      root = if this.has("user_id") && this.has("event_type") {
        root
      } else {
        throw("Missing required fields")
      }
  
  resources:
    requests:
      cpu: "500m"
      memory: "512Mi"
    limits:
      cpu: "1000m"
      memory: "1Gi"
  
  rollingUpdate:
    maxSurge: 1
    maxUnavailable: 0
  
  metrics: true
  logLevel: info
```

### Example 4: Multiple Pipelines with Shared Config

```yaml
---
apiVersion: v1
kind: ConfigMap
metadata:
  name: shared-config
data:
  api-endpoint: "https://api.example.com"
  batch-size: "100"
---
apiVersion: bento.bentocrd.dev/v1beta1
kind: BentoPipeline
metadata:
  name: pipeline-1
spec:
  replicas: 2
  
  envFrom:
    - configMapRef:
        name: shared-config
  
  input:
    type: kafka
    config:
      addresses:
        - kafka:9092
      topics:
        - topic-1
  
  output:
    type: http_client
    config:
      url: ${API_ENDPOINT}/events
  
  pipeline:
    definition: |
      root = this
      root.batch_id = env("BATCH_SIZE")
---
apiVersion: bento.bentocrd.dev/v1beta1
kind: BentoPipeline
metadata:
  name: pipeline-2
spec:
  replicas: 2
  
  envFrom:
    - configMapRef:
        name: shared-config
  
  input:
    type: kafka
    config:
      addresses:
        - kafka:9092
      topics:
        - topic-2
  
  output:
    type: http_client
    config:
      url: ${API_ENDPOINT}/events
  
  pipeline:
    definition: |
      root = this
      root.batch_id = env("BATCH_SIZE")
```

## Troubleshooting

### Pipeline stuck in "Pending"

```bash
# Check events
kubectl describe bp quickstart

# Check pod status
kubectl get pods -l bentopipeline=quickstart

# Check pod logs
kubectl logs -l bentopipeline=quickstart --all-containers=true
```

### Validation errors

```bash
# Get detailed error
kubectl apply -f pipeline.yaml
# Error: ...validation failed...

# Check webhook logs
kubectl logs -n bentocrd-system -l app=bentocrd-webhook -f

# Dry-run to test before applying
kubectl apply -f pipeline.yaml --dry-run=client
```

### ConfigMap not found

```bash
# Ensure config is correct
kubectl get configmap pipeline-config -o yaml

# Recreate if needed
kubectl create configmap pipeline-config --from-file=config.yaml
```

### Memory/CPU issues

```bash
# Check current usage
kubectl top pods -l bentopipeline=quickstart

# Increase limits
kubectl patch bp quickstart -p '{"spec":{"resources":{"limits":{"memory":"1Gi","cpu":"500m"}}}}'
```

## Next Steps

1. **Read the documentation**: Check [README.md](./README.md) for comprehensive docs
2. **Explore features**: See [FEATURES.md](./FEATURES.md) for advanced usage
3. **Review examples**: Check `config/samples/` for more examples
4. **Monitor metrics**: Set up Prometheus scraping for metrics endpoint
5. **Set up GitOps**: Integrate with Argo CD or Flux for declarative management

## Development

### Run tests
```bash
make test
```

### Generate manifests after API changes
```bash
make manifests
```

### Run controller locally (against cluster)
```bash
make run
```

## Support

For issues, questions, or contributions:
- Check the [README.md](./README.md) for detailed documentation
- Review examples in `config/samples/`
- File issues on GitHub
