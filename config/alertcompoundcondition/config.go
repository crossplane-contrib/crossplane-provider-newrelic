package alertcompoundcondition

import "github.com/crossplane/upjet/v2/pkg/config"

// Configure configures individual resources by adding custom ResourceConfigurators.
func Configure(p *config.Provider) {
	p.AddResourceConfigurator("newrelic_alert_compound_condition", func(r *config.Resource) {
		r.ShortGroup = "alert"
		r.References = config.References{
			"policy_id": config.Reference{
				TerraformName: "newrelic_alert_policy",
			},
			"component_conditions.id": config.Reference{
				TerraformName: "newrelic_nrql_alert_condition",
			},
		}
	})
}
