/*
Copyright 2026 Upbound Inc.
*/

//nolint:dupl // Similar structure to registry_cluster.go but for namespaced resources
package config

import (
	// Note(turkenh): we are importing this to embed provider schema document
	_ "embed"

	"github.com/crossplane-contrib/crossplane-provider-newrelic/config/alertcompoundcondition"
	"github.com/crossplane-contrib/crossplane-provider-newrelic/config/alertmutingrule"
	"github.com/crossplane-contrib/crossplane-provider-newrelic/config/alertpolicy"
	"github.com/crossplane-contrib/crossplane-provider-newrelic/config/apiaccesskey"
	"github.com/crossplane-contrib/crossplane-provider-newrelic/config/cloud"
	"github.com/crossplane-contrib/crossplane-provider-newrelic/config/dashboard"
	"github.com/crossplane-contrib/crossplane-provider-newrelic/config/dashboardjson"
	"github.com/crossplane-contrib/crossplane-provider-newrelic/config/federated"
	"github.com/crossplane-contrib/crossplane-provider-newrelic/config/fleet"
	"github.com/crossplane-contrib/crossplane-provider-newrelic/config/group"
	"github.com/crossplane-contrib/crossplane-provider-newrelic/config/logparsingrule"
	"github.com/crossplane-contrib/crossplane-provider-newrelic/config/notebook"
	"github.com/crossplane-contrib/crossplane-provider-newrelic/config/notificationchannel"
	"github.com/crossplane-contrib/crossplane-provider-newrelic/config/notificationdestination"
	"github.com/crossplane-contrib/crossplane-provider-newrelic/config/nrqlalertcondition"
	"github.com/crossplane-contrib/crossplane-provider-newrelic/config/obfuscation"
	"github.com/crossplane-contrib/crossplane-provider-newrelic/config/pipelinecloudrule"
	"github.com/crossplane-contrib/crossplane-provider-newrelic/config/scorecard"
	"github.com/crossplane-contrib/crossplane-provider-newrelic/config/synthetics"
	"github.com/crossplane-contrib/crossplane-provider-newrelic/config/team"
	"github.com/crossplane-contrib/crossplane-provider-newrelic/config/user"
	"github.com/crossplane-contrib/crossplane-provider-newrelic/config/workflow"
	"github.com/crossplane-contrib/crossplane-provider-newrelic/config/workload"

	ujconfig "github.com/crossplane/upjet/v2/pkg/config"
)

// GetProviderNamespaced returns the provider configuration.
// The `generationProvider` argument specifies whether the provider
// configuration is being read for the code generation pipelines.
// In that case, we will only use the JSON schema for generating
// the CRDs.
func GetProviderNamespaced() *ujconfig.Provider {
	pc := ujconfig.NewProvider([]byte(providerSchema), resourcePrefix, modulePath, providerMetadata,
		ujconfig.WithRootGroup("newrelic.m.upbound.io"),
		ujconfig.WithIncludeList(ExternalNameConfigured()),
		ujconfig.WithFeaturesPackage("internal/features"),
		ujconfig.WithDefaultResourceOptions(
			ExternalNameConfigurations(),
		))

	for _, configure := range []func(provider *ujconfig.Provider){
		// add custom config functions
		alertcompoundcondition.Configure,
		alertmutingrule.Configure,
		alertpolicy.Configure,
		apiaccesskey.Configure,
		cloud.Configure,
		notificationchannel.Configure,
		notificationdestination.Configure,
		dashboard.Configure,
		dashboardjson.Configure,
		federated.Configure,
		fleet.Configure,
		group.Configure,
		logparsingrule.Configure,
		notebook.Configure,
		nrqlalertcondition.Configure,
		obfuscation.Configure,
		pipelinecloudrule.Configure,
		scorecard.Configure,
		synthetics.Configure,
		team.Configure,
		user.Configure,
		workflow.Configure,
		workload.Configure,
	} {
		configure(pc)
	}

	pc.ConfigureResources()
	return pc
}
