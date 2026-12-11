package workload

import "github.com/crossplane/upjet/v2/pkg/config"

// Configure configures individual resources by adding custom ResourceConfigurators.
func Configure(p *config.Provider) {
	p.AddResourceConfigurator("newrelic_workload", func(r *config.Resource) {
		r.ShortGroup = "workload"
	})
}
