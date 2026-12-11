package federated

import "github.com/crossplane/upjet/v2/pkg/config"

// Configure configures individual federated log resources by adding custom
// ResourceConfigurators.
func Configure(p *config.Provider) {
	p.AddResourceConfigurator("newrelic_federated_logs_partition", func(r *config.Resource) {
		r.References = config.References{
			"setup_id": config.Reference{
				TerraformName: "newrelic_federated_logs_setup",
			},
		}
	})

	p.AddResourceConfigurator("newrelic_federated_logs_setup", func(r *config.Resource) {
		r.References = config.References{
			"forwarder.pipeline_control.fleet_id": config.Reference{
				TerraformName: "newrelic_fleet",
			},
			"storage.data_ingest_connection_id": config.Reference{
				TerraformName: "newrelic_aws_connection",
			},
			"storage.query_connection_id": config.Reference{
				TerraformName: "newrelic_aws_connection",
			},
		}
	})
}
