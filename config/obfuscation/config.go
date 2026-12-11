package obfuscation

import "github.com/crossplane/upjet/v2/pkg/config"

// Configure configures individual resources by adding custom ResourceConfigurators.
func Configure(p *config.Provider) {
	p.AddResourceConfigurator("newrelic_obfuscation_rule", func(r *config.Resource) {
		r.References = config.References{
			"action.expression_id": config.Reference{
				TerraformName: "newrelic_obfuscation_expression",
			},
		}
	})
}
