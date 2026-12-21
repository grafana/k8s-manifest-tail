package manifest

import (
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
)

// RemoveSecretDataFilter keeps Secret metadata without exporting the payload.
type RemoveSecretDataFilter struct{}

// Apply also drops kubectl's copy of the submitted Secret.
func (RemoveSecretDataFilter) Apply(obj *unstructured.Unstructured) error {
	if obj == nil || obj.GetAPIVersion() != "v1" || obj.GetKind() != "Secret" {
		return nil
	}

	delete(obj.Object, "data")
	delete(obj.Object, "stringData")
	unstructured.RemoveNestedField(obj.Object, "metadata", "annotations", corev1.LastAppliedConfigAnnotation)
	return nil
}
