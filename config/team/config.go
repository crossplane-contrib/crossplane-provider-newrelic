package team

import "github.com/crossplane/upjet/v2/pkg/config"

// Configure configures individual team resources by adding custom
// ResourceConfigurators.
func Configure(p *config.Provider) {
	p.AddResourceConfigurator("newrelic_team", func(r *config.Resource) {
		r.ShortGroup = "team"
	})

	p.AddResourceConfigurator("newrelic_teams_organization_settings", func(r *config.Resource) {
		r.ShortGroup = "team"
		r.Kind = "OrganizationSettings"
	})
}
