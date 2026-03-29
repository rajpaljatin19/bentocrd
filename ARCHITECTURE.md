# BentoPipeline Operator - Technical Architecture

## System Design

### High-Level Architecture

```
┌─────────────────────────────────────────────────────────────────┐
│                    Kubernetes Cluster                           │
├─────────────────────────────────────────────────────────────────┤
│                                                                 │
│  ┌──────────────────────────────────────────────────────────┐  │
│  │           Kubernetes API Server                          │  │
│  │  ┌────────────────────────────────────────────────────┐  │  │
│  │  │  CRD: BentoPipeline (v1beta1)                      │  │  │
│  │  │  - spec: Pipeline configuration                    │  │  │
│  │  │  - status: Real-time state tracking                │  │  │
│  │  └────────────────────────────────────────────────────┘  │  │
│  │                                                          │  │
│  │  Resources Created:                                      │  │
│  │  - Deployment: Bento pod replicas                       │  │
│  │  - ConfigMap: Pipeline configuration                    │  │
│  │  - ServiceAccount: RBAC enforcement                     │  │
│  │  - Secret: Sensitive credentials (references only)      │  │
│  └──────────────────────────────────────────────────────────┘  │
│                                                                 │
│  ┌──────────────────────────────────────────────────────────┐  │
│  │        Bentocrd Controller Manager (Namespace)           │  │
│  ├──────────────────────────────────────────────────────────┤  │
│  │                                                          │  │
│  │  ┌─────────────────────────────────────────────────┐   │  │
│  │  │  Reconciliation Loop (BentoPipelineReconciler)  │   │  │
│  │  │  - Watch: BentoPipeline, Deployment, ConfigMap  │   │  │
│  │  │  - Reconcile: Desired ↔ Actual state            │   │  │
│  │  │  - Action: Create/Update/Delete resources       │   │  │
│  │  │  - Status: Update BentoPipeline.status          │   │  │
│  │  └─────────────────────────────────────────────────┘   │  │
│  │                                                          │  │
│  │  ┌─────────────────────────────────────────────────┐   │  │
│  │  │  Validating Webhook (BentoPipelineValidator)   │   │  │
│  │  │  - ValidateCreate: Check on creation            │   │  │
│  │  │  - ValidateUpdate: Check on modification        │   │  │
│  │  │  - ValidateDelete: Allow cleanup                │   │  │
│  │  └─────────────────────────────────────────────────┘   │  │
│  │                                                          │  │
│  │  ┌─────────────────────────────────────────────────┐   │  │
│  │  │  Controller Runtime Components                  │   │  │
│  │  │  - EventRecorder: Log events to Kubernetes      │   │  │
│  │  │  - Client: Kubernetes API client                │   │  │
│  │  │  - Scheme: Type registration                    │   │  │
│  │  │  - Logger: Structured logging                   │   │  │
│  │  └─────────────────────────────────────────────────┘   │  │
│  │                                                          │  │
│  └──────────────────────────────────────────────────────────┘  │
│                                                                 │
│  ┌──────────────────────────────────────────────────────────┐  │
│  │  Bento Pipeline Pods (Deployment)                        │  │
│  │  ┌─────────────┬─────────────┬─────────────┐            │  │
│  │  │  Pod 1      │  Pod 2      │  Pod 3      │            │  │
│  │  │  Benthos    │  Benthos    │  Benthos    │            │  │
│  │  │  Processing │  Processing │  Processing │            │  │
│  │  │  (Running)  │  (Running)  │  (Running)  │            │  │
│  │  └─────────────┴─────────────┴─────────────┘            │  │
│  │                                                          │  │
│  │  Volume: ConfigMap mount for pipeline config            │  │
│  │  Env: Secrets, ConfigMaps as environment vars           │  │
│  └──────────────────────────────────────────────────────────┘  │
│                                                                 │
└─────────────────────────────────────────────────────────────────┘
```

