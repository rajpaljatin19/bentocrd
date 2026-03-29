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

package controller

import (
	"context"
	"encoding/json"
	"fmt"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/apimachinery/pkg/util/intstr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	logf "sigs.k8s.io/controller-runtime/pkg/log"
	"sigs.k8s.io/controller-runtime/pkg/predicate"

	bentov1beta1 "github.com/example/bentocrd/api/v1beta1"
)

const (
	bentoPipelineFinalizerName = "bentopipeline.bentocrd.dev/finalizer"
	bentoConfigMapKeySuffix    = "-config"
	defaultBentoImage          = "jeffail/benthos:latest"
)

// BentoPipelineReconciler reconciles a BentoPipeline object
type BentoPipelineReconciler struct {
	client.Client
	Scheme *runtime.Scheme
}

// +kubebuilder:rbac:groups=bento.bentocrd.dev,resources=bentopipelines,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=bento.bentocrd.dev,resources=bentopipelines/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=bento.bentocrd.dev,resources=bentopipelines/finalizers,verbs=update
// +kubebuilder:rbac:groups=apps,resources=deployments,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=apps,resources=deployments/status,verbs=get
// +kubebuilder:rbac:groups="",resources=configmaps,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups="",resources=serviceaccounts,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups="",resources=pods,verbs=get;list;watch
// +kubebuilder:rbac:groups="",resources=services,verbs=get;list;watch

// Reconcile is part of the main kubernetes reconciliation loop which aims to
// move the current state of the cluster closer to the desired state.
func (r *BentoPipelineReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	log := logf.FromContext(ctx)

	// Fetch the BentoPipeline instance
	bentoPipeline := &bentov1beta1.BentoPipeline{}
	if err := r.Get(ctx, req.NamespacedName, bentoPipeline); err != nil {
		if apierrors.IsNotFound(err) {
			return ctrl.Result{}, nil
		}
		log.Error(err, "unable to fetch BentoPipeline")
		return ctrl.Result{}, err
	}

	// Handle deletion with finalizer
	if bentoPipeline.ObjectMeta.DeletionTimestamp != nil {
		if controllerutil.ContainsFinalizer(bentoPipeline, bentoPipelineFinalizerName) {
			log.Info("Deleting BentoPipeline", "name", bentoPipeline.Name)
			// Perform cleanup if needed (e.g., external resource cleanup)
			controllerutil.RemoveFinalizer(bentoPipeline, bentoPipelineFinalizerName)
			if err := r.Update(ctx, bentoPipeline); err != nil {
				log.Error(err, "unable to remove finalizer")
				return ctrl.Result{}, err
			}
		}
		return ctrl.Result{}, nil
	}

	// Add finalizer if not present
	if !controllerutil.ContainsFinalizer(bentoPipeline, bentoPipelineFinalizerName) {
		controllerutil.AddFinalizer(bentoPipeline, bentoPipelineFinalizerName)
		if err := r.Update(ctx, bentoPipeline); err != nil {
			log.Error(err, "unable to add finalizer")
			return ctrl.Result{}, err
		}
	}

	// Validate the pipeline configuration
	if err := r.validateBentoPipeline(bentoPipeline); err != nil {
		log.Error(err, "BentoPipeline validation failed")
		meta.SetStatusCondition(&bentoPipeline.Status.Conditions, metav1.Condition{
			Type:               "ConfigurationValid",
			Status:             metav1.ConditionFalse,
			ObservedGeneration: bentoPipeline.Generation,
			Reason:             "ValidationFailed",
			Message:            err.Error(),
		})
		bentoPipeline.Status.Phase = "Failed"
		if err := r.Status().Update(ctx, bentoPipeline); err != nil {
			log.Error(err, "unable to update BentoPipeline status")
		}
		return ctrl.Result{}, nil
	}

	// Mark configuration as valid
	meta.SetStatusCondition(&bentoPipeline.Status.Conditions, metav1.Condition{
		Type:               "ConfigurationValid",
		Status:             metav1.ConditionTrue,
		ObservedGeneration: bentoPipeline.Generation,
		Reason:             "Valid",
		Message:            "BentoPipeline configuration is valid",
	})

	// Create or update ConfigMap with the Bento configuration
	if err := r.reconcileConfigMap(ctx, bentoPipeline); err != nil {
		log.Error(err, "unable to reconcile ConfigMap")
		return ctrl.Result{}, err
	}

	// Create or update Deployment
	if err := r.reconcileDeployment(ctx, bentoPipeline); err != nil {
		log.Error(err, "unable to reconcile Deployment")
		return ctrl.Result{}, err
	}

	// Update status based on deployment
	deployment := &appsv1.Deployment{}
	deploymentName := types.NamespacedName{
		Name:      bentoPipeline.Name,
		Namespace: bentoPipeline.Namespace,
	}
	if err := r.Get(ctx, deploymentName, deployment); err == nil {
		bentoPipeline.Status.ReadyReplicas = deployment.Status.ReadyReplicas
		bentoPipeline.Status.UpdatedReplicas = deployment.Status.UpdatedReplicas
		bentoPipeline.Status.AvailableReplicas = deployment.Status.AvailableReplicas
		bentoPipeline.Status.ObservedGeneration = bentoPipeline.Generation

		// Determine phase based on deployment status
		if deployment.Status.Replicas == 0 {
			bentoPipeline.Status.Phase = "Pending"
		} else if deployment.Status.ReadyReplicas == deployment.Status.Replicas {
			bentoPipeline.Status.Phase = "Running"
			meta.SetStatusCondition(&bentoPipeline.Status.Conditions, metav1.Condition{
				Type:               "Available",
				Status:             metav1.ConditionTrue,
				ObservedGeneration: bentoPipeline.Generation,
				Reason:             "DeploymentReady",
				Message:            "All replicas are ready",
			})
		} else {
			bentoPipeline.Status.Phase = "Progressing"
			meta.SetStatusCondition(&bentoPipeline.Status.Conditions, metav1.Condition{
				Type:               "Progressing",
				Status:             metav1.ConditionTrue,
				ObservedGeneration: bentoPipeline.Generation,
				Reason:             "RollingUpdate",
				Message:            fmt.Sprintf("Waiting for replicas: %d ready, %d required", deployment.Status.ReadyReplicas, deployment.Status.Replicas),
			})
		}
	}

	bentoPipeline.Status.LastUpdateTime = &metav1.Time{Time: metav1.Now().Time}

	if err := r.Status().Update(ctx, bentoPipeline); err != nil {
		log.Error(err, "unable to update BentoPipeline status")
		return ctrl.Result{}, err
	}

	return ctrl.Result{}, nil
}

