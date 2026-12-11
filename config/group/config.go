package group

import "github.com/crossplane/upjet/v2/pkg/config"

// Configure configures individual resources by adding custom ResourceConfigurators.
func Configure(p *config.Provider) {
	p.AddResourceConfigurator("newrelic_group", func(r *config.Resource) {
		r.ShortGroup = "group"
		r.References = config.References{
			"user_ids": config.Reference{
				TerraformName: "newrelic_user",
			},
		}
	})
}