## Component Details

### 1. API Types (`api/v1beta1/bentopipeline_types.go`)

#### BentoPipeline CRD Structure

```go
// Root resource
type BentoPipeline struct {
    metav1.TypeMeta    // apiVersion, kind
    metav1.ObjectMeta  // name, namespace, labels, annotations, etc.
    Spec               // Desired state
    Status             // Observed state
}

// Desired state definition
type BentoPipelineSpec struct {
    Image              // Container image selection
    Replicas           // Horizontal scaling
    Input              // Data source configuration
    Output             // Data sink configuration
    Pipeline           // Transformation logic (Bloblang)
    Buffer             // Optional buffering
    Resources          // CPU/memory constraints
    RollingUpdate      // Deployment strategy
    Env                // Environment variables
    ServiceAccount     // RBAC
    Affinity           // Pod scheduling
    NodeSelector       // Node selection
    Tolerations        // Taint tolerance
    Metrics            // Prometheus metrics
    LogLevel           // Logging level
    SecurityContext    // Pod security
}

// Observed state
type BentoPipelineStatus struct {
    Conditions         // Standard Kubernetes conditions
    Phase              // Current operational phase
    ReadyReplicas      // Healthy pod count
    UpdatedReplicas    // Updated pod count
    AvailableReplicas  // Available pod count
    LastUpdateTime     // Timestamp tracking
    ValidationErrors   // Configuration errors
}
```

#### Nested Types

```go
// Connector definition (input/output/buffer)
type ConnectorConfig struct {
    Type       string                  // e.g., "kafka", "gcp_pubsub"
    Config     runtime.RawExtension    // Dynamic JSON config
    SecretRef  *SecretRef              // Secret reference
}

// Bloblang pipeline
type BloblangPipeline struct {
    Definition string              // Bloblang mapping expression
    Tests      []BloblangTest      // Unit tests (future)
}

// Deployment strategy
type RollingUpdateConfig struct {
    MaxSurge       *int32          // Pods above desired count
    MaxUnavailable *int32          // Pods below desired count
}

// Kubernetes-native types used
// - resource.Quantity: CPU, memory
// - metav1.Condition: Status conditions
// - corev1.PodSpec: Pod configuration
```

### 2. Controller (`internal/controller/bentopipeline_controller.go`)

#### Reconciliation Logic Flow

```
Reconcile() called
    ├─ Get BentoPipeline resource
    │  └─ If not found: clean exit
    │
    ├─ Check DeletionTimestamp (finalizer pattern)
    │  ├─ If nil: proceed
    │  └─ If set: clean up and remove finalizer
    │
    ├─ Add finalizer if missing
    │  └─ Update BentoPipeline
    │
    ├─ Validate configuration
    │  ├─ Check required fields (input, output, pipeline)
    │  ├─ Update ConfigurationValid condition
    │  └─ If invalid: return error
    │
    ├─ Reconcile ConfigMap
    │  ├─ Build Bento configuration JSON
    │  ├─ Create if missing
    │  └─ Update if changed
    │
    ├─ Reconcile Deployment
    │  ├─ Build DeploymentSpec:
    │  │  ├─ Pod template with Bento image
    │  │  ├─ Volumes (ConfigMap mount)
    │  │  ├─ Environment variables
    │  │  ├─ Resource limits
    │  │  └─ Affinity/toleration rules
    │  │
    │  ├─ Create if missing
    │  └─ Update if changed
    │      └─ Triggers rolling update
    │
    ├─ Parse Deployment status
    │  ├─ ReadyReplicas
    │  ├─ UpdatedReplicas
    │  ├─ AvailableReplicas
    │  └─ Determine Phase:
    │      ├─ "Pending": no replicas scheduled
    │      ├─ "Progressing": rolling update in progress
    │      └─ "Running": ready == desired replicas
    │
    ├─ Update BentoPipeline conditions:
    │  ├─ ConfigurationValid: ✓ or ✗
    │  ├─ Available: ready replicas == desired
    │  └─ Progressing: update in progress
    │
    ├─ Update BentoPipeline status
    │  └─ Status().Update(ctx, bentoPipeline)
    │
    └─ Return Result{}, nil (success)
       └─ Controller will re-queue after default interval
```

