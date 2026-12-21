package cmd

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/onsi/gomega"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"

	"github.com/grafana/k8s-manifest-tail/internal/config"
	"github.com/grafana/k8s-manifest-tail/internal/manifest"
)

func TestManifestProcessorRedactsSecrets(t *testing.T) {
	previous := manifestProcessor
	t.Cleanup(func() { SetManifestProcessor(previous) })
	SetManifestProcessor(nil)

	g := gomega.NewWithT(t)
	cfg := &config.Config{Output: config.OutputConfig{Directory: t.TempDir(), Format: config.OutputFormatYAML}}
	rule := config.ObjectRule{APIVersion: "v1", Kind: "Secret"}
	secret := &unstructured.Unstructured{Object: map[string]interface{}{
		"apiVersion": "v1", "kind": "Secret", "type": "Opaque",
		"metadata": map[string]interface{}{
			"name": "demo", "namespace": "default",
			"annotations": map[string]interface{}{
				corev1.LastAppliedConfigAnnotation: `{"stringData":{"example":"last-applied-value"}}`,
				"team":                             "ops",
			},
		},
		"data":       map[string]interface{}{"example": "c2FtcGxl"},
		"stringData": map[string]interface{}{"example": "sample-value"},
	}}

	// Simulate a manifest written before Secret filtering was enabled.
	_, err := manifest.NewWriter(cfg.Output).Process(rule, secret.DeepCopy(), cfg)
	g.Expect(err).NotTo(gomega.HaveOccurred())

	processor := GetManifestProcessor(cfg)
	updated := secret.DeepCopy()
	updated.SetLabels(map[string]string{"updated": "true"})
	diff, err := processor.Process(rule, updated, cfg)
	g.Expect(err).NotTo(gomega.HaveOccurred())
	g.Expect(diff).NotTo(gomega.BeNil())

	content, err := os.ReadFile(filepath.Join(cfg.Output.Directory, "Secret", "default", "demo.yaml"))
	g.Expect(err).NotTo(gomega.HaveOccurred())
	g.Expect(string(content)).To(gomega.ContainSubstring("type: Opaque"))
	g.Expect(string(content)).NotTo(gomega.ContainSubstring("c2FtcGxl"))
	g.Expect(string(content)).NotTo(gomega.ContainSubstring("sample-value"))
	g.Expect(string(content)).NotTo(gomega.ContainSubstring("last-applied-value"))

	rotated := updated.DeepCopy()
	rotated.Object["data"] = map[string]interface{}{"example": "bmV3"}
	unchanged, err := processor.Process(rule, rotated, cfg)
	g.Expect(err).NotTo(gomega.HaveOccurred())
	g.Expect(unchanged).To(gomega.BeNil())

	// The watch loop uses the deleted object as the previous side of a diff.
	g.Expect(processor.Delete(rule, secret, cfg)).To(gomega.Succeed())
	for _, obj := range []*unstructured.Unstructured{diff.Previous, diff.Current, secret} {
		g.Expect(obj).NotTo(gomega.BeNil())
		g.Expect(obj.Object).NotTo(gomega.HaveKey("data"))
		g.Expect(obj.Object).NotTo(gomega.HaveKey("stringData"))
		g.Expect(obj.GetAnnotations()).To(gomega.Equal(map[string]string{"team": "ops"}))
	}
}
