/*
Copyright 2026 Upbound Inc.
*/

package controller

import (
	ctrl "sigs.k8s.io/controller-runtime"

	"github.com/crossplane/upjet/v2/pkg/controller"

	management "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/namespaced/account/management"
	channel "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/namespaced/alert/channel"
	compoundcondition "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/namespaced/alert/compoundcondition"
	destination "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/namespaced/alert/destination"
	mutingrule "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/namespaced/alert/mutingrule"
	policy "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/namespaced/alert/policy"
	accesskey "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/namespaced/api/accesskey"
	settings "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/namespaced/application/settings"
	connection "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/namespaced/aws/connection"
	application "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/namespaced/browser/application"
	managementcardinality "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/namespaced/cardinality/management"
	awseusovereignintegrations "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/namespaced/cloud/awseusovereignintegrations"
	awseusovereignlinkaccount "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/namespaced/cloud/awseusovereignlinkaccount"
	awsgovcloudintegrations "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/namespaced/cloud/awsgovcloudintegrations"
	awsgovcloudlinkaccount "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/namespaced/cloud/awsgovcloudlinkaccount"
	awsintegrations "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/namespaced/cloud/awsintegrations"
	awslinkaccount "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/namespaced/cloud/awslinkaccount"
	azureintegrations "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/namespaced/cloud/azureintegrations"
	azurelinkaccount "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/namespaced/cloud/azurelinkaccount"
	gcpdmintegrations "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/namespaced/cloud/gcpdmintegrations"
	gcpintegrations "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/namespaced/cloud/gcpintegrations"
	gcplinkaccount "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/namespaced/cloud/gcplinkaccount"
	ocilinkaccount "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/namespaced/cloud/ocilinkaccount"
	dashboard "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/namespaced/dashboard/dashboard"
	dashboardjson "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/namespaced/dashboard/dashboardjson"
	dashboardraw "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/namespaced/dashboard/dashboardraw"
	partitionrule "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/namespaced/data/partitionrule"
	tags "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/namespaced/entity/tags"
	tometricsrule "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/namespaced/events/tometricsrule"
	logspartition "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/namespaced/federated/logspartition"
	logssetup "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/namespaced/federated/logssetup"
	configuration "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/namespaced/fleet/configuration"
	deployment "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/namespaced/fleet/deployment"
	fleet "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/namespaced/fleet/fleet"
	members "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/namespaced/fleet/members"
	group "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/namespaced/group/group"
	transaction "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/namespaced/key/transaction"
	parsingrule "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/namespaced/log/parsingrule"
	window "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/namespaced/maintenance/window"
	pruningrule "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/namespaced/metric/pruningrule"
	downtime "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/namespaced/monitor/downtime"
	notebook "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/namespaced/notebook/notebook"
	alertcondition "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/namespaced/nrql/alertcondition"
	macro "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/namespaced/nrql/macro"
	expression "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/namespaced/obfuscation/expression"
	rule "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/namespaced/obfuscation/rule"
	flow "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/namespaced/pathpoint/flow"
	cloudrule "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/namespaced/pipeline/cloudrule"
	providerconfig "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/namespaced/providerconfig"
	rulescorecard "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/namespaced/scorecard/rule"
	scorecard "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/namespaced/scorecard/scorecard"
	level "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/namespaced/service/level"
	brokenlinksmonitor "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/namespaced/synthetics/brokenlinksmonitor"
	certcheckmonitor "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/namespaced/synthetics/certcheckmonitor"
	monitor "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/namespaced/synthetics/monitor"
	multilocationalertcondition "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/namespaced/synthetics/multilocationalertcondition"
	privatelocation "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/namespaced/synthetics/privatelocation"
	scriptmonitor "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/namespaced/synthetics/scriptmonitor"
	securecredential "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/namespaced/synthetics/securecredential"
	stepmonitor "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/namespaced/synthetics/stepmonitor"
	organizationsettings "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/namespaced/team/organizationsettings"
	team "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/namespaced/team/team"
	user "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/namespaced/user/user"
	automation "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/namespaced/workflow/automation"
	workflow "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/namespaced/workflow/workflow"
	workload "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/namespaced/workload/workload"
)

