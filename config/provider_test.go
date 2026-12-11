/*
Copyright 2026 Upbound Inc.
*/

package config

import (
	"testing"

	ujconfig "github.com/crossplane/upjet/v2/pkg/config"
)

func TestGetProviders(t *testing.T) {
	cases := map[string]struct {
		provider  *ujconfig.Provider
		rootGroup string
	}{
		"ClusterScoped": {
			provider:  GetProvider(),
			rootGroup: "newrelic.upbound.io",
		},
		"Namespaced": {
			provider:  GetProviderNamespaced(),
			rootGroup: "newrelic.m.upbound.io",
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			p := tc.provider
			if p.RootGroup != tc.rootGroup {
				t.Fatalf("expected RootGroup %q, got %q", tc.rootGroup, p.RootGroup)
			}

			if len(p.Resources) != len(ExternalNameConfigs) {
				t.Fatalf("expected %d configured resources, got %d", len(ExternalNameConfigs), len(p.Resources))
			}

			seenGVK := make(map[string]string, len(p.Resources))
			for tfName := range ExternalNameConfigs {
				r, ok := p.Resources[tfName]
				if !ok {
					t.Errorf("resource %q in ExternalNameConfigs was not configured in provider", tfName)
					continue
				}
				if r.ShortGroup == "newrelic" {
					t.Errorf("resource %q has redundant ShortGroup %q", tfName, r.ShortGroup)
				}
				gvk := r.ShortGroup + "/" + r.Version + "/" + r.Kind
				if prev, exists := seenGVK[gvk]; exists {
					t.Errorf("duplicate GVK %q for resources %q and %q", gvk, prev, tfName)
				}
				seenGVK[gvk] = tfName

				for field, ref := range r.References {
					if ref.TerraformName != "" {
						if _, targetOK := p.Resources[ref.TerraformName]; !targetOK {
							t.Errorf("resource %q field %q references unconfigured resource %q", tfName, field, ref.TerraformName)
						}
					}
				}
			}

			for _, sensitiveCheck := range []struct {
				resource string
				field    string
			}{
				{resource: "newrelic_api_access_key", field: "key"},
				{resource: "newrelic_synthetics_private_location", field: "key"},
			} {
				r := p.Resources[sensitiveCheck.resource]
				if r == nil {
					t.Fatalf("expected resource %q to be configured", sensitiveCheck.resource)
				}
				s := r.TerraformResource.Schema[sensitiveCheck.field]
				if s == nil || !s.Sensitive {
					t.Errorf("expected %s.%s to be marked sensitive", sensitiveCheck.resource, sensitiveCheck.field)
				}
			}
		})
	}
}