#### Key Methods

```go
// Main reconciliation entry point
func (r *BentoPipelineReconciler) Reconcile(
    ctx context.Context,
    req ctrl.Request,
) (ctrl.Result, error)

// Configuration validation
func (r *BentoPipelineReconciler) validateBentoPipeline(
    bp *bentov1beta1.BentoPipeline,
) error

// ConfigMap management
func (r *BentoPipelineReconciler) reconcileConfigMap(
    ctx context.Context,
    bp *bentov1beta1.BentoPipeline,
) error

// Deployment management  
func (r *BentoPipelineReconciler) reconcileDeployment(
    ctx context.Context,
    bp *bentov1beta1.BentoPipeline,
) error

// Helper functions
func (r *BentoPipelineReconciler) rawExtensionToMap(
    ext runtime.RawExtension,
) map[string]interface{}
```

#### Configuration Generation

```go
// Builds Bento YAML configuration
bentoConfig := map[string]interface{}{
    "version": "3",
    "input": map[string]interface{}{
        connectorType: connectorConfig,
    },
    "output": map[string]interface{}{
        connectorType: connectorConfig,
    },
    "pipeline": map[string]interface{}{
        "processors": []map[string]interface{}{
            {
                "bloblang": bloblangDefinition,
            },
        },
    },
}
```

#### Deployment Management

```go
// Creates Kubernetes Deployment with:
deployment := &appsv1.Deployment{
    Spec: DeploymentSpec{
        Replicas: *replicas,
        Selector: matchLabels,  // "bentopipeline": pipelineName
        Template: PodTemplate{
            Spec: PodSpec{
                Containers: []Container{
                    {
                        Image:            image,
                        VolumeMounts:     []VolumeMount{configMapMount},
                        Env:              envVars,
                        Resources:        resourceLimits,
                    },
                },
                Volumes: []Volume{configMapVolume},
                Affinity: affinityRules,
            },
        },
        Strategy: RollingUpdateDeploymentStrategy{
            MaxSurge:       maxSurge,
            MaxUnavailable: maxUnavailable,
        },
    },
}
```

### 3. Webhook Validator (`internal/webhook/v1beta1/bentopipeline_webhook.go`)

#### Validation Hooks

```go
// Called on resource creation
func (v *BentoPipelineCustomValidator) ValidateCreate(
    ctx context.Context,
    obj *bentov1beta1.BentoPipeline,
) (admission.Warnings, error)

// Called on resource update
func (v *BentoPipelineCustomValidator) ValidateUpdate(
    ctx context.Context,
    oldObj, newObj *bentov1beta1.BentoPipeline,
) (admission.Warnings, error)

// Called on resource deletion
func (v *BentoPipelineCustomValidator) ValidateDelete(
    ctx context.Context,
    obj *bentov1beta1.BentoPipeline,
) (admission.Warnings, error)
```

#### Validation Flow

```
Webhook Validation
    ├─ Check required fields
    │  ├─ input.type != ""
    │  ├─ output.type != ""
    │  └─ pipeline.definition != ""
    │
    ├─ Validate Bloblang syntax
    │  ├─ checkBalancedBrackets()
    │  │  └─ Stack-based bracket matching
    │  └─ checkIncompleteExpressions()
    │      └─ Detect operators at line ends
    │
    ├─ Validate connector configs
    │  ├─ Parse JSON for config field
    │  └─ Check against known connector types
    │
    ├─ Validate constraints
    │  ├─ replicas >= 1
    │  ├─ logLevel in {debug, info, warn, error, fatal}
    │  └─ resources.limits >= resources.requests
    │
    └─ Return error if any validation fails
       └─ Error blocks API persistence
```