// Setup creates all controllers with the supplied logger and adds them to
// the supplied manager.
func Setup(mgr ctrl.Manager, o controller.Options) error {
	for _, setup := range []func(ctrl.Manager, controller.Options) error{
		management.Setup,
		channel.Setup,
		compoundcondition.Setup,
		destination.Setup,
		mutingrule.Setup,
		policy.Setup,
		accesskey.Setup,
		settings.Setup,
		connection.Setup,
		application.Setup,
		managementcardinality.Setup,
		awseusovereignintegrations.Setup,
		awseusovereignlinkaccount.Setup,
		awsgovcloudintegrations.Setup,
		awsgovcloudlinkaccount.Setup,
		awsintegrations.Setup,
		awslinkaccount.Setup,
		azureintegrations.Setup,
		azurelinkaccount.Setup,
		gcpdmintegrations.Setup,
		gcpintegrations.Setup,
		gcplinkaccount.Setup,
		ocilinkaccount.Setup,
		dashboard.Setup,
		dashboardjson.Setup,
		dashboardraw.Setup,
		partitionrule.Setup,
		tags.Setup,
		tometricsrule.Setup,
		logspartition.Setup,
		logssetup.Setup,
		configuration.Setup,
		deployment.Setup,
		fleet.Setup,
		members.Setup,
		group.Setup,
		transaction.Setup,
		parsingrule.Setup,
		window.Setup,
		pruningrule.Setup,
		downtime.Setup,
		notebook.Setup,
		alertcondition.Setup,
		macro.Setup,
		expression.Setup,
		rule.Setup,
		flow.Setup,
		cloudrule.Setup,
		providerconfig.Setup,
		rulescorecard.Setup,
		scorecard.Setup,
		level.Setup,
		brokenlinksmonitor.Setup,
		certcheckmonitor.Setup,
		monitor.Setup,
		multilocationalertcondition.Setup,
		privatelocation.Setup,
		scriptmonitor.Setup,
		securecredential.Setup,
		stepmonitor.Setup,
		organizationsettings.Setup,
		team.Setup,
		user.Setup,
		automation.Setup,
		workflow.Setup,
		workload.Setup,
	} {
		if err := setup(mgr, o); err != nil {
			return err
		}
	}
	return nil
}

// SetupGated creates all controllers with the supplied logger and adds them to
// the supplied manager gated.
func SetupGated(mgr ctrl.Manager, o controller.Options) error {
	for _, setup := range []func(ctrl.Manager, controller.Options) error{
		management.SetupGated,
		channel.SetupGated,
		compoundcondition.SetupGated,
		destination.SetupGated,
		mutingrule.SetupGated,
		policy.SetupGated,
		accesskey.SetupGated,
		settings.SetupGated,
		connection.SetupGated,
		application.SetupGated,
		managementcardinality.SetupGated,
		awseusovereignintegrations.SetupGated,
		awseusovereignlinkaccount.SetupGated,
		awsgovcloudintegrations.SetupGated,
		awsgovcloudlinkaccount.SetupGated,
		awsintegrations.SetupGated,
		awslinkaccount.SetupGated,
		azureintegrations.SetupGated,
		azurelinkaccount.SetupGated,
		gcpdmintegrations.SetupGated,
		gcpintegrations.SetupGated,
		gcplinkaccount.SetupGated,
		ocilinkaccount.SetupGated,
		dashboard.SetupGated,
		dashboardjson.SetupGated,
		dashboardraw.SetupGated,
		partitionrule.SetupGated,
		tags.SetupGated,
		tometricsrule.SetupGated,
		logspartition.SetupGated,
		logssetup.SetupGated,
		configuration.SetupGated,
		deployment.SetupGated,
		fleet.SetupGated,
		members.SetupGated,
		group.SetupGated,
		transaction.SetupGated,
		parsingrule.SetupGated,
		window.SetupGated,
		pruningrule.SetupGated,
		downtime.SetupGated,
		notebook.SetupGated,
		alertcondition.SetupGated,
		macro.SetupGated,
		expression.SetupGated,
		rule.SetupGated,
		flow.SetupGated,
		cloudrule.SetupGated,
		providerconfig.SetupGated,
		rulescorecard.SetupGated,
		scorecard.SetupGated,
		level.SetupGated,
		brokenlinksmonitor.SetupGated,
		certcheckmonitor.SetupGated,
		monitor.SetupGated,
		multilocationalertcondition.SetupGated,
		privatelocation.SetupGated,
		scriptmonitor.SetupGated,
		securecredential.SetupGated,
		stepmonitor.SetupGated,
		organizationsettings.SetupGated,
		team.SetupGated,
		user.SetupGated,
		automation.SetupGated,
		workflow.SetupGated,
		workload.SetupGated,
	} {
		if err := setup(mgr, o); err != nil {
			return err
		}
	}
	return nil
}

