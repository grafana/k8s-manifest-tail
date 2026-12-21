package manifest

import (
	"testing"

	"github.com/onsi/gomega"
	corev1 "k8s.io/api/core/v1"
)

func TestRemoveSecretDataFilterPreservesOtherKinds(t *testing.T) {
	t.Parallel()
	g := gomega.NewWithT(t)
	filter := RemoveSecretDataFilter{}

	for _, tc := range []struct{ version, kind string }{
		{"v1", "ConfigMap"},
		{"example.com/v1", "Secret"},
	} {
		obj := newUnstructured(tc.version, tc.kind, "default", "demo")
		obj.Object["data"] = map[string]interface{}{"example": "value"}
		obj.SetAnnotations(map[string]string{corev1.LastAppliedConfigAnnotation: "{}"})
		before := obj.DeepCopy()

		g.Expect(filter.Apply(obj)).To(gomega.Succeed())
		g.Expect(obj).To(gomega.Equal(before))
	}
}
