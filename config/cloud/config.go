package cloud

import "github.com/crossplane/upjet/v2/pkg/config"

// Configure configures individual cloud integration resources by adding custom
// ResourceConfigurators.
func Configure(p *config.Provider) {
	integrations := map[string]string{
		"newrelic_cloud_aws_eu_sovereign_integrations": "newrelic_cloud_aws_eu_sovereign_link_account",
		"newrelic_cloud_aws_govcloud_integrations":     "newrelic_cloud_aws_govcloud_link_account",
		"newrelic_cloud_aws_integrations":              "newrelic_cloud_aws_link_account",
		"newrelic_cloud_azure_integrations":            "newrelic_cloud_azure_link_account",
		"newrelic_cloud_gcp_dm_integrations":           "newrelic_cloud_gcp_link_account",
		"newrelic_cloud_gcp_integrations":              "newrelic_cloud_gcp_link_account",
	}

	for integrationResource, linkAccountResource := range integrations {
		target := linkAccountResource
		p.AddResourceConfigurator(integrationResource, func(r *config.Resource) {
			r.References = config.References{
				"linked_account_id": config.Reference{
					TerraformName: target,
				},
			}
		})
	}
}