#### Validation Helpers

```go
// Core validation function
func validateBentoPipelineSpec(
    spec BentoPipelineSpec,
    fldPath *field.Path,
) field.ErrorList

// Syntax validation
func validateBloblangSyntax(definition string) error
func checkBalancedBrackets(s string) error
func checkIncompleteExpressions(definition string) error
func validateConnectorConfig(config ConnectorConfig, ...) field.ErrorList

// Constraint validation
func isValidLogLevel(level string) bool
```

### 4. Webhook Registration

```yaml
# Generated webhook configuration
kind: ValidatingWebhookConfiguration
metadata:
  name: bentopipeline-vbentopipeline-v1beta1.kb.io
webhooks:
  - name: vbentopipeline-v1beta1.kb.io
    admissionReviewVersions: ["v1"]
    clientConfig:
      service:
        name: bentocrd-webhook-service
        namespace: bentocrd-system
        path: "/validate-bento-bentocrd-dev-v1beta1-bentopipeline"
      caBundle: <base64-encoded-ca>
    failurePolicy: Fail
    rules:
      - operations: ["CREATE", "UPDATE"]
        apiGroups: ["bento.bentocrd.dev"]
        apiVersions: ["v1beta1"]
        resources: ["bentopipelines"]
    sideEffects: None
```

## Control Flow

### Resource Creation Flow

```
User runs: kubectl apply -f bentopipeline.yaml
    │
    ├─ Kubernetes API Server receives request
    │
    ├─ Validation Webhook called
    │  ├─ Check required fields ✓
    │  ├─ Validate Bloblang syntax ✓
    │  ├─ Validate connector configs ✓
    │  └─ If any fails: reject with error
    │     Otherwise: allow creation
    │
    ├─ Resource persisted to etcd
    │  └─ BentoPipeline object created
    │
    └─ Controller Manager notified of creation
        │
        ├─ Reconcile() invoked
        │  ├─ Validate BentoPipeline
        │  ├─ Create ConfigMap with pipeline config
        │  ├─ Create Deployment for Bento pods
        │  ├─ Update status:
        │  │  ├─ Conditions: [ConfigurationValid=True]
        │  │  ├─ Phase: Pending → Progressing → Running
        │  │  └─ Ready/Available replicas
        │  │
        │  └─ Re-queue for monitoring
        │
        └─ Kubernetes Scheduler places pods
            │
            └─ Kubelet starts Bento containers
                │
                ├─ Mount ConfigMap with pipeline config
                ├─ Set environment variables
                ├─ Apply resource limits
                ├─ Enforce affinity rules
                │
                └─ Bento process starts
                    ├─ Load pipeline config
                    ├─ Connect to input (e.g., Kafka)
                    ├─ Apply transformations (Bloblang)
                    └─ Send to output (e.g., HTTP, Pub/Sub)
```

### Resource Update Flow

```
User runs: kubectl patch bp pipeline -p '{"spec":{"replicas":5}}'
    │
    ├─ Kubernetes API Server receives request
    │
    ├─ Validation Webhook called
    │
    ├─ Resource updated in etcd
    │  └─ BentoPipeline.spec.replicas = 5
    │
    └─ Controller Manager notified
        │
        ├─ Reconcile() invoked
        │  ├─ Check BentoPipeline spec
        │  ├─ Fetch Deployment
        │  ├─ Compare:
        │  │  └─ Deployment.spec.replicas: 3 → 5
        │  │
        │  ├─ Update Deployment
        │  │  └─ Triggers rolling update
        │  │
        │  ├─ Kubernetes scales:
        │  │  └─ Create 2 new pods
        │  │
        │  ├─ Update status:
        │  │  ├─ Phase: Progressing
        │  │  ├─ Ready: 3, Updated: 5
        │  │  └─ Condition: Progressing=True
        │  │
        │  └─ Re-queue for next check
        │
        └─ Eventually when all ready:
            ├─ Update status:
            │  ├─ Phase: Running
            │  ├─ Ready: 5, Updated: 5
            │  └─ Condition: Available=True
            │
            └─ Reconciliation complete
```