// SetupWebhookWithManager registers conversion webhooks for all resource kinds in the group.
func SetupWebhookWithManager(mgr ctrl.Manager) error {
	for _, setup := range []func(ctrl.Manager) error{
		management.SetupWebhookWithManager,
		channel.SetupWebhookWithManager,
		compoundcondition.SetupWebhookWithManager,
		destination.SetupWebhookWithManager,
		mutingrule.SetupWebhookWithManager,
		policy.SetupWebhookWithManager,
		accesskey.SetupWebhookWithManager,
		settings.SetupWebhookWithManager,
		connection.SetupWebhookWithManager,
		application.SetupWebhookWithManager,
		managementcardinality.SetupWebhookWithManager,
		awseusovereignintegrations.SetupWebhookWithManager,
		awseusovereignlinkaccount.SetupWebhookWithManager,
		awsgovcloudintegrations.SetupWebhookWithManager,
		awsgovcloudlinkaccount.SetupWebhookWithManager,
		awsintegrations.SetupWebhookWithManager,
		awslinkaccount.SetupWebhookWithManager,
		azureintegrations.SetupWebhookWithManager,
		azurelinkaccount.SetupWebhookWithManager,
		gcpdmintegrations.SetupWebhookWithManager,
		gcpintegrations.SetupWebhookWithManager,
		gcplinkaccount.SetupWebhookWithManager,
		ocilinkaccount.SetupWebhookWithManager,
		dashboard.SetupWebhookWithManager,
		dashboardjson.SetupWebhookWithManager,
		dashboardraw.SetupWebhookWithManager,
		partitionrule.SetupWebhookWithManager,
		tags.SetupWebhookWithManager,
		tometricsrule.SetupWebhookWithManager,
		logspartition.SetupWebhookWithManager,
		logssetup.SetupWebhookWithManager,
		configuration.SetupWebhookWithManager,
		deployment.SetupWebhookWithManager,
		fleet.SetupWebhookWithManager,
		members.SetupWebhookWithManager,
		group.SetupWebhookWithManager,
		transaction.SetupWebhookWithManager,
		parsingrule.SetupWebhookWithManager,
		window.SetupWebhookWithManager,
		pruningrule.SetupWebhookWithManager,
		downtime.SetupWebhookWithManager,
		notebook.SetupWebhookWithManager,
		alertcondition.SetupWebhookWithManager,
		macro.SetupWebhookWithManager,
		expression.SetupWebhookWithManager,
		rule.SetupWebhookWithManager,
		flow.SetupWebhookWithManager,
		cloudrule.SetupWebhookWithManager,
		providerconfig.SetupWebhookWithManager,
		rulescorecard.SetupWebhookWithManager,
		scorecard.SetupWebhookWithManager,
		level.SetupWebhookWithManager,
		brokenlinksmonitor.SetupWebhookWithManager,
		certcheckmonitor.SetupWebhookWithManager,
		monitor.SetupWebhookWithManager,
		multilocationalertcondition.SetupWebhookWithManager,
		privatelocation.SetupWebhookWithManager,
		scriptmonitor.SetupWebhookWithManager,
		securecredential.SetupWebhookWithManager,
		stepmonitor.SetupWebhookWithManager,
		organizationsettings.SetupWebhookWithManager,
		team.SetupWebhookWithManager,
		user.SetupWebhookWithManager,
		automation.SetupWebhookWithManager,
		workflow.SetupWebhookWithManager,
		workload.SetupWebhookWithManager,
	} {
		if err := setup(mgr); err != nil {
			return err
		}
	}
	return nil
}
