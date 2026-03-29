/*
Copyright 2026.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package v1beta1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
)

// EDIT THIS FILE!  THIS IS SCAFFOLDING FOR YOU TO OWN!
// NOTE: json tags are required.  Any new fields you add must have json tags for the fields to be serialized.

// ConnectorConfig holds configuration for input or output connectors
type ConnectorConfig struct {
	// Type specifies the connector type (e.g., kafka, gcp_pubsub, file, http)
	// +kubebuilder:validation:Required
	// +kubebuilder:validation:MinLength=1
	Type string `json:"type"`

	// Config contains the connector-specific configuration
	// This is stored as a raw JSON object and validated against the connector type
	// +kubebuilder:validation:Required
	// +kubebuilder:pruning:PreserveUnknownFields
	// +kubebuilder:validation:Schemaless
	Config runtime.RawExtension `json:"config"`

	// SecretRef references a secret for sensitive configuration
	// +optional
	SecretRef *SecretRef `json:"secretRef,omitempty"`
}

// SecretRef specifies a reference to a Kubernetes secret
type SecretRef struct {
	// Name of the secret
	// +kubebuilder:validation:Required
	Name string `json:"name"`

	// Keys to extract from the secret (key=field mapping)
	// +optional
	Keys map[string]string `json:"keys,omitempty"`
}

// BloblangPipeline defines the stream processing pipeline
type BloblangPipeline struct {
	// Definition is the Bloblang mapping definition
	// Examples:
	//   "root = this | .name = .first_name + .last_name"
	//   "root.timestamp = now()"
	// +kubebuilder:validation:Required
	// +kubebuilder:validation:MinLength=1
	Definition string `json:"definition"`

	// Tests are optional unit tests for the pipeline
	// +optional
	Tests []BloblangTest `json:"tests,omitempty"`
}

// BloblangTest defines a unit test for Bloblang pipelines
type BloblangTest struct {
	// Name of the test
	// +kubebuilder:validation:Required
	Name string `json:"name"`

	// Input is the test input
	// +kubebuilder:validation:Required
	Input string `json:"input"`

	// ExpectedOutput is the expected output
	// +kubebuilder:validation:Required
	ExpectedOutput string `json:"expectedOutput"`
}

// RollingUpdateConfig specifies rolling update parameters
type RollingUpdateConfig struct {
	// MaxSurge is the maximum number of pods that can be created over the desired number
	// +optional
	// +kubebuilder:validation:Minimum=0
	// +kubebuilder:validation:Maximum=100
	MaxSurge *int32 `json:"maxSurge,omitempty"`

	// MaxUnavailable is the maximum number of pods that can be unavailable
	// +optional
	// +kubebuilder:validation:Minimum=0
	// +kubebuilder:validation:Maximum=100
	MaxUnavailable *int32 `json:"maxUnavailable,omitempty"`
}

// BentoPipelineSpec defines the desired state of BentoPipeline
type BentoPipelineSpec struct {
	// Image specifies the Bento container image
	// +optional
	// +kubebuilder:validation:MinLength=1
	Image *string `json:"image,omitempty"`

	// ImagePullPolicy specifies when to pull the image
	// +optional
	ImagePullPolicy *string `json:"imagePullPolicy,omitempty"`

	// Replicas is the number of pipeline replicas
	// +optional
	// +kubebuilder:validation:Minimum=1
	// +kubebuilder:validation:Maximum=1000
	Replicas *int32 `json:"replicas,omitempty"`

	// Input defines the input connector configuration
	// +kubebuilder:validation:Required
	Input ConnectorConfig `json:"input"`

	// Output defines the output connector configuration
	// +kubebuilder:validation:Required
	Output ConnectorConfig `json:"output"`

	// Pipeline defines the Bloblang transformation pipeline
	// +kubebuilder:validation:Required
	Pipeline BloblangPipeline `json:"pipeline"`

	// Buffer optionally defines intermediate buffering configuration
	// +optional
	Buffer *ConnectorConfig `json:"buffer,omitempty"`

	// Metrics enable metrics collection
	// +optional
	Metrics *bool `json:"metrics,omitempty"`

	// LogLevel specifies the log level (debug, info, warn, error)
	// +optional
	// +kubebuilder:validation:Enum=debug;info;warn;error;fatal
	LogLevel *string `json:"logLevel,omitempty"`

	// Resources specify compute resources
	// +optional
	Resources *ResourceRequirements `json:"resources,omitempty"`

	// RollingUpdate configuration for rolling updates
	// +optional
	RollingUpdate *RollingUpdateConfig `json:"rollingUpdate,omitempty"`

	// Env defines additional environment variables
	// +optional
	Env []EnvVar `json:"env,omitempty"`

	// EnvFrom references to ConfigMaps or Secrets for environment variables
	// +optional
	EnvFrom []EnvFromSource `json:"envFrom,omitempty"`

	// ServiceAccount specifies the service account to use
	// +optional
	ServiceAccount *string `json:"serviceAccount,omitempty"`

	// SecurityContext defines the security context for pods
	// +optional
	// +kubebuilder:pruning:PreserveUnknownFields
	// +kubebuilder:validation:Schemaless
	SecurityContext runtime.RawExtension `json:"securityContext,omitempty"`

	// Affinity rules for pod scheduling
	// +optional
	// +kubebuilder:pruning:PreserveUnknownFields
	// +kubebuilder:validation:Schemaless
	Affinity runtime.RawExtension `json:"affinity,omitempty"`

	// NodeSelector for pod scheduling
	// +optional
	NodeSelector map[string]string `json:"nodeSelector,omitempty"`

	// Tolerations for pod scheduling
	// +optional
	// +kubebuilder:pruning:PreserveUnknownFields
	// +kubebuilder:validation:Schemaless
	Tolerations []runtime.RawExtension `json:"tolerations,omitempty"`
}

// EnvVar represents an environment variable
type EnvVar struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// EnvFromSource represents a reference to environment variables from ConfigMap or Secret
type EnvFromSource struct {
	ConfigMapRef *ConfigMapEnvSource `json:"configMapRef,omitempty"`
	SecretRef    *SecretEnvSource    `json:"secretRef,omitempty"`
}

// ConfigMapEnvSource represents a reference to a ConfigMap
type ConfigMapEnvSource struct {
	Name string `json:"name"`
}

// SecretEnvSource represents a reference to a Secret
type SecretEnvSource struct {
	Name string `json:"name"`
}

// ResourceRequirements represents compute resources
type ResourceRequirements struct {
	Limits   map[string]string `json:"limits,omitempty"`
	Requests map[string]string `json:"requests,omitempty"`
}

// BentoPipelineStatus defines the observed state of BentoPipeline.
type BentoPipelineStatus struct {
	// Conditions represent the current state of the BentoPipeline resource.
	// The status of each condition is one of True, False, or Unknown.
	//
	// Condition types:
	// - "Available": the pipeline is fully functional and processing data
	// - "Progressing": the pipeline deployment is in progress
	// - "ConfigurationValid": the pipeline configuration is valid
	// - "PipelineReady": all pipeline pods are ready
	// - "DeploymentReady": the underlying Deployment is ready
	// +listType=map
	// +listMapKey=type
	// +optional
	Conditions []metav1.Condition `json:"conditions,omitempty"`

	// Phase represents the current phase of the pipeline
	// +optional
	Phase string `json:"phase,omitempty"`

	// ReadyReplicas is the number of ready replicas
	// +optional
	ReadyReplicas int32 `json:"readyReplicas,omitempty"`

	// UpdatedReplicas is the number of updated replicas
	// +optional
	UpdatedReplicas int32 `json:"updatedReplicas,omitempty"`

	// AvailableReplicas is the number of available replicas
	// +optional
	AvailableReplicas int32 `json:"availableReplicas,omitempty"`

	// ObservedGeneration reflects the generation of the most recently observed BentoPipeline
	// +optional
	ObservedGeneration int64 `json:"observedGeneration,omitempty"`

	// LastUpdateTime is the last time the pipeline was updated
	// +optional
	LastUpdateTime *metav1.Time `json:"lastUpdateTime,omitempty"`

	// ValidationErrors contains any validation errors
	// +optional
	ValidationErrors []string `json:"validationErrors,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:subresource:scale:specpath=.spec.replicas,statuspath=.status.readyReplicas
// +kubebuilder:resource:shortName=bp;bps,categories=bento
// +kubebuilder:printcolumn:name="READY",type=integer,JSONPath=.status.readyReplicas
// +kubebuilder:printcolumn:name="REPLICAS",type=integer,JSONPath=.spec.replicas
// +kubebuilder:printcolumn:name="PHASE",type=string,JSONPath=.status.phase
// +kubebuilder:printcolumn:name="AGE",type="date",JSONPath=".metadata.creationTimestamp"

// BentoPipeline is the Schema for the bentopipelines API
type BentoPipeline struct {
	metav1.TypeMeta `json:",inline"`

	// metadata is a standard object metadata
	// +optional
	metav1.ObjectMeta `json:"metadata,omitzero"`

	// spec defines the desired state of BentoPipeline
	// +required
	Spec BentoPipelineSpec `json:"spec"`

	// status defines the observed state of BentoPipeline
	// +optional
	Status BentoPipelineStatus `json:"status,omitzero"`
}

// +kubebuilder:object:root=true

// BentoPipelineList contains a list of BentoPipeline
type BentoPipelineList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitzero"`
	Items           []BentoPipeline `json:"items"`
}

func init() {
	SchemeBuilder.Register(&BentoPipeline{}, &BentoPipelineList{})
}
