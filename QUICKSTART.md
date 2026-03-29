# Quick Start Guide

## Prerequisites
- Kubernetes 1.20+ (or Kind for local testing)
- kubectl configured
- Docker (for building images)
- Go 1.21+ (for development)
- openssl (for certificate generation)

## 5-Minute Quick Start

### Option A: Local Testing with Kind

#### Step 1: Create a Kind Cluster

```bash
# Create a local Kubernetes cluster in Docker
kind create cluster --name bentocrd

# Verify it's running
kubectl cluster-info --context kind-bentocrd
```

#### Step 2: Create Namespace and Certificate

```bash
# Create namespace for the operator
kubectl create namespace bentocrd-system

# Create webhook certificate (required for validation webhook)
# ⚠️ IMPORTANT: Must include Subject Alternative Names (SANs) for modern Kubernetes
cat > /tmp/webhook-cert.conf << 'CONF'
[req]
default_bits = 2048
prompt = no
default_md = sha256
distinguished_name = req_distinguished_name
req_extensions = v3_req

[req_distinguished_name]
CN = bentocrd-webhook-service.bentocrd-system.svc

[v3_req]
subjectAltName = DNS:bentocrd-webhook-service.bentocrd-system.svc,DNS:bentocrd-webhook-service.bentocrd-system,DNS:bentocrd-webhook-service
CONF

openssl req -new -x509 -days 365 -keyout tls.key -out tls.crt \
  -nodes -config /tmp/webhook-cert.conf -extensions v3_req 2>/dev/null
rm /tmp/webhook-cert.conf

# Create the secret
kubectl create secret tls webhook-server-cert \
  --cert=tls.crt \
  --key=tls.key \
  -n bentocrd-system

# Clean up temp files
rm tls.key tls.crt
```

#### Step 3: Build and Load Image

```bash
# Build the controller image
make docker-build IMG=bentocrd:v0.1.0

# Load it into Kind cluster (so it doesn't try to pull from registry)
kind load docker-image bentocrd:v0.1.0 --name bentocrd

# Verify it's loaded
kind get images --name bentocrd | grep bentocrd
```

#### Step 4: Deploy the CRD

```bash
# Install the BentoPipeline CRD
kubectl apply -f config/crd/bases/bento.bentocrd.dev_bentopipelines.yaml

# Verify CRD installation
kubectl get crds | grep bentopipeline
```

#### Step 5: Deploy the Controller

```bash
# Deploy with Kustomize (sets up all RBAC, webhook, etc.)
kubectl apply -k config/default/ -n bentocrd-system

# ⚠️ IMPORTANT: Fix the image reference
# Default image in config/manager/manager.yaml is controller:latest (a placeholder)
# You must use bentocrd:v0.1.0 that you built and loaded
kubectl set image deployment/bentocrd-controller-manager \
  manager=bentocrd:v0.1.0 -n bentocrd-system

# Patch imagePullPolicy for local development
# (Otherwise it tries to pull from registry instead of using local image)
kubectl patch deployment bentocrd-controller-manager \
  -n bentocrd-system \
  -p '{"spec":{"template":{"spec":{"containers":[{"name":"manager","imagePullPolicy":"IfNotPresent"}]}}}}'

# Delete the old pod to force restart with the patches
kubectl delete pods -n bentocrd-system --all

# Wait for controller to be ready (should take ~30 seconds)
kubectl wait --for=condition=available --timeout=300s \
  deployment/bentocrd-controller-manager \
  -n bentocrd-system

# Verify controller is running
kubectl get pods -n bentocrd-system
# Should show: bentocrd-controller-manager-xxxx   1/1     Running
```

#### Step 6: Verify Controller Logs

```bash
# Check controller started successfully
kubectl logs -n bentocrd-system deployment/bentocrd-controller-manager --tail=20

# Should show:
# - "Starting EventSource" for BentoPipeline
# - "Starting Controller"
# - "Serving webhook server"
```

---

### Option B: Deploy to Production Kubernetes Cluster

#### Step 1: Create Namespace and Certificate

