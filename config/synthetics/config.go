package synthetics

import "github.com/crossplane/upjet/v2/pkg/config"

// Configure configures individual synthetics resources by adding custom
// ResourceConfigurators.
func Configure(p *config.Provider) {
	p.AddResourceConfigurator("newrelic_synthetics_multilocation_alert_condition", func(r *config.Resource) {
		r.References = config.References{
			"policy_id": config.Reference{
				TerraformName: "newrelic_alert_policy",
			},
		}
	})

	p.AddResourceConfigurator("newrelic_synthetics_private_location", func(r *config.Resource) {
		if s, ok := r.TerraformResource.Schema["key"]; ok {
			s.Sensitive = true
		}
	})
}
