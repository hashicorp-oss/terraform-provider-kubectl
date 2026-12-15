// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package api

import (
	"context"
	"testing"
	"time"

	"github.com/hashicorp/go-hclog"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	dynamicfake "k8s.io/client-go/dynamic/fake"
)

// A wait condition with a reason is met only when the condition carries that
// reason; one without a status matches the type and reason alone.
func TestConditionsWaiterV2_MatchesReason(t *testing.T) {
	gvr := schema.GroupVersionResource{
		Group: "addons.cluster.x-k8s.io", Version: "v1alpha1", Resource: "helmchartproxies",
	}
	proxy := &unstructured.Unstructured{Object: map[string]any{
		"apiVersion": "addons.cluster.x-k8s.io/v1alpha1",
		"kind":       "HelmChartProxy",
		"metadata":   map[string]any{"name": "cilium", "namespace": "default"},
		"status": map[string]any{"conditions": []any{
			map[string]any{"type": "Ready", "status": "False", "reason": "InfoReported"},
		}},
	}}
	client := dynamicfake.NewSimpleDynamicClientWithCustomListKinds(
		runtime.NewScheme(),
		map[schema.GroupVersionResource]string{gvr: "HelmChartProxyList"},
		proxy,
	)
	rs := client.Resource(gvr).Namespace("default")

	for name, tc := range map[string]struct {
		matcher ConditionMatcher
		wantMet bool
	}{
		"status and reason":  {ConditionMatcher{Type: "Ready", Status: "False", Reason: "InfoReported"}, true},
		"reason only":        {ConditionMatcher{Type: "Ready", Reason: "InfoReported"}, true},
		"status only":        {ConditionMatcher{Type: "Ready", Status: "False"}, true},
		"other reason":       {ConditionMatcher{Type: "Ready", Status: "False", Reason: "IssuesReported"}, false},
		"reason, bad status": {ConditionMatcher{Type: "Ready", Status: "True", Reason: "InfoReported"}, false},
	} {
		t.Run(name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 1500*time.Millisecond)
			defer cancel()
			w := &ConditionsWaiterV2{
				Resource:     rs,
				ResourceName: "cilium",
				Conditions:   []ConditionMatcher{tc.matcher},
				Logger:       hclog.NewNullLogger(),
			}
			err := w.Wait(ctx)
			if tc.wantMet && err != nil {
				t.Fatalf("Wait() = %v, want met", err)
			}
			if !tc.wantMet && err == nil {
				t.Fatal("Wait() = nil, want a timeout")
			}
		})
	}
}

// Right after an apply, the status still describes the previous generation:
// its Ready=True must not end the wait. Once the controller has observed the
// new generation, the same condition does.
func TestConditionsWaiterV2_IgnoresAnEarlierGenerationsStatus(t *testing.T) {
	gvr := schema.GroupVersionResource{
		Group: "addons.cluster.x-k8s.io", Version: "v1alpha1", Resource: "helmchartproxies",
	}
	proxy := func(observed int64) *unstructured.Unstructured {
		return &unstructured.Unstructured{Object: map[string]any{
			"apiVersion": "addons.cluster.x-k8s.io/v1alpha1",
			"kind":       "HelmChartProxy",
			"metadata": map[string]any{
				"name":       "clustarr",
				"namespace":  "default",
				"generation": int64(302),
			},
			"status": map[string]any{
				"observedGeneration": observed,
				"conditions": []any{map[string]any{
					"type": "Ready", "status": "True", "observedGeneration": observed,
				}},
			},
		}}
	}
	for observed, wantMet := range map[int64]bool{301: false, 302: true} {
		client := dynamicfake.NewSimpleDynamicClientWithCustomListKinds(
			runtime.NewScheme(),
			map[schema.GroupVersionResource]string{gvr: "HelmChartProxyList"},
			proxy(observed),
		)
		w := &ConditionsWaiterV2{
			Resource:     client.Resource(gvr).Namespace("default"),
			ResourceName: "clustarr",
			Conditions:   []ConditionMatcher{{Type: "Ready", Status: "True"}},
			Logger:       hclog.NewNullLogger(),
		}
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		err := w.Wait(ctx)
		cancel()
		if met := err == nil; met != wantMet {
			t.Errorf(
				"observedGeneration %d: met = %v (err %v), want %v",
				observed,
				met,
				err,
				wantMet,
			)
		}
	}
}
