package apiaccesskey

import "github.com/crossplane/upjet/v2/pkg/config"

// Configure configures individual resources by adding custom ResourceConfigurators.
func Configure(p *config.Provider) {
	p.AddResourceConfigurator("newrelic_api_access_key", func(r *config.Resource) {
		if s, ok := r.TerraformResource.Schema["key"]; ok {
			s.Sensitive = true
		}
		r.References = config.References{
			"user_id": config.Reference{
				TerraformName: "newrelic_user",
			},
			"owning_team_ids": config.Reference{
				TerraformName: "newrelic_team",
			},
		}
	})
}