```bash
# Create namespace for the operator
kubectl create namespace bentocrd-system

# Option 1: Use cert-manager (recommended for production)
# See https://cert-manager.io/docs/installation/

# Option 2: Create self-signed certificate (quick testing)
# ⚠️ IMPORTANT: Must include Subject Alternative Names (SANs) for modern Kubernetes
cat > /tmp/webhook-cert.conf << 'CONF'
[req]
default_bits = 2048
prompt = no
default_md = sha256
distinguished_name = req_distinguished_name
req_extensions = v3_req

[req_distinguished_name]
CN = bentocrd-webhook-service.bentocrd-system.svc

[v3_req]
subjectAltName = DNS:bentocrd-webhook-service.bentocrd-system.svc,DNS:bentocrd-webhook-service.bentocrd-system,DNS:bentocrd-webhook-service
CONF

openssl req -new -x509 -days 365 -keyout tls.key -out tls.crt \
  -nodes -config /tmp/webhook-cert.conf -extensions v3_req
rm /tmp/webhook-cert.conf

kubectl create secret tls webhook-server-cert \
  --cert=tls.crt \
  --key=tls.key \
  -n bentocrd-system

rm tls.key tls.crt
```

#### Step 2: Build and Push Image

```bash
# Set your registry (Docker Hub, GCR, ECR, etc.)
export REGISTRY=docker.io
export USERNAME=your-username
export IMAGE=$REGISTRY/$USERNAME/bentocrd:v0.1.0

# Build and push
make docker-build docker-push IMG=$IMAGE

# Verify it's available
docker pull $IMAGE
```

#### Step 3: Deploy the CRD

```bash
# Install the BentoPipeline CRD
kubectl apply -f config/crd/bases/bento.bentocrd.dev_bentopipelines.yaml

# Verify CRD installation
kubectl get crds | grep bentopipeline
```

#### Step 4: Deploy the Controller

```bash
# Deploy with Kustomize (sets up all RBAC, webhook, etc.)
kubectl apply -k config/default/ -n bentocrd-system

# ⚠️ FIX IMAGE REFERENCE
# Default image in config/manager/manager.yaml is controller:latest (a placeholder)
# Update it to your registry image (the one you pushed in previous steps)
kubectl set image deployment/bentocrd-controller-manager \
  manager=<YOUR-REGISTRY>/bentocrd:v0.1.0 -n bentocrd-system

# Wait for controller to be ready
kubectl wait --for=condition=available --timeout=300s \
  deployment/bentocrd-controller-manager \
  -n bentocrd-system

# Verify controller is running
kubectl get pods -n bentocrd-system
```

**Example** (if you pushed to ghcr.io):
```bash
kubectl set image deployment/bentocrd-controller-manager \
  manager=ghcr.io/your-username/bentocrd:v0.1.0 -n bentocrd-system
```

---

## Create Your First Pipeline

### Step 1: Create a Simple File-Based Pipeline

```bash
# Create a simple test pipeline that reads and writes files
kubectl apply -f - <<EOF
apiVersion: bento.bentocrd.dev/v1beta1
kind: BentoPipeline
metadata:
  name: my-first-pipeline
  namespace: default
spec:
  image: jeffail/benthos:latest
  replicas: 1
  
  input:
    type: file
    config: |
      {
        "paths": ["/tmp/input.txt"]
      }
  
  output:
    type: file
    config: |
      {
        "path": "/tmp/output.txt"
      }
  
  pipeline:
    definition: |
      root = this
EOF

# Verify it was created
kubectl get bentopipelines
# Should show: my-first-pipeline

# Check status
kubectl describe bentopipeline my-first-pipeline

# View the generated Deployment
kubectl get deployments
kubectl get configmap my-first-pipeline-config -o yaml
```

### Step 2: Verify Everything is Working

```bash
# Check if the pod is running
kubectl get pods -l app=my-first-pipeline

# View pod logs
kubectl logs my-first-pipeline-<pod-hash>

# Watch status in real-time
kubectl get bentopipelines -w
```

### Step 3: Test Webhook Validation

Try creating an **invalid** pipeline to verify validation works:

```bash
# Create a pipeline WITHOUT a required field
kubectl apply -f - <<EOF
apiVersion: bento.bentocrd.dev/v1beta1
kind: BentoPipeline
metadata:
  name: invalid-pipeline
spec:
  replicas: 1
  input:
    type: file
    config: {}
  pipeline:
    definition: "root = this"
  # NOTE: Missing "output" field
EOF
```

**Expected result**: You should get an error like:
```
BentoPipeline "invalid-pipeline" is invalid:
spec.output: Required value
```

✅ **This means webhook validation is working!**

### Step 4: Test with Bloblang Transformation

