package manifest

import (
	"path/filepath"
	"testing"

	"github.com/onsi/gomega"
	corev1 "k8s.io/api/core/v1"

	"github.com/grafana/k8s-manifest-tail/internal/config"
)

func TestFilterProcessorSanitizesLegacySecretWithoutDiff(t *testing.T) {
	t.Parallel()
	for _, format := range []config.OutputFormat{config.OutputFormatYAML, config.OutputFormatJSON} {
		t.Run(string(format), func(t *testing.T) {
			g := gomega.NewWithT(t)
			dir := t.TempDir()
			writer := NewWriter(config.OutputConfig{Directory: dir, Format: format})
			rule := config.ObjectRule{APIVersion: "v1", Kind: "Secret"}
			clean := newUnstructured("v1", "Secret", "default", "demo")
			clean.SetAnnotations(map[string]string{"team": "ops"})
			legacy := clean.DeepCopy()
			legacy.SetAnnotations(map[string]string{"team": "ops", corev1.LastAppliedConfigAnnotation: "{}"})
			legacy.Object["data"] = map[string]interface{}{"example": "b2xk"}
			legacy.Object["stringData"] = map[string]interface{}{"example": "sample"}
			_, err := writer.Process(rule, legacy, nil)
			g.Expect(err).NotTo(gomega.HaveOccurred())

			processor := NewFilterProcessor(writer, RemoveSecretDataFilter{})
			diff, err := processor.Process(rule, legacy.DeepCopy(), nil)
			g.Expect(err).NotTo(gomega.HaveOccurred())
			saved, _, err := writer.loadExisting(filepath.Join(dir, "Secret", "default", "demo."+string(format)))
			g.Expect(err).NotTo(gomega.HaveOccurred())
			g.Expect(saved).To(gomega.Equal(clean))
			g.Expect(diff).To(gomega.BeNil())
		})
	}
}

func TestRemoveSecretDataFilterOmitsEmptyAnnotations(t *testing.T) {
	t.Parallel()
	g := gomega.NewWithT(t)
	filter := RemoveSecretDataFilter{}
	clean := newUnstructured("v1", "Secret", "default", "demo")

	for _, annotations := range []map[string]string{{corev1.LastAppliedConfigAnnotation: "{}"}, {}} {
		obj := clean.DeepCopy()
		obj.SetAnnotations(annotations)
		g.Expect(filter.Apply(obj)).To(gomega.Succeed())
		g.Expect(obj).To(gomega.Equal(clean))
	}
}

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
