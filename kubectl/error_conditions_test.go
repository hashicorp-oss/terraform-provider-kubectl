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

// A message pattern tells a failure from progress when both report the same
// reason: CAAPH reports IssuesReported while a release installs, and when it
// fails.
func TestCheckErrorOnConditions_MatchesMessage(t *testing.T) {
	gvr := schema.GroupVersionResource{
		Group: "addons.cluster.x-k8s.io", Version: "v1alpha1", Resource: "helmchartproxies",
	}
	matcher := []waitConditionModel{{
		Type:    types.StringValue("HelmReleaseProxiesReady"),
		Status:  types.StringValue("False"),
		Reason:  types.StringValue("IssuesReported"),
		Message: types.StringValue("(?i)fail|error"),
	}}
	for message, wantErr := range map[string]bool{
		"* HelmReleaseReady: Preparing to to install Helm chart":                        false,
		"* HelmReleaseReady: Helm release is in a pending state: pending-upgrade":       false,
		"* HelmReleaseReady: Helm release is in a failed state: failed":                 true,
		"* HelmReleaseReady: UPGRADE FAILED: cannot patch \"cilium\" with kind Service": true,
	} {
		proxy := &unstructured.Unstructured{Object: map[string]any{
			"apiVersion": "addons.cluster.x-k8s.io/v1alpha1",
			"kind":       "HelmChartProxy",
			"metadata":   map[string]any{"name": "cilium", "namespace": "tinkerbell"},
			"status": map[string]any{"conditions": []any{map[string]any{
				"type": "HelmReleaseProxiesReady", "status": "False",
				"reason": "IssuesReported", "message": message,
			}}},
		}}
		client := dynamicfake.NewSimpleDynamicClientWithCustomListKinds(
			runtime.NewScheme(),
			map[schema.GroupVersionResource]string{gvr: "HelmChartProxyList"},
			proxy,
		)
		rs := client.Resource(gvr).Namespace("tinkerbell")
		err := checkErrorOnConditions(context.Background(), rs, "cilium", nil, matcher)
		if (err != nil) != wantErr {
			t.Errorf("%q: err = %v, want error %v", message, err, wantErr)
		}
	}
}

// A failure the status reports for an earlier generation is not this
// apply's: the apply that fixes a failed release must not fail on it.
func TestCheckErrorOnConditions_IgnoresAnEarlierGenerationsFailure(t *testing.T) {
	gvr := schema.GroupVersionResource{
		Group: "addons.cluster.x-k8s.io", Version: "v1alpha1", Resource: "helmchartproxies",
	}
	matcher := []waitConditionModel{{
		Type:    types.StringValue("HelmReleaseProxiesReady"),
		Status:  types.StringValue("False"),
		Reason:  types.StringValue("IssuesReported"),
		Message: types.StringNull(),
	}}
	for observed, wantErr := range map[int64]bool{301: false, 302: true} {
		proxy := &unstructured.Unstructured{Object: map[string]any{
			"apiVersion": "addons.cluster.x-k8s.io/v1alpha1",
			"kind":       "HelmChartProxy",
			"metadata": map[string]any{
				"name": "clustarr", "namespace": "tinkerbell", "generation": int64(302),
			},
			"status": map[string]any{
				"observedGeneration": observed,
				"conditions": []any{
					map[string]any{
						"type":               "HelmReleaseProxiesReady",
						"status":             "False",
						"reason":             "IssuesReported",
						"observedGeneration": observed,
						"message":            "cannot patch \"clustarr-nats\"",
					},
				},
			},
		}}
		client := dynamicfake.NewSimpleDynamicClientWithCustomListKinds(
			runtime.NewScheme(),
			map[schema.GroupVersionResource]string{gvr: "HelmChartProxyList"},
			proxy,
		)
		rs := client.Resource(gvr).Namespace("tinkerbell")
		err := checkErrorOnConditions(context.Background(), rs, "clustarr", nil, matcher)
		if (err != nil) != wantErr {
			t.Errorf("observedGeneration %d: err = %v, want error %v", observed, err, wantErr)
		}
	}
}