```bash
# Create a pipeline with Bloblang transformation
kubectl apply -f - <<EOF
apiVersion: bento.bentocrd.dev/v1beta1
kind: BentoPipeline
metadata:
  name: transform-pipeline
spec:
  image: jeffail/benthos:latest
  replicas: 1
  
  input:
    type: file
    config: |
      {
        "paths": ["/tmp/input.jsonl"]
      }
  
  output:
    type: file
    config: |
      {
        "path": "/tmp/output.jsonl"
      }
  
  pipeline:
    definition: |
      root = {
        "original": this,
        "timestamp": now(),
        "id": this.id | error("missing id field")
      }
EOF
```

---

## Monitor Your Pipeline

```bash
# Get status of all pipelines
kubectl get bentopipelines

# Watch pipeline status in real-time
kubectl get bentopipelines -w

# Get detailed information
kubectl describe bentopipeline my-first-pipeline

# View ConfigMap with Bento configuration
kubectl get configmap my-first-pipeline-config -o yaml | grep -A 100 "bento.yaml"

# View pod logs
kubectl logs -l bentopipeline=my-first-pipeline -f

# Get metrics (if enabled)
kubectl patch bentopipeline my-first-pipeline -p '{"spec":{"metrics":true}}'
```

---

## Production Examples

### Example 1: Kafka to CSV

```yaml
apiVersion: bento.bentocrd.dev/v1beta1
kind: BentoPipeline
metadata:
  name: kafka-to-csv
spec:
  image: jeffail/benthos:latest
  replicas: 2
  
  input:
    type: kafka
    config: |
      {
        "addresses": ["kafka-broker:9092"],
        "topics": ["events"],
        "consumer_group": "bentocrd-kafka-csv"
      }
  
  output:
    type: file
    config: |
      {
        "path": "/data/events-${!timestamp_unix}.csv"
      }
  
  pipeline:
    definition: |
      root = {
        "timestamp": this.ts,
        "user_id": this.uid,
        "event_type": this.type,
        "data": this.payload | @base64
      }
```

### Example 2: GCP Pub/Sub with Credentials

```yaml
apiVersion: v1
kind: Secret
metadata:
  name: gcp-credentials
type: Opaque
stringData:
  key.json: |
    {
      "type": "service_account",
      "project_id": "my-project",
      "private_key_id": "...",
      "private_key": "...",
      "client_email": "..."
    }
---
apiVersion: bento.bentocrd.dev/v1beta1
kind: BentoPipeline
metadata:
  name: gcp-pubsub-processor
spec:
  image: jeffail/benthos:latest
  replicas: 2
  
  input:
    type: gcp_pubsub
    config: |
      {
        "project": "my-project",
        "subscription": "my-subscription"
      }
  
  output:
    type: http_client
    config: |
      {
        "url": "https://api.example.com/events",
        "verb": "POST"
      }
  
  pipeline:
    definition: |
      root = {
        "event_id": uuid_v4(),
        "timestamp": now(),
        "data": this,
        "processed": true
      }
```

---

## Cleanup

```bash
# Delete a pipeline
kubectl delete bentopipeline my-first-pipeline

# Delete all pipelines
kubectl delete bentopipelines --all

# Delete the entire operator (keeps cluster)
kubectl delete -k config/default/ -n bentocrd-system

# Delete the Kind cluster (if using local testing)
kind delete cluster --name bentocrd
```

---

## Common Errors & Solutions

### Error: `ImagePullBackOff` or `ErrImagePull`

**Cause**: Kubernetes can't find the docker image

**Solution**:
```bash
# For Kind clusters, load the image:
kind load docker-image bentocrd:v0.1.0 --name bentocrd

# Update imagePullPolicy to IfNotPresent for local images:
kubectl patch deployment bentocrd-controller-manager \
  -n bentocrd-system \
  -p '{"spec":{"template":{"spec":{"containers":[{"name":"manager","imagePullPolicy":"IfNotPresent"}]}}}}'

# Restart pods
kubectl delete pods -n bentocrd-system --all
```

### Error: `ContainerCreating` (stuck for long time)

**Cause**: Usually missing webhook certificate or volume mounts

