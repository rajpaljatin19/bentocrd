# 🧪 Complete Testing Guide - Step by Step

Welcome! This guide will walk you through testing the Bento Kubernetes CRD yourself, step by step with detailed explanations.

---

## Part 1: Understanding What We Built

### Quick Overview
You have built a **Kubernetes Operator** - a piece of software that:
1. **Defines** a new Kubernetes resource called `BentoPipeline`
2. **Watches** for BentoPipeline resources being created
3. **Automatically** creates Kubernetes Deployments and ConfigMaps to run Bento
4. **Validates** the configuration before it's saved

Let's verify this is all in place before we test.

---

## Part 2: Verify Project Files

### Step 2.1: Check the project structure
```bash
cd /Users/jatinrajpal/workspace/bentocrd
ls -la
```

You should see:
```
api/                    # Your custom resource definitions (CRD)
cmd/                    # Entry point for the controller
internal/              
  - controller/         # Controller reconciliation logic
  - webhook/           # Webhook validation logic
config/                # Kubernetes configuration files
  - crd/               # Generated CRD manifests
  - manager/           # Controller deployment config
  - rbac/              # Permissions and access control
  - samples/           # Example pipelines
test/                  # End-to-end tests
Dockerfile             # Container image definition
Makefile               # Build automation
README.md              # Documentation
go.mod, go.sum         # Go dependencies
```

**What it means**: Each folder has a specific purpose in building and deploying your operator.

---

## Part 3: Understanding the Tests

### Step 3.1: Explore the test files

The tests are located in two places:

**1. Unit Tests** (Test specific components in isolation)
```bash
# Controller tests - test the main reconciliation logic
cat internal/controller/bentopipeline_controller_test.go | head -80

# Webhook tests - test validation rules
cat internal/webhook/v1beta1/bentopipeline_webhook_test.go | head -80
```

**What to look for**:
- `Describe` blocks describe what's being tested
- `It` blocks contain the actual test cases
- Tests create resources and verify they work correctly

**2. E2E Tests** (Test everything together in a real cluster)
```bash
cat test/e2e/e2e_test.go | head -50
```

**What it means**: 
- Unit tests verify individual pieces work
- E2E tests verify the entire system works together

---

## Part 4: Running Unit Tests

### Step 4.1: Run the tests locally

```bash
cd /Users/jatinrajpal/workspace/bentocrd
make test
```

**What happens during this command**:
1. **go fmt** - Checks code formatting (like spell check for code)
2. **go vet** - Checks for common programming mistakes
3. **controller-gen** - Generates CRD manifests from your code
4. **Setup envtest** - Downloads Kubernetes 1.35.0 and etcd for testing
5. **Run tests** - Executes your test cases

**Expected output** (at the end):
```
ok  github.com/example/bentocrd/internal/controller      5.655s  coverage: 48.3%
ok  github.com/example/bentocrd/internal/webhook/v1beta1 (cached)
```

**✅ If you see "ok" - tests passed!**

### Step 4.2: What the tests actually do

The controller test creates a `BentoPipeline` resource with this configuration:

```yaml
Name: test-resource
Image: jeffail/benthos:latest
Replicas: 1
Input:  type=file, path=/tmp/input.txt
Output: type=file, path=/tmp/output.txt
Pipeline: root = this  (Bloblang expression)
```

Then it verifies:
- ✅ The resource is created successfully
- ✅ The controller detects it
- ✅ Reconciliation runs without errors
- ✅ No panics or crashes

### Step 4.3: Understand test coverage

When tests pass, you'll see:
```
coverage: 48.3% of statements
```

**What this means**:
- 48.3% of controller code was executed by tests
- Higher = more thorough testing
- 48% is good for a first iteration

**What's tested**:
- ✅ Resource creation
- ✅ Main reconciliation flow
- ✅ Error handling

**What's not tested yet** (but could be):
- Deployment creation details
- Rolling update behavior
- Status updates
- Cleanup on deletion

---

## Part 5: Understanding Test Results

### Step 5.1: What if tests fail?

Let's create a scenario where validation would fail:

```bash
# Try creating an invalid BentoPipeline (missing required fields)
kubectl apply -f - <<EOF
apiVersion: bento.bentocrd.dev/v1beta1
kind: BentoPipeline
metadata:
  name: invalid-test
spec: {}
EOF
```

