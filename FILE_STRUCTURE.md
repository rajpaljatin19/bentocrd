# BentoPipeline Operator - File Structure & Overview

## 📚 Documentation Files

### Quick Reference
| Document | Purpose | Read When |
|----------|---------|-----------|
| [README.md](./README.md) | Complete API reference, features, and usage guide | Getting started with the operator |
| [QUICKSTART.md](./QUICKSTART.md) | 5-minute quick start with practical examples | Want to try it immediately |
| [FEATURES.md](./FEATURES.md) | Detailed feature documentation and architecture diagrams | Understanding all capabilities |
| [ARCHITECTURE.md](./ARCHITECTURE.md) | Technical deep-dive into controller and webhook design | Extending or modifying the operator |
| [PROJECT_SUMMARY.md](./PROJECT_SUMMARY.md) | Executive summary of what was built | High-level overview |

## 🏗️ Core Implementation Files

### API Types
```
api/v1beta1/
├── bentopipeline_types.go          # CRD type definitions
│   ├── BentoPipeline               # Root resource
│   ├── BentoPipelineSpec           # Desired state (20+ fields)
│   ├── BentoPipelineStatus         # Observed state with conditions
│   ├── ConnectorConfig             # Input/output/buffer config
│   ├── BloblangPipeline            # Transformation engine config
│   ├── RollingUpdateConfig         # Deployment strategy
│   ├── EnvVar, EnvFromSource       # Environment variables
│   ├── ResourceRequirements        # CPU/memory specifications
│   └── Helper types                # SecretRef, etc.
│
├── groupversion_info.go            # API group/version metadata
│   └── SchemeBuilder registration
│
└── zz_generated.deepcopy.go       # Auto-generated deepcopy methods
```

### Controller
```
internal/controller/
├── bentopipeline_controller.go     # Main reconciliation logic
│   ├── BentoPipelineReconciler     # Controller struct
│   ├── Reconcile()                 # Main reconciliation loop
│   ├── SetupWithManager()          # Controller registration
│   ├── validateBentoPipeline()     # Configuration validation
│   ├── reconcileConfigMap()        # ConfigMap management
│   ├── reconcileDeployment()       # Deployment management
│   └── Helper functions            # Conversion utilities
│
├── bentopipeline_controller_test.go # Controller tests
│
└── suite_test.go                   # Test setup
```

### Webhook Validator
```
internal/webhook/v1beta1/
├── bentopipeline_webhook.go        # Validation webhook
│   ├── BentoPipelineCustomValidator # Validator struct
│   ├── ValidateCreate()            # Creation validation
│   ├── ValidateUpdate()            # Update validation
│   ├── ValidateDelete()            # Deletion validation
│   ├── validateBentoPipelineSpec() # Configuration validation
│   ├── validateBloblangSyntax()    # Bloblang checks
│   ├── checkBalancedBrackets()     # Bracket matching
│   ├── checkIncompleteExpressions() # Syntax checks
│   ├── isValidLogLevel()           # Enum validation
│   └── Helper functions
│
├── bentopipeline_webhook_test.go   # Webhook tests
│
└── webhook_suite_test.go           # Test setup
```

## 📦 Kubernetes Configuration Files

### CRD Definition
```
config/crd/bases/
└── bento.bentocrd.dev_bentopipelines.yaml
    # Generated CRD manifest containing:
    # - OpenAPI v3 schema with full validation rules
    # - Status subresource definition
    # - Scale subresource for HPA integration
    # - Custom printer columns
    # - Resource metadata
```

### RBAC Configuration
```
config/rbac/
├── service_account.yaml            # ServiceAccount for controller
├── role.yaml                       # ClusterRole with permissions
├── role_binding.yaml               # Role binding to service account
├── bentopipeline_admin_role.yaml   # Admin role for users
├── bentopipeline_editor_role.yaml  # Editor role for users
├── bentopipeline_viewer_role.yaml  # Viewer role for users
├── leader_election_role.yaml       # Leader election for HA
└── metrics_*.yaml                  # Metrics access roles
```

