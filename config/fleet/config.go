package fleet

import "github.com/crossplane/upjet/v2/pkg/config"

// Configure configures individual fleet resources by adding custom
// ResourceConfigurators.
func Configure(p *config.Provider) {
	p.AddResourceConfigurator("newrelic_fleet", func(r *config.Resource) {
		r.ShortGroup = "fleet"
	})

	p.AddResourceConfigurator("newrelic_fleet_deployment", func(r *config.Resource) {
		r.References = config.References{
			"fleet_id": config.Reference{
				TerraformName: "newrelic_fleet",
			},
		}
	})

	p.AddResourceConfigurator("newrelic_fleet_members", func(r *config.Resource) {
		r.References = config.References{
			"fleet_id": config.Reference{
				TerraformName: "newrelic_fleet",
			},
		}
	})
}
