package manifest

import (
	"fmt"
	"reflect"

	"github.com/grafana/k8s-manifest-tail/internal/config"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
)

// Filter mutates a manifest prior to persistence.
type Filter interface {
	Apply(obj *unstructured.Unstructured) error
}

// FilterProcessor runs filters before delegating to the next processor.
type FilterProcessor struct {
	next    Processor
	filters []Filter
}

// NewFilterProcessor constructs a processor that applies filters before invoking next.
func NewFilterProcessor(next Processor, filters ...Filter) Processor {
	return &FilterProcessor{
		next:    next,
		filters: filters,
	}
}

func (p *FilterProcessor) applyFilters(obj *unstructured.Unstructured) error {
	for _, filter := range p.filters {
		if err := filter.Apply(obj); err != nil {
			return fmt.Errorf("apply filter: %w", err)
		}
	}
	return nil
}

// Process filters the incoming manifest and both sides of the resulting diff.
func (p *FilterProcessor) Process(rule config.ObjectRule, obj *unstructured.Unstructured, cfg *config.Config) (*Diff, error) {
	if err := p.applyFilters(obj); err != nil {
		return nil, err
	}
	diff, err := p.next.Process(rule, obj, cfg)
	if err != nil || diff == nil || diff.Previous == nil {
		return diff, err
	}

	// An older file may predate a filter. Compare and replace it on disk
	// before removing its sensitive fields from the diff sent to loggers.
	if err := p.applyFilters(diff.Previous); err != nil {
		return nil, err
	}
	// Rewriting a legacy Secret can leave both filtered manifests identical.
	if isCoreSecret(diff.Current) && reflect.DeepEqual(diff.Previous.Object, diff.Current.Object) {
		return nil, nil
	}
	return diff, nil
}

// Delete applies filters before delegating deletion to the next processor.
func (p *FilterProcessor) Delete(rule config.ObjectRule, obj *unstructured.Unstructured, cfg *config.Config) error {
	if err := p.applyFilters(obj); err != nil {
		return err
	}
	return p.next.Delete(rule, obj, cfg)
}
