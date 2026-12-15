package kubectl

import (
	"context"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	dynamicfake "k8s.io/client-go/dynamic/fake"
)

// A condition matcher with a reason fails only on that reason, so a
// HelmChartProxy reporting InfoReported passes and IssuesReported fails.
func TestCheckErrorOnConditions_MatchesReason(t *testing.T) {
	gvr := schema.GroupVersionResource{
		Group: "addons.cluster.x-k8s.io", Version: "v1alpha1", Resource: "helmchartproxies",
	}
	proxy := func(reason string) *unstructured.Unstructured {
		u := &unstructured.Unstructured{Object: map[string]any{
			"apiVersion": "addons.cluster.x-k8s.io/v1alpha1",
			"kind":       "HelmChartProxy",
			"metadata":   map[string]any{"name": "cilium", "namespace": "tinkerbell"},
			"status": map[string]any{"conditions": []any{
				map[string]any{
					"type":    "Ready",
					"status":  "False",
					"reason":  reason,
					"message": "upgrade failed",
				},
			}},
		}}
		return u
	}
	matcher := []waitConditionModel{{
		Type:   types.StringValue("Ready"),
		Status: types.StringNull(),
		Reason: types.StringValue("IssuesReported"),
	}}
	for reason, wantErr := range map[string]bool{"IssuesReported": true, "UnknownReported": false} {
		client := dynamicfake.NewSimpleDynamicClientWithCustomListKinds(
			runtime.NewScheme(),
			map[schema.GroupVersionResource]string{gvr: "HelmChartProxyList"},
			proxy(reason),
		)
		rs := client.Resource(gvr).Namespace("tinkerbell")
		err := checkErrorOnConditions(context.Background(), rs, "cilium", nil, matcher)
		if wantErr && (err == nil || !strings.Contains(err.Error(), "reason=IssuesReported")) {
			t.Errorf("%s: err = %v, want a match naming the reason", reason, err)
		}
		if !wantErr && err != nil {
			t.Errorf("%s: err = %v, want no match", reason, err)
		}
	}
}