## Data Flow

### Configuration to Pod

```
BentoPipeline CRD (User Input)
    │
    ├─ Connectors (input, output, buffer)
    │  └─ config: runtime.RawExtension (JSON)
    │
    ├─ Pipeline
    │  └─ definition: Bloblang expression
    │
    ├─ Pod Configuration
    │  ├─ replicas: Horizontal scaling
    │  ├─ resources: CPU/memory limits
    │  ├─ env: Environment variables
    │  └─ affinity: Scheduling rules
    │
    └─ Controller reconciliation
         │
         ├─ Build Bento configuration JSON
         │  └─ Contains: input, output, pipeline, buffer settings
         │
         ├─ Create ConfigMap
         │  └─ Mounts configuration to /etc/bentocrd/bento.yaml
         │
         ├─ Create Deployment
         │  ├─ Container image: jeffail/benthos (default)
         │  ├─ Volume mounts: ConfigMap
         │  ├─ Environment variables
         │  │  ├─ BENTHOS_CONFIG_PATH=/etc/bentocrd/bento.yaml
         │  │  ├─ Custom env vars from spec.env
         │  │  └─ Env vars from ConfigMaps/Secrets
         │  │
         │  ├─ Resource limits
         │  ├─ Affinity rules
         │  └─ Security context
         │
         └─ Pod startup
              │
              ├─ EntryPoint: benthos -c ${BENTHOS_CONFIG_PATH}
              │
              ├─ Load configuration
              │  └─ Parse YAML from mounted ConfigMap
              │
              ├─ Initialize connectors
              │  ├─ Input: Connect to source
              │  ├─ Output: Connect to sink
              │  └─ Buffer: Create in-memory store
              │
              ├─ Start pipeline
              │  └─ Apply Bloblang transformations
              │
              ├─ Expose metrics
              │  └─ Port 4195: Prometheus endpoint
              │
              └─ Process data
                   ├─ Read from input
                   ├─ Transform via Bloblang
                   └─ Write to output
```

## Scalability & Performance

### Horizontal Scaling

```
Desired State          Actual State              Action
replicas: 1            running: 1 pod
                       │
User updates:          ├─ Reconciliation detects change
replicas: 3            │
                       ├─ Update Deployment.spec.replicas
                       │
                       ├─ Kubernetes scheduler:
                       │  ├─ Pod 2: Pending
                       │  └─ Pod 3: Pending
                       │
                       ├─ Status: Phase=Progressing
                       │  ready: 1, updated: 3
                       │
                       └─ Eventually:
                           ready: 3, updated: 3
                           Phase: Running
```

### Rolling Updates

```
Initial State:         RollingUpdate Config:
replicas: 3            maxSurge: 1
                       maxUnavailable: 0

Step 1 (Update image version):
  ├─ Create 1 new pod (replicas: 4 total, maxSurge allows 4)
  ├─ Wait for new pod to be ready
  └─ Status: ready: 4, updated: 4

Step 2:
  ├─ Terminate 1 old pod (replicas: 3)
  ├─ Status: ready: 3, updated: 3
  └─ Continue cycle for remaining pods

Result:
  └─ All pods running with new image
     No downtime (maxUnavailable: 0)
     Graceful 1-pod-at-a-time update
```

## Observer Pattern

```
Resource Changes
    │
    ├─ Watch: Deployment changes
    │  └─ Pod Ready → Status Update
    │
    ├─ Watch: ConfigMap changes
    │  └─ Config Update → Deployment Patch
    │
    └─ Watch: BentoPipeline changes
       ├─ Spec Update → Reconciliation
       └─ Generation Increment → Status Update
```