### Manager Deployment
```
config/manager/
├── manager.yaml                    # Controller deployment manifest
│   ├── Container: controller
│   ├── Environment: watch-namespace, pod-name
│   ├── Resource limits: 200m CPU, 100Mi memory
│   ├── Security: runAsNonRoot
│   ├── RBAC: ServiceAccount binding
│   └── Liveness/Readiness probes
│
└── kustomization.yaml              # Kustomization config
```

### Webhook Configuration
```
config/webhook/
├── service.yaml                    # Webhook service
├── kustomization.yaml              # Webhook kustomization
└── [cert-manager generates webhook TLS]
```

### Certificate Manager
```
config/certmanager/
├── issuer.yaml                     # Self-signed certificate issuer
├── certificate-webhook.yaml        # Webhook certificate
├── certificate-metrics.yaml        # Metrics certificate
└── kustomization.yaml
```

### Networking
```
config/network-policy/
├── allow-webhook-traffic.yaml      # Allow webhook access
├── allow-metrics-traffic.yaml      # Allow metrics scraping
└── kustomization.yaml
```

### Monitoring (Prometheus)
```
config/prometheus/
├── monitor.yaml                    # ServiceMonitor for controller metrics
├── monitor_tls_patch.yaml          # TLS configuration
└── kustomization.yaml
```

## 📋 Sample Manifests

```
config/samples/
├── bento_v1beta1_bentopipeline.yaml    # Basic example (scaffold)
├── kafka-to-csv-pipeline.yaml          # Production example
│   ├─ Kafka input with authentication
│   ├─ CSV/file output
│   ├─ Bloblang transformations
│   ├─ 2 replicas with rolling updates
│   └─ Resource limits and monitoring
│
├── gcp-to-http-pipeline.yaml           # GCP Pub/Sub example
│   ├─ GCP Pub/Sub input with secrets
│   ├─ HTTP output with retry logic
│   ├─ Data transformation pipeline
│   ├─ Warning log level
│   └─ Affinity rules for HA
│
└── rbac.yaml                           # RBAC resources for pipelines
    ├─ ServiceAccount: bentocrd-pipeline
    ├─ Role: ConfigMap and Secret access
    └─ RoleBinding
```

## 🔧 Build & Configuration Files

### Root Level
```
./
├── Makefile                        # Build and deployment targets
│   ├─ make docker-build            # Build controller image
│   ├─ make docker-push             # Push to registry
│   ├─ make deploy                  # Deploy to cluster
│   ├─ make manifests               # Generate CRD YAML
│   ├─ make test                    # Run tests
│   └─ make run                     # Run controller locally
│
├── go.mod                          # Go dependencies
├── go.sum                          # Dependency checksums
├── Dockerfile                      # Multi-stage build
├── PROJECT                         # Kubebuilder project config
│
├── hack/
│   └── boilerplate.go.txt         # License header for generated files
│
└── main.go                         # Controller entry point
    ├─ Parse flags
    ├─ Setup logging
    ├─ Create manager
    ├─ Register controller
    ├─ Register webhook
    └─ Start reconciliation loop
```

### Kustomization
```
config/default/
├── kustomization.yaml              # Main kustomization
│   ├─ Base: config/manager
│   ├─ Namespace: bentocrd-system
│   ├─ Common labels
│   ├─ RBAC patches
│   ├─ Manager patches (metrics, webhook)
│   └─ ConfigMap for webhook certificates
│
├── manager_metrics_patch.yaml      # Metrics patching
├── manager_webhook_patch.yaml      # Webhook patching
├── cert_metrics_manager_patch.yaml # Certificate patching
└── metrics_service.yaml            # Metrics service
```

## 📊 Generate Files (Kubebuilder Generated)