// SetupWithManager sets up the controller with the Manager.
func (r *BentoPipelineReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&bentov1beta1.BentoPipeline{}).
		Owns(&appsv1.Deployment{}).
		Owns(&corev1.ConfigMap{}).
		WithEventFilter(predicate.GenerationChangedPredicate{}).
		Named("bentopipeline").
		Complete(r)
}

// validateBentoPipeline validates the BentoPipeline configuration
func (r *BentoPipelineReconciler) validateBentoPipeline(bp *bentov1beta1.BentoPipeline) error {
	// Check required fields
	if bp.Spec.Input.Type == "" {
		return fmt.Errorf("input connector type is required")
	}
	if bp.Spec.Output.Type == "" {
		return fmt.Errorf("output connector type is required")
	}
	if bp.Spec.Pipeline.Definition == "" {
		return fmt.Errorf("pipeline definition is required")
	}

	// Validate Bloblang pipeline syntax (basic check)
	if len(bp.Spec.Pipeline.Definition) > 50000 {
		return fmt.Errorf("pipeline definition exceeds maximum length of 50000 characters")
	}

	// TODO: Add more comprehensive Bloblang validation with the Bento SDK

	return nil
}

// reconcileConfigMap creates or updates the ConfigMap containing the Bento configuration
func (r *BentoPipelineReconciler) reconcileConfigMap(ctx context.Context, bp *bentov1beta1.BentoPipeline) error {
	log := logf.FromContext(ctx)

	// Build the Bento configuration
	bentoConfig := map[string]interface{}{
		"version": "3",
		"input": map[string]interface{}{
			bp.Spec.Input.Type: r.rawExtensionToMap(bp.Spec.Input.Config),
		},
		"output": map[string]interface{}{
			bp.Spec.Output.Type: r.rawExtensionToMap(bp.Spec.Output.Config),
		},
		"pipeline": map[string]interface{}{
			"processors": []map[string]interface{}{
				{
					"bloblang": bp.Spec.Pipeline.Definition,
				},
			},
		},
	}

	if bp.Spec.Buffer != nil {
		bentoConfig["buffer"] = map[string]interface{}{
			bp.Spec.Buffer.Type: r.rawExtensionToMap(bp.Spec.Buffer.Config),
		}
	}

	if bp.Spec.Metrics != nil && *bp.Spec.Metrics {
		bentoConfig["metrics"] = map[string]interface{}{
			"prometheus": map[string]interface{}{},
		}
	}

	bentoConfigJSON, err := json.MarshalIndent(bentoConfig, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal Bento configuration: %w", err)
	}

	configMap := &corev1.ConfigMap{
		ObjectMeta: metav1.ObjectMeta{
			Name:      bp.Name + bentoConfigMapKeySuffix,
			Namespace: bp.Namespace,
		},
		Data: map[string]string{
			"bento.yaml": string(bentoConfigJSON),
		},
	}

	if err := controllerutil.SetControllerReference(bp, configMap, r.Scheme); err != nil {
		return err
	}

	// Create or update ConfigMap
	found := &corev1.ConfigMap{}
	err = r.Get(ctx, types.NamespacedName{Name: configMap.Name, Namespace: configMap.Namespace}, found)
	if err != nil && apierrors.IsNotFound(err) {
		log.Info("Creating new ConfigMap", "ConfigMap.Namespace", configMap.Namespace, "ConfigMap.Name", configMap.Name)
		if err = r.Create(ctx, configMap); err != nil {
			return err
		}
	} else if err != nil {
		return err
	} else {
		log.Info("Updating ConfigMap", "ConfigMap.Namespace", configMap.Namespace, "ConfigMap.Name", configMap.Name)
		found.Data = configMap.Data
		if err = r.Update(ctx, found); err != nil {
			return err
		}
	}

	return nil
}