## Failure Handling

### Reconciliation Retry

```
Reconcile() returns error
    │
    ├─ Error logged
    ├─ Resource re-queued after backoff
    │  ├─ Initial: 1 second
    │  ├─ Linear increase: +1 second
    │  └─ Max: Default controller backoff
    │
    └─ Next reconciliation attempt
```

### Graceful Deletion

```
kubectl delete bp pipeline-name
    │
    ├─ Set BentoPipeline.DeletionTimestamp
    │
    ├─ Controller sees deletion in progress
    │  ├─ Check DeletionTimestamp
    │  ├─ Run cleanup
    │  └─ Remove finalizer
    │
    ├─ No finalizer remains
    │
    └─ Kubernetes deletes resource
       └─ Dependent resources (Deployment, ConfigMap)
          removed by owner reference cascade delete
```

## Monitoring & Observability

### Status Conditions

```
conditions:
  - type: ConfigurationValid
    status: "True"
    observedGeneration: 3
    reason: Valid
    message: "Configuration is valid"
    
  - type: Available
    status: "True"
    observedGeneration: 3
    reason: DeploymentReady
    message: "All replicas are ready"
    
  - type: Progressing
    status: "False"
    observedGeneration: 3
    reason: NewReplicaSetAvailable
    message: "Deployment update completed"
```

### Metrics Monitoring

```
When metrics: true:

Bento exposes:
  - benthos_input_received: Messages from input
  - benthos_output_sent: Messages to output
  - benthos_process_latency_ns: Pipeline latency
  - benthos_process_errors_total: Error count
  - benthos_system_*: System metrics

Prometheus scrape:
  - endpoint: pod-ip:4195/metrics
  - interval: 15s (default)
```

## Threading & Concurrency

### Controller Runtime Concurrency

```
Manager spawns:
  ├─ Controller workqueue (workers)
  │  ├─ Default: 1 worker
  │  └─ Can be configured: WithMaxConcurrentReconciles()
  │
  ├─ Webhook server
  │  ├─ HTTPS listener
  │  └─ Concurrent request handling
  │
  ├─ Leader election (multi-instance)
  │  └─ Only one instance reconciles at a time
  │
  └─ Metrics server (optional)
     └─ Exposes operator metrics
```

### Client-Go Informer Caching

```
Kubernetes API Server
    │
    └─ Informer Cache
       ├─ Watches: BentoPipeline resources
       ├─ Watches: Deployment resources
       ├─ Watches: ConfigMap resources
       │
       └─ Local store (in-memory)
          ├─ Reduce API calls
          ├─ Improve latency
          └─ Enable offline operation (during API outage)
```

## Security Considerations

### RBAC

```yaml
Role:
  rules:
    - apiGroups: ["bento.bentocrd.dev"]
      resources: ["bentopipelines"]
      verbs: ["get", "list", "watch", "create", "update", "patch", "delete"]
    
    - apiGroups: ["apps"]
      resources: ["deployments"]
      verbs: ["get", "list", "watch", "create", "update", "patch", "delete"]
    
    - apiGroups: [""]
      resources: ["configmaps"]
      verbs: ["get", "list", "watch", "create", "update", "patch", "delete"]
    
    - apiGroups: [""]
      resources: ["secrets"]
      verbs: ["get", "list"]  # Read-only for secrets
```

### Secret Management

```
Sensitive Data Handling:
  ├─ Secrets referenced, not embedded
  │  └─ SecretRef: {name: "kafka-creds", keys: {password: "pwd"}}
  │
  ├─ Secrets mounted as volume or env
  │  └─ Bento container accesses at runtime
  │
  └─ No secrets in:
     ├─ BentoPipeline resource
     ├─ ConfigMap
     └─ Pod logs
```

This architecture enables a production-grade Kubernetes Operator for Bento pipelines with automatic deployment, scaling, and lifecycle management.
