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
	"context"
	"fmt"
	"strings"

	"k8s.io/apimachinery/pkg/util/validation/field"
	ctrl "sigs.k8s.io/controller-runtime"
	logf "sigs.k8s.io/controller-runtime/pkg/log"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"

	bentov1beta1 "github.com/example/bentocrd/api/v1beta1"
)

// nolint:unused
// log is for logging in this package.
var bentopipelinelog = logf.Log.WithName("bentopipeline-resource")

// SetupBentoPipelineWebhookWithManager registers the webhook for BentoPipeline in the manager.
func SetupBentoPipelineWebhookWithManager(mgr ctrl.Manager) error {
	return ctrl.NewWebhookManagedBy(mgr, &bentov1beta1.BentoPipeline{}).
		WithValidator(&BentoPipelineCustomValidator{}).
		Complete()
}

// +kubebuilder:webhook:path=/validate-bento-bentocrd-dev-v1beta1-bentopipeline,mutating=false,failurePolicy=fail,sideEffects=None,groups=bento.bentocrd.dev,resources=bentopipelines,verbs=create;update,versions=v1beta1,name=vbentopipeline-v1beta1.kb.io,admissionReviewVersions=v1

// BentoPipelineCustomValidator struct is responsible for validating the BentoPipeline resource
type BentoPipelineCustomValidator struct{}

// ValidateCreate implements webhook.CustomValidator so a webhook will be registered for the type BentoPipeline.
func (v *BentoPipelineCustomValidator) ValidateCreate(_ context.Context, obj *bentov1beta1.BentoPipeline) (admission.Warnings, error) {
	bentopipelinelog.Info("Validation for BentoPipeline upon creation", "name", obj.GetName())

	var allErrs field.ErrorList
	allErrs = append(allErrs, validateBentoPipelineSpec(obj.Spec, field.NewPath("spec"))...)

	if len(allErrs) == 0 {
		return nil, nil
	}

	return nil, allErrs.ToAggregate()
}

// ValidateUpdate implements webhook.CustomValidator so a webhook will be registered for the type BentoPipeline.
func (v *BentoPipelineCustomValidator) ValidateUpdate(_ context.Context, oldObj, newObj *bentov1beta1.BentoPipeline) (admission.Warnings, error) {
	bentopipelinelog.Info("Validation for BentoPipeline upon update", "name", newObj.GetName())

	var allErrs field.ErrorList
	allErrs = append(allErrs, validateBentoPipelineSpec(newObj.Spec, field.NewPath("spec"))...)

	if len(allErrs) == 0 {
		return nil, nil
	}

	return nil, allErrs.ToAggregate()
}

// ValidateDelete implements webhook.CustomValidator so a webhook will be registered for the type BentoPipeline.
func (v *BentoPipelineCustomValidator) ValidateDelete(_ context.Context, obj *bentov1beta1.BentoPipeline) (admission.Warnings, error) {
	bentopipelinelog.Info("Validation for BentoPipeline upon deletion", "name", obj.GetName())
	return nil, nil
}

// Validation helper functions

// validateBentoPipelineSpec validates the entire BentoPipelineSpec
func validateBentoPipelineSpec(spec bentov1beta1.BentoPipelineSpec, fldPath *field.Path) field.ErrorList {
	var allErrs field.ErrorList

	// Validate input connector
	if spec.Input.Type == "" {
		allErrs = append(allErrs, field.Required(fldPath.Child("input", "type"), "must specify input connector type"))
	}

	// Validate output connector
	if spec.Output.Type == "" {
		allErrs = append(allErrs, field.Required(fldPath.Child("output", "type"), "must specify output connector type"))
	}

	// Validate pipeline definition
	if spec.Pipeline.Definition == "" {
		allErrs = append(allErrs, field.Required(fldPath.Child("pipeline", "definition"), "must specify pipeline definition"))
	} else {
		// Validate Bloblang syntax
		if err := validateBloblangSyntax(spec.Pipeline.Definition); err != nil {
			allErrs = append(allErrs, field.Invalid(fldPath.Child("pipeline", "definition"), spec.Pipeline.Definition, err.Error()))
		}
	}

	// Validate replicas
	if spec.Replicas != nil && *spec.Replicas < 1 {
		allErrs = append(allErrs, field.Invalid(fldPath.Child("replicas"), *spec.Replicas, "must be >= 1"))
	}

	// Validate log level
	if spec.LogLevel != nil && !isValidLogLevel(*spec.LogLevel) {
		allErrs = append(allErrs, field.NotSupported(fldPath.Child("logLevel"), *spec.LogLevel, []string{"debug", "info", "warn", "error", "fatal"}))
	}

	return allErrs
}

// validateBloblangSyntax performs basic syntax validation on Bloblang expressions
func validateBloblangSyntax(definition string) error {
	if len(definition) == 0 {
		return fmt.Errorf("bloblang definition cannot be empty")
	}

	// Check for balanced parentheses, brackets, and braces
	if err := checkBalancedBrackets(definition); err != nil {
		return err
	}

	// Check for incomplete expressions (lines ending with operators)
	if err := checkIncompleteExpressions(definition); err != nil {
		return err
	}

	return nil
}

// checkBalancedBrackets validates that all brackets are properly balanced
func checkBalancedBrackets(s string) error {
	stack := 0
	for _, r := range s {
		switch r {
		case '(', '[', '{':
			stack++
		case ')', ']', '}':
			stack--
			if stack < 0 {
				return fmt.Errorf("unmatched closing bracket")
			}
		}
	}
	if stack != 0 {
		return fmt.Errorf("unmatched opening bracket")
	}
	return nil
}

// checkIncompleteExpressions checks for lines that end with operators
func checkIncompleteExpressions(definition string) error {
	lines := strings.Split(definition, "\n")
	operators := []string{"|", "&&", "||", ".", "=", "+", "-", "*", "/", "%", "==", "!=", ">", "<", ">=", "<="}

	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue // Skip empty lines and comments
		}

		for _, op := range operators {
			if strings.HasSuffix(trimmed, op) {
				return fmt.Errorf("line %d appears to have an incomplete expression ending with '%s'", i+1, op)
			}
		}
	}

	return nil
}

// isValidLogLevel checks if the log level is valid
func isValidLogLevel(level string) bool {
	validLevels := map[string]bool{
		"debug": true,
		"info":  true,
		"warn":  true,
		"error": true,
		"fatal": true,
	}
	return validLevels[level]
}