```
api/v1beta1/
└── zz_generated.deepcopy.go       # DeepCopy, DeepCopyInto, DeepCopyObject
                                    # Auto-generated: DO NOT EDIT

config/crd/bases/
└── bento.bentocrd.dev_bentopipelines.yaml  # Full CRD manifest
                                            # Auto-generated from type markers

config/rbac/
├── role.yaml                       # Full RBAC rules
├── role_binding.yaml               # Role binding
└── [other RBAC files]             # Auto-generated from +kubebuilder markers
```

## 🧪 Test Files

```
internal/controller/
├── bentopipeline_controller_test.go
│   └─ Tests for reconciliation logic
│
└── suite_test.go
    └─ Test environment setup

internal/webhook/v1beta1/
├── bentopipeline_webhook_test.go
│   └─ Tests for validation logic
│
└── webhook_suite_test.go
    └─ Webhook test setup

config/
└── samples/*.yaml                  # Example manifests for testing
```

## 📝 Documentation Files

```
./
├── README.md                       # 📖 Comprehensive guide
│   ├─ Overview and features
│   ├─ Installation instructions
│   ├─ Usage examples
│   ├─ API reference
│   ├─ Validation details
│   ├─ Best practices
│   ├─ Troubleshooting
│   └─ Development info
│
├── QUICKSTART.md                   # ⚡ Get started in 5 minutes
│   ├─ Prerequisites
│   ├─ Quick deployment
│   ├─ First pipeline creation
│   ├─ Monitoring setup
│   └─ Common examples
│
├── FEATURES.md                     # ✨ Feature documentation
│   ├─ Core features (1-10)
│   ├─ Architecture overview
│   ├─ Advanced scenarios
│   │  ├─ Blue-green deployments
│   │  ├─ Canary releases
│   │  ├─ Multi-tenancy
│   │  └─ GitOps integration
│   ├─ Testing strategies
│   ├─ Performance characteristics
│   └─ Future enhancements
│
├── ARCHITECTURE.md                 # 🏗️  Technical deep-dive
│   ├─ System design
│   ├─ Component details
│   ├─ Control flows (creation, update, deletion)
│   ├─ Data flows
│   ├─ Scalability
│   ├─ Observer pattern
│   ├─ Failure handling
│   ├─ Monitoring
│   ├─ Concurrency
│   └─ Security
│
└── PROJECT_SUMMARY.md              # 📋 What was built
    ├─ Summary of implementation
    ├─ Project structure
    ├─ Implementation details
    ├─ Usage guide
    ├─ Examples
    ├─ Troubleshooting
    ├─ Testing
    ├─ Production checklist
    └─ Success confirmation
```

## 🗂️ Directory Structure Summary