**Expected error** (because it's invalid):
```
BentoPipeline.bento.bentocrd.dev "invalid-test" is invalid:
  spec.input.type: Required value
  spec.output.type: Required value
  spec.pipeline.definition: Required value
```

**What this shows**: The webhook validation is working! It caught the invalid config.

### Step 5.2: View test logs in detail

```bash
# Run tests with verbose output
make test 2>&1 | tail -100
```

This shows you:
- Each test that runs
- How long it takes
- Whether it passes or fails
- Detailed error messages if something breaks

---

## Part 6: Running Tests in a Real Kubernetes Cluster

**This is for production-like testing**. For now, we'll use **Kind** (Kubernetes in Docker).

### Step 6.1: Install Kind

```bash
# Check if Kind is installed
kind version

# If not installed, install it
brew install kind
```

### Step 6.2: Create a local Kubernetes cluster

```bash
# Create a cluster named "bentocrd"
kind create cluster --name bentocrd

# Verify it's running
kind get clusters
kubectl cluster-info --context kind-bentocrd
```

**What happened**: You now have a complete Kubernetes cluster running in Docker on your machine!

### Step 6.3: Load the controller image into Kind

Before deploying, we need to build and load the Docker image:

```bash
# Build the Docker image using the Makefile
make docker-build IMG=bentocrd:v0.1.0

# Load image into Kind cluster
kind load docker-image bentocrd:v0.1.0 --name bentocrd

# Verify it's loaded
docker images | grep bentocrd
```

**What happened**: The controller image is now available in Kind cluster.

### Step 6.4: Deploy the CRD first

```bash
# Apply the CRD (defines what a BentoPipeline is)
kubectl apply -f config/crd/bases/bento.bentocrd.dev_bentopipelines.yaml

# Verify CRD is installed
kubectl get crd | grep bento
# Should show: bentopipelines.bento.bentocrd.dev
```

**What this does**: 
- Tells Kubernetes about the new `BentoPipeline` resource
- Kubernetes now knows how to validate these resources

### Step 6.5: Deploy the controller

⚠️ **IMPORTANT**: The default image in config/manager/manager.yaml is `controller:latest` (a placeholder).  
You MUST use `bentocrd:v0.1.0` that you built and loaded into Kind.

```bash
# Create namespace for the operator
kubectl create namespace bentocrd-system

# Deploy using Kustomize
kubectl apply -k config/default/ -n bentocrd-system

# CRITICAL: Patch the image to use the one you built
# (config/manager/manager.yaml defaults to controller:latest, which doesn't exist)
kubectl set image deployment/bentocrd-controller-manager \
  manager=bentocrd:v0.1.0 -n bentocrd-system

# Also ensure imagePullPolicy is set correctly for local Kind cluster
kubectl patch deployment bentocrd-controller-manager -n bentocrd-system \
  -p '{"spec":{"template":{"spec":{"containers":[{"name":"manager","imagePullPolicy":"IfNotPresent"}]}}}}'

# Wait for it to be ready
kubectl wait --for=condition=available --timeout=300s \
  deployment/bentocrd-controller-manager \
  -n bentocrd-system
```

**What this does**:
- Creates the controller Deployment
- Patches the image to use your built image (bentocrd:v0.1.0)
- Sets imagePullPolicy to IfNotPresent (uses local docker image in Kind)
- Controller watches for BentoPipeline resources
- Sets up RBAC permissions
- Creates webhook service

**Verify deployment**:
```bash
kubectl get pods -n bentocrd-system
# Should show: 1/1 Running (not ErrImagePull)

kubectl logs -n bentocrd-system -l app=bentocrd-controller -f
```

---

## Part 7: Testing Your First Pipeline

### Step 7.1: Create a simple pipeline

```bash
# Create a test pipeline
kubectl apply -f - <<EOF
apiVersion: bento.bentocrd.dev/v1beta1
kind: BentoPipeline
metadata:
  name: test-pipeline
  namespace: default
spec:
  image: jeffail/benthos:latest
  replicas: 1
  input:
    type: file
    config: {"paths":["/tmp/input.txt"]}
  output:
    type: file
    config: {"path":"/tmp/output.txt"}
  pipeline:
    definition: "root = this"
EOF
```

### Step 7.2: Verify the pipeline was created

```bash
# Check if BentoPipeline resource exists
kubectl get bentopipelines
# Should show: NAME=test-pipeline

# Get detailed info
kubectl describe bentopipeline test-pipeline

# Check what was created
kubectl get deployment test-pipeline
kubectl get configmap test-pipeline-config
```

**What happened**:
1. Webhook validated your BentoPipeline config
2. Controller detected it
3. Controller created a Deployment
4. Controller created a ConfigMap with Bento configuration
5. Kubernetes scheduled the Bento pod

### Step 7.3: Check the pod status

```bash
# See the actual pod running Bento
kubectl get pods

# View logs from the Bento container
kubectl logs <pod-name>

# Or watch in real-time
kubectl logs -f test-pipeline-<hash> -c benthos
```

### Step 7.4: Verify ConfigMap content

```bash
# View the Bento configuration created by controller
kubectl get configmap test-pipeline-config -o yaml

# You should see a "bento.yaml" key with:
# - input configuration
# - output configuration
# - pipeline transformation
# - buffer settings
```

---

## Part 8: Test Validation Features

### Step 8.1: Test required field validation

Try creating a pipeline **without** an input:

```bash
kubectl apply -f - <<EOF
apiVersion: bento.bentocrd.dev/v1beta1
kind: BentoPipeline
metadata:
  name: invalid-pipeline
spec:
  output:
    type: file
    config: {}
  pipeline:
    definition: root = this
EOF
```

**Expected result**: 
```
Error from server (Forbidden): error when creating "STDIN": admission webhook 
"vbentopipeline-v1beta1.kb.io" denied the request: 
spec.input: Required value
```

**What this means**:
- `Forbidden` = Webhook validation rejected the resource
- `spec.input: Required value` = The field that's missing
- Request never reached Kubernetes etcd (validation happened first)

✅ **The webhook caught the error!** This prevents invalid configurations from being stored.

### Step 8.2: Test Bloblang syntax validation

Try with invalid Bloblang:

```bash
kubectl apply -f - <<EOF
apiVersion: bento.bentocrd.dev/v1beta1
kind: BentoPipeline
metadata:
  name: bad-syntax
spec:
  input:
    type: file
    config: {}
  output:
    type: file
    config: {}
  pipeline:
    definition: "root = |"  # <- Invalid: incomplete expression
EOF
```

**Expected result**:
```
Error from server (Forbidden): error when creating "STDIN": admission webhook 
"vbentopipeline-v1beta1.kb.io" denied the request: 
spec.pipeline.definition: Invalid value: "root = |": line 1 appears to have 
an incomplete expression ending with '|'
```

**What this means**:
- `Forbidden` = Webhook validation rejected the resource (expected)
- `Invalid value: "root = |"` = The exact value that failed validation
- `line 1 appears to have an incomplete expression` = Detailed syntax error explanation

✅ **Bloblang syntax validation is working correctly!**

### Step 8.3: Test bracket matching

Try with unmatched brackets:

```bash
kubectl apply -f - <<EOF
apiVersion: bento.bentocrd.dev/v1beta1
kind: BentoPipeline
metadata:
  name: bad-brackets
spec:
  input:
    type: file
    config: {}
  output:
    type: file
    config: {}
  pipeline:
    definition: "root = [this"  # <- Unmatched bracket
EOF
```

**Expected result**:
```
Error from server (Forbidden): error when creating "STDIN": admission webhook 
"vbentopipeline-v1beta1.kb.io" denied the request: 
spec.pipeline.definition: Invalid value: "root = [this": unmatched opening bracket
```

**What this means**:
- Webhook detected the unmatched opening bracket `[`
- Error message specifies `opening bracket` (left side is unmatched)
- Validation rejected the resource before it could be stored

✅ **Bracket validation working!**

---

## Part 9: Test Controller Features

### Step 9.1: Test rolling updates

Update the pipeline:

```bash
# Change replicas from 1 to 2
kubectl scale bentopipeline test-pipeline --replicas=2

# Watch the update happen
kubectl get pods -w
# You should see new pods being created
```

### Step 9.2: Test ConfigMap updates

```bash
# Edit the pipeline definition
kubectl patch bentopipeline test-pipeline --type merge \
  -p '{"spec":{"pipeline":{"definition":"root = (.field | .value)"}}}'

# Verify ConfigMap was updated
kubectl get configmap test-pipeline-config -o yaml | grep -A 5 "pipeline:"
```

### Step 9.3: Monitor status

```bash
# Watch status in real-time
kubectl get bentopipelines -w

# Check conditions
kubectl describe bentopipeline test-pipeline | grep -A 10 "Conditions:"
# Should show: Available, Progressing, ConfigurationValid
```

---

## Part 10: Test Cleanup and Deletion

### Step 10.1: Delete a pipeline

```bash
# Delete the test pipeline
kubectl delete bentopipeline test-pipeline

# Watch the cleanup happen
kubectl get pods -w

# Verify all resources are cleaned up
kubectl get deployment test-pipeline
kubectl get configmap test-pipeline-config
```

**What happens**:
1. Finalizer ensures graceful shutdown
2. Bento pod terminates cleanly
3. ConfigMap is deleted
4. Deployment is deleted

---

## Part 11: Running Official Examples

The project includes production examples. Let's test them:

### Step 11.1: Kafka to CSV example

```bash
# View the example
cat config/samples/kafka-to-csv-pipeline.yaml

# Try deploying it (will fail without Kafka, but tests validation)
kubectl apply -f config/samples/kafka-to-csv-pipeline.yaml

# Should succeed - webhook validates
kubectl get bentopipeline kafka-csv-pipeline

# Clean up
kubectl delete -f config/samples/kafka-to-csv-pipeline.yaml
```

### Step 11.2: GCP to HTTP example

```bash
# View the example
cat config/samples/gcp-to-http-pipeline.yaml

# Deploy it
kubectl apply -f config/samples/gcp-to-http-pipeline.yaml

# Verify it's recognized
kubectl get bentopipelines
kubectl describe bentopipeline gcp-http-pipeline

# Clean up
kubectl delete -f config/samples/gcp-to-http-pipeline.yaml
```

---

## Part 12: Running Full E2E Tests

### Step 12.1: Run the E2E test suite

```bash
# The E2E tests are scaffolded but not fully implemented
# To see what's there:
cat test/e2e/e2e_test.go

# To run them:
make test-e2e
```

**Note**: These are templates for comprehensive testing. You can implement them to:
- Deploy operator to cluster
- Create pipelines automatically
- Verify data flows correctly
- Test all features

---

## Part 13: Debugging and Troubleshooting

### Step 13.1: Check controller logs

If something goes wrong, check the logs:

```bash
# Controller logs
kubectl logs -n bentocrd-system -l app=bentocrd-controller -f

# Show last 50 lines
kubectl logs -n bentocrd-system deployment/bentocrd-controller-manager --tail=50

# Show all logs with timestamps
kubectl logs -n bentocrd-system deployment/bentocrd-controller-manager -v=10 --timestamps=true
```

### Step 13.2: Check webhook logs

```bash
# Webhook service logs
kubectl logs -n bentocrd-system -l app=bentocrd-webhook -f
```

### Step 13.3: Describe a pipeline to see events

```bash
# Shows creation events, errors, etc.
kubectl describe bentopipeline <name>

# Shows status conditions
kubectl get bentopipeline <name> -o yaml | grep -A 20 "status:"
```

### Step 13.4: Check CRD schema validation

```bash
# View the generated CRD
kubectl get crd bentopipelines.bento.bentocrd.dev -o yaml | less

# Look for "validation:" section to see all rules
```

---

## Part 14: Code-Level Testing

### Step 14.1: Understand the test code

```bash
# Read the controller test
cat internal/controller/bentopipeline_controller_test.go

# Key parts:
# - BeforeEach: Creates a valid BentoPipeline
# - It: Runs reconciliation and verifies it works
# - AfterEach: Cleans up
```

### Step 14.2: Modify and run tests

Try changing the test:

```bash
# Edit the test file
vim internal/controller/bentopipeline_controller_test.go

# Change the replica count from 1 to 3
# Change image to a different Bento version

# Run the tests again
make test
```

### Step 14.3: Check coverage

```bash
# Generate coverage report
make test

# Create HTML report
go tool cover -html=cover.out -o coverage.html

# Open in browser
open coverage.html

# You'll see which lines are tested (green) and which aren't (red)
```

---

## Part 15: Integration Testing

### Step 15.1: Create multiple pipelines simultaneously

```bash
# Create 3 pipelines
for i in 1 2 3; do
  kubectl apply -f - <<EOF
apiVersion: bento.bentocrd.dev/v1beta1
kind: BentoPipeline
metadata:
  name: multi-pipeline-$i
spec:
  replicas: 1
  image: jeffail/benthos:latest
  input:
    type: file
    config: {"paths":["/tmp/input-$i.txt"]}
  output:
    type: file
    config: {"path":"/tmp/output-$i.txt"}
  pipeline:
    definition: "root = this"
EOF
done

# Check they all exist
kubectl get bentopipelines
kubectl get deployments
```

### Step 15.2: Test error recovery

```bash
# Delete the controller pod to simulate a failure
kubectl delete pods -n bentocrd-system -l app=bentocrd-controller

# Wait for it to restart
kubectl get pods -n bentocrd-system -w

# Verify pipelines still exist and controller reconciles them
kubectl get bentopipelines
kubectl describe deployment multi-pipeline-1
```

---

## Part 16: Performance and Load Testing

### Step 16.1: Stress test with many pipelines

```bash
# Create 10 pipelines rapidly
for i in {1..10}; do
  kubectl apply -f - <<EOF &
apiVersion: bento.bentocrd.dev/v1beta1
kind: BentoPipeline
metadata:
  name: load-test-$i
spec:
  replicas: 1
  image: jeffail/benthos:latest
  input:
    type: file
    config: {}
  output:
    type: file
    config: {}
  pipeline:
    definition: "root = this"
EOF
done
wait

# Monitor resources
kubectl top pods -n bentocrd-system
kubectl top nodes
```

### Step 16.2: Monitor controller performance

```bash
# Watch reconciliation
kubectl logs -n bentocrd-system -l app=bentocrd-controller -f | grep "Reconciling\|Reconciled"

# Should show it handling each pipeline
```

---

## Part 17: Cleanup

### Step 17.1: Delete all test pipelines

```bash
# Delete everything
kubectl delete bentopipelines --all

# Or be specific
kubectl delete bentopipeline kafka-csv-pipeline
kubectl delete bentopipeline test-pipeline
```

### Step 17.2: Stop the cluster (keep for next time)

```bash
# Stop without deleting (saves cluster state)
kind export logs kind-bentocrd-logs --name bentocrd

# Or delete the cluster completely
kind delete cluster --name bentocrd
```

---

## Part 18: What to Test Next

### Recommended Testing Path

1. ✅ **Run unit tests** - Verify code compiles
2. ✅ **Create Kind cluster** - Get real Kubernetes
3. ✅ **Deploy operator** - Get controller running
4. ✅ **Create simple pipeline** - Basic functionality
5. ✅ **Test validation** - Error handling
6. ✅ **Test scaling** - Change replicas
7. ✅ **Test updates** - Change configuration
8. ✅ **Test deletion** - Cleanup works
9. ✅ **Test examples** - Production-like configs
10. ⏳ **Implement E2E tests** - Automated testing

### Advanced Testing

- Load testing with many pipelines
- Chaos engineering (kill pods, etc.)
- Performance benchmarking
- Security testing (RBAC verification)
- Multi-node cluster testing
- Rolling update verification
- Service discovery testing

---

## Troubleshooting Common Issues

### Tests won't run

```bash
# Make sure dependencies are available
go mod tidy

# Make sure you're in the right directory
cd /Users/jatinrajpal/workspace/bentocrd

# Run with verbose output
make test -v 2>&1 | tail -100
```

### Kind cluster issues

```bash
# Check cluster status
kind get clusters
kubectl cluster-info

# Restart if needed
kind delete cluster --name bentocrd
kind create cluster --name bentocrd
```

### Webhook validation not working

```bash
# Check webhook is deployed
kubectl get mutatingwebhookconfigurations
kubectl get validatingwebhookconfigurations

# Check webhook pod is running
kubectl get pods -n bentocrd-system | grep webhook

# View webhook logs
kubectl logs -n bentocrd-system -l app=bentocrd-webhook
```

### Controller not reconciling

```bash
# Check controller is running
kubectl get pods -n bentocrd-system

# Check logs for errors
kubectl logs -n bentocrd-system -l app=bentocrd-controller

# Verify RBAC permissions
kubectl get rolebindings -n bentocrd-system
kubectl describe rolebinding bentocrd-leader-election-rolebinding -n bentocrd-system
```

---

## Summary: Testing Checklist

Use this checklist to track your testing:

- [ ] Unit tests pass (`make test`)
- [ ] Code compiles without warnings (`go vet`, `go fmt`)
- [ ] Kind cluster created
- [ ] CRD deployed
- [ ] Controller deployed
- [ ] Created simple pipeline
- [ ] Pipeline pod is running
- [ ] ConfigMap created with Bento config
- [ ] Webhook validation works (reject invalid configs)
- [ ] Bloblang validation works
- [ ] Can scale pipeline replicas
- [ ] Can update pipeline config
- [ ] Can delete pipeline (cleanup works)
- [ ] Example manifests work
- [ ] Logs show reconciliation happening
- [ ] Status conditions update correctly

---

## Next Steps

After completing this testing guide:

1. **Customize the CRD** - Add more fields if needed
2. **Extend validation** - Add custom validation rules
3. **Implement E2E tests** - Automate testing
4. **Deploy to staging** - Test in a more realistic environment
5. **Monitor in production** - Use Prometheus metrics
6. **Add more examples** - Document real-world use cases

---

**Happy Testing! 🚀**

For detailed technical information:
- See [ARCHITECTURE.md](./ARCHITECTURE.md) for how it works internally
- See [TESTING_REPORT.md](./TESTING_REPORT.md) for detailed test coverage
- See [QUICKSTART.md](./QUICKSTART.md) for deployment guide
