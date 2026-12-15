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
