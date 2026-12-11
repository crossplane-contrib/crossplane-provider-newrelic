package scorecard

import "github.com/crossplane/upjet/v2/pkg/config"

// Configure configures individual resources by adding custom ResourceConfigurators.
func Configure(p *config.Provider) {
	p.AddResourceConfigurator("newrelic_scorecard", func(r *config.Resource) {
		r.ShortGroup = "scorecard"
		r.References = config.References{
			"rule_ids": config.Reference{
				TerraformName: "newrelic_scorecard_rule",
			},
		}
	})
}