// reconcileDeployment creates or updates the Deployment for the BentoPipeline
func (r *BentoPipelineReconciler) reconcileDeployment(ctx context.Context, bp *bentov1beta1.BentoPipeline) error {
	log := logf.FromContext(ctx)

	image := defaultBentoImage
	if bp.Spec.Image != nil && *bp.Spec.Image != "" {
		image = *bp.Spec.Image
	}

	replicas := int32(1)
	if bp.Spec.Replicas != nil {
		replicas = *bp.Spec.Replicas
	}

	// Build environment variables
	env := []corev1.EnvVar{
		{
			Name:  "BENTHOS_CONFIG_PATH",
			Value: "/etc/bentocrd/bento.yaml",
		},
	}

	// Add custom environment variables
	for _, e := range bp.Spec.Env {
		env = append(env, corev1.EnvVar{
			Name:  e.Name,
			Value: e.Value,
		})
	}

	// Build environment variables from ConfigMaps and Secrets
	for _, envFrom := range bp.Spec.EnvFrom {
		if envFrom.ConfigMapRef != nil {
			env = append(env, corev1.EnvVar{
				Name: envFrom.ConfigMapRef.Name,
				ValueFrom: &corev1.EnvVarSource{
					ConfigMapKeyRef: &corev1.ConfigMapKeySelector{
						LocalObjectReference: corev1.LocalObjectReference{
							Name: envFrom.ConfigMapRef.Name,
						},
					},
				},
			})
		}
		if envFrom.SecretRef != nil {
			env = append(env, corev1.EnvVar{
				Name: envFrom.SecretRef.Name,
				ValueFrom: &corev1.EnvVarSource{
					SecretKeyRef: &corev1.SecretKeySelector{
						LocalObjectReference: corev1.LocalObjectReference{
							Name: envFrom.SecretRef.Name,
						},
					},
				},
			})
		}
	}

	// Build volumes
	volumes := []corev1.Volume{
		{
			Name: "bentocrd-config",
			VolumeSource: corev1.VolumeSource{
				ConfigMap: &corev1.ConfigMapVolumeSource{
					LocalObjectReference: corev1.LocalObjectReference{
						Name: bp.Name + bentoConfigMapKeySuffix,
					},
				},
			},
		},
	}

	// Build volume mounts
	volumeMounts := []corev1.VolumeMount{
		{
			Name:      "bentocrd-config",
			MountPath: "/etc/bentocrd",
			ReadOnly:  true,
		},
	}

	// Build resource requirements
	resources := corev1.ResourceRequirements{}
	if bp.Spec.Resources != nil {
		if bp.Spec.Resources.Limits != nil {
			resources.Limits = corev1.ResourceList{}
			for k, v := range bp.Spec.Resources.Limits {
				resources.Limits[corev1.ResourceName(k)] = *mustParseQuantity(v)
			}
		}
		if bp.Spec.Resources.Requests != nil {
			resources.Requests = corev1.ResourceList{}
			for k, v := range bp.Spec.Resources.Requests {
				resources.Requests[corev1.ResourceName(k)] = *mustParseQuantity(v)
			}
		}
	}

	deployment := &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{
			Name:      bp.Name,
			Namespace: bp.Namespace,
		},
		Spec: appsv1.DeploymentSpec{
			Replicas: &replicas,
			Selector: &metav1.LabelSelector{
				MatchLabels: map[string]string{
					"bentopipeline": bp.Name,
				},
			},
			Template: corev1.PodTemplateSpec{
				ObjectMeta: metav1.ObjectMeta{
					Labels: map[string]string{
						"bentopipeline": bp.Name,
					},
				},
				Spec: corev1.PodSpec{
					ServiceAccountName: getServiceAccountName(bp),
					Containers: []corev1.Container{
						{
							Name:            "bentocrd",
							Image:           image,
							ImagePullPolicy: corev1.PullPolicy(getImagePullPolicy(bp)),
							Env:             env,
							VolumeMounts:    volumeMounts,
							Resources:       resources,
							Ports: []corev1.ContainerPort{
								{
									Name:          "metrics",
									ContainerPort: 4195,
									Protocol:      corev1.ProtocolTCP,
								},
							},
						},
					},
					Volumes: volumes,
				},
			},
		},
	}

	// Apply rolling update config
	if bp.Spec.RollingUpdate != nil {
		deployment.Spec.Strategy = appsv1.DeploymentStrategy{
			Type: appsv1.RollingUpdateDeploymentStrategyType,
			RollingUpdate: &appsv1.RollingUpdateDeployment{
				MaxSurge:       &intstr.IntOrString{Type: intstr.Int, IntVal: int32(getOrDefault(bp.Spec.RollingUpdate.MaxSurge, 1))},
				MaxUnavailable: &intstr.IntOrString{Type: intstr.Int, IntVal: int32(getOrDefault(bp.Spec.RollingUpdate.MaxUnavailable, 0))},
			},
		}
	}

	// Set owner reference
	if err := controllerutil.SetControllerReference(bp, deployment, r.Scheme); err != nil {
		return err
	}

	// Create or update Deployment
	found := &appsv1.Deployment{}
	err := r.Get(ctx, types.NamespacedName{Name: deployment.Name, Namespace: deployment.Namespace}, found)
	if err != nil && apierrors.IsNotFound(err) {
		log.Info("Creating new Deployment", "Deployment.Namespace", deployment.Namespace, "Deployment.Name", deployment.Name)
		if err = r.Create(ctx, deployment); err != nil {
			return err
		}
	} else if err != nil {
		return err
	} else {
		log.Info("Updating Deployment", "Deployment.Namespace", deployment.Namespace, "Deployment.Name", deployment.Name)
		found.Spec = deployment.Spec
		if err = r.Update(ctx, found); err != nil {
			return err
		}
	}

	return nil
}

// Helper functions

func (r *BentoPipelineReconciler) rawExtensionToMap(ext runtime.RawExtension) map[string]interface{} {
	if ext.Raw == nil {
		return map[string]interface{}{}
	}
	var result map[string]interface{}
	if err := json.Unmarshal(ext.Raw, &result); err != nil {
		return map[string]interface{}{}
	}
	return result
}

func getServiceAccountName(bp *bentov1beta1.BentoPipeline) string {
	if bp.Spec.ServiceAccount != nil && *bp.Spec.ServiceAccount != "" {
		return *bp.Spec.ServiceAccount
	}
	return "default"
}

func getImagePullPolicy(bp *bentov1beta1.BentoPipeline) string {
	if bp.Spec.ImagePullPolicy != nil && *bp.Spec.ImagePullPolicy != "" {
		return *bp.Spec.ImagePullPolicy
	}
	return string(corev1.PullIfNotPresent)
}

func getOrDefault(val *int32, defaultVal int32) int32 {
	if val != nil {
		return *val
	}
	return defaultVal
}

func int32Ptr(i int32) *int32 {
	return &i
}

func mustParseQuantity(s string) *resource.Quantity {
	q, _ := resource.ParseQuantity(s)
	return &q
}