**Solution**:
```bash
# Create webhook certificate with SANs (required for validation webhook):
cat > /tmp/webhook-cert.conf << 'CONF'
[req]
default_bits = 2048
prompt = no
default_md = sha256
distinguished_name = req_distinguished_name
req_extensions = v3_req

[req_distinguished_name]
CN = bentocrd-webhook-service.bentocrd-system.svc

[v3_req]
subjectAltName = DNS:bentocrd-webhook-service.bentocrd-system.svc,DNS:bentocrd-webhook-service.bentocrd-system,DNS:bentocrd-webhook-service
CONF

openssl req -new -x509 -days 365 -keyout tls.key -out tls.crt \
  -nodes -config /tmp/webhook-cert.conf -extensions v3_req 2>/dev/null

kubectl create secret tls webhook-server-cert \
  --cert=tls.crt --key=tls.key -n bentocrd-system

rm /tmp/webhook-cert.conf tls.key tls.crt

# Patch ValidatingWebhook with CA certificate:
CA_CERT=$(kubectl get secret webhook-server-cert -n bentocrd-system \
  -o jsonpath='{.data.tls\.crt}') && \
kubectl patch validatingwebhookconfigurations bentocrd-validating-webhook-configuration \
  --type='json' \
  -p="[{\"op\": \"add\", \"path\": \"/webhooks/0/clientConfig/caBundle\", \"value\":\"$CA_CERT\"}]"

# Restart pods
kubectl delete pods -n bentocrd-system --all
```

### Error: `BentoPipeline "xxx" is invalid: spec.input: Required value`

**Cause**: Missing required field in BentoPipeline spec

**Solution**: Ensure your BentoPipeline has all required fields:
- `spec.input.type` - Input connector type
- `spec.input.config` - Input configuration
- `spec.output.type` - Output connector type
- `spec.output.config` - Output configuration
- `spec.pipeline.definition` - Bloblang transformation

### Error: CRD not found / webhook not registering

**Cause**: Controller not running, or CRD not applied

**Solution**:
```bash
# Apply CRD
kubectl apply -f config/crd/bases/bento.bentocrd.dev_bentopipelines.yaml

# Check controller is running
kubectl get pods -n bentocrd-system

# Check webhook logs
kubectl logs -n bentocrd-system deployment/bentocrd-controller-manager | grep -i webhook
```

### Error: Webhook validation fails with `x509: certificate relies on legacy Common Name field` or `certificate signed by unknown authority`

**Cause**: Certificate doesn't have Subject Alternative Names (SANs), or CA bundle not in ValidatingWebhookConfiguration

**Solution**:
```bash
# Recreate certificate WITH SANs:
cat > /tmp/webhook-cert.conf << 'CONF'
[req]
default_bits = 2048
prompt = no
default_md = sha256
distinguished_name = req_distinguished_name
req_extensions = v3_req

[req_distinguished_name]
CN = bentocrd-webhook-service.bentocrd-system.svc

[v3_req]
subjectAltName = DNS:bentocrd-webhook-service.bentocrd-system.svc,DNS:bentocrd-webhook-service.bentocrd-system,DNS:bentocrd-webhook-service
CONF

openssl req -new -x509 -days 365 -keyout tls.key -out tls.crt \
  -nodes -config /tmp/webhook-cert.conf -extensions v3_req

# Update secret
kubectl delete secret webhook-server-cert -n bentocrd-system
kubectl create secret tls webhook-server-cert \
  --cert=tls.crt --key=tls.key -n bentocrd-system

# Add CA certificate to ValidatingWebhookConfiguration
CA_CERT=$(cat tls.crt | base64 | tr -d '\n') && \
kubectl patch validatingwebhookconfigurations bentocrd-validating-webhook-configuration \
  --type='json' \
  -p="[{\"op\": \"add\", \"path\": \"/webhooks/0/clientConfig/caBundle\", \"value\":\"$CA_CERT\"}]"

# Clean up
rm /tmp/webhook-cert.conf tls.key tls.crt

# Restart controller
kubectl delete pods -n bentocrd-system --all
```

**Verification**:
```bash
# Try creating a pipeline again
kubectl apply -f config/samples/bentopipeline-example.yaml
```

---

## Next Steps

1. **Read the [ARCHITECTURE.md](./ARCHITECTURE.md)** - Understand how the operator works
2. **Explore [FEATURES.md](./FEATURES.md)** - Learn about advanced capabilities
3. **Check [TESTING_GUIDE.md](./TESTING_GUIDE.md)** - Run comprehensive tests
4. **See [config/samples/](./config/samples/)** - More example pipelines

---

## Need Help?

- Check logs: `kubectl logs -n bentocrd-system deployment/bentocrd-controller-manager -f`
- Describe resources: `kubectl describe bentopipeline <name>`
- View events: `kubectl get events -n bentocrd-system`
- Review [README.md](./README.md) for API reference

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