```
bentocrd/
│
├── 📚 Documentation (4 files)
│   ├── README.md
│   ├── QUICKSTART.md
│   ├── FEATURES.md
│   ├── ARCHITECTURE.md
│   └── PROJECT_SUMMARY.md
│
├── 🎯 Source Code (3 dirs)
│   ├── api/v1beta1/
│   │   ├── bentopipeline_types.go (400+ lines)
│   │   ├── groupversion_info.go
│   │   └── zz_generated.deepcopy.go (auto)
│   │
│   ├── internal/controller/
│   │   ├── bentopipeline_controller.go (300+ lines)
│   │   ├── bentopipeline_controller_test.go
│   │   └── suite_test.go
│   │
│   └── internal/webhook/v1beta1/
│       ├── bentopipeline_webhook.go (200+ lines)
│       ├── bentopipeline_webhook_test.go
│       └── webhook_suite_test.go
│
├── 📦 Kubernetes Configuration (8 dirs)
│   ├── config/crd/bases/
│   │   └── bento.bentocrd.dev_bentopipelines.yaml (auto)
│   │
│   ├── config/rbac/
│   │   ├── service_account.yaml
│   │   ├── role.yaml
│   │   ├── role_binding.yaml
│   │   └── [viewer, editor, admin, metrics, leader-election]
│   │
│   ├── config/manager/
│   │   └── manager.yaml
│   │
│   ├── config/webhook/
│   │   └── service.yaml
│   │
│   ├── config/certmanager/
│   │   ├── issuer.yaml
│   │   └── certificate-*.yaml
│   │
│   ├── config/network-policy/
│   │   ├── allow-webhook-traffic.yaml
│   │   └── allow-metrics-traffic.yaml
│   │
│   ├── config/prometheus/
│   │   ├── monitor.yaml
│   │   └── monitor_tls_patch.yaml
│   │
│   ├── config/default/
│   │   └── kustomization.yaml (main)
│   │
│   └── config/samples/
│       ├── kafka-to-csv-pipeline.yaml
│       ├── gcp-to-http-pipeline.yaml
│       ├── rbac.yaml
│       └── bento_v1beta1_bentopipeline.yaml
│
├── 🔧 Build Files (5 files)
│   ├── Makefile (build, test, deploy commands)
│   ├── Dockerfile (multi-stage controller image)
│   ├── main.go (entry point)
│   ├── go.mod (dependencies)
│   ├── go.sum (checksums)
│   └── PROJECT (Kubebuilder metadata)
│
└── 🛠️ Utility Files
    └── hack/boilerplate.go.txt (license header)
```

## 📊 File Statistics

| Category | Files | LOC | Type |
|----------|-------|-----|------|
| Documentation | 5 | 2000+ | Markdown |
| API Types | 1 | 400+ | Go |
| Controller | 1 | 300+ | Go |
| Webhook | 1 | 200+ | Go |
| Tests | 4 | 200+ | Go |
| YAML Config | 50+ | 2000+ | K8s/YAML |
| Examples | 4 | 300+ | YAML |
| Build | 5 | 200+ | Various |
| **Total** | **70+** | **5000+** | - |

## Key Achievements

### ✅ CRD (Custom Resource Definition)
- Comprehensive API with 20+ fields
- OpenAPI v3 validation schema
- Status subresource for monitoring
- Scale subresource for HPA
- Custom printer columns

### ✅ Controller
- Full reconciliation loop
- ConfigMap management
- Deployment management
- Status tracking
- Rolling update support

### ✅ Webhook Validation
- Required field validation
- Bloblang syntax checking
- Connector configuration validation
- Constraint verification

### ✅ Documentation
- Comprehensive README
- Quick start guide
- Feature documentation
- Technical architecture guide
- Project summary

### ✅ Examples
- Kafka to CSV pipeline
- GCP Pub/Sub to HTTP
- RBAC configuration
- Multiple deployment patterns

### ✅ Production Ready
- RBAC configuration
- Certificate management
- Metrics/monitoring setup
- Network policies
- Health checks
- Proper error handling

## Next Steps

1. **Deploy**: Follow [QUICKSTART.md](./QUICKSTART.md)
2. **Customize**: Extend types in `api/v1beta1/bentopipeline_types.go`
3. **Test**: Run `make test`
4. **Build**: Run `make docker-build docker-push`
5. **Deploy**: Run `make deploy`

## Quick File References

| Want to... | Edit this file |
|-----------|-----------------|
| Add new fields to BentoPipeline | `api/v1beta1/bentopipeline_types.go` |
| Modify reconciliation logic | `internal/controller/bentopipeline_controller.go` |
| Change validation rules | `internal/webhook/v1beta1/bentopipeline_webhook.go` |
| Update example manifests | `config/samples/*.yaml` |
| Adjust resource limits | `config/manager/manager.yaml` |
| Change RBAC permissions | `config/rbac/*.yaml` |
| Modify deployment strategy | Update `RollingUpdateConfig` type |
| Add metrics collection | `spec.metrics: true` in examples |

---

**Status**: Production-ready Kubernetes Operator for Bento ✅
