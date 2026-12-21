package manifest

import (
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
)

// RemoveSecretDataFilter keeps Secret metadata without exporting the payload.
type RemoveSecretDataFilter struct{}

func isCoreSecret(obj *unstructured.Unstructured) bool {
	return obj != nil && obj.GetAPIVersion() == "v1" && obj.GetKind() == "Secret"
}

// Apply also drops kubectl's copy of the submitted Secret.
func (RemoveSecretDataFilter) Apply(obj *unstructured.Unstructured) error {
	if !isCoreSecret(obj) {
		return nil
	}

	delete(obj.Object, "data")
	delete(obj.Object, "stringData")
	metadata, _ := obj.Object["metadata"].(map[string]interface{})
	if annotations, ok := metadata["annotations"].(map[string]interface{}); ok {
		delete(annotations, corev1.LastAppliedConfigAnnotation)
		if len(annotations) == 0 {
			delete(metadata, "annotations")
		}
	}
	return nil
}
