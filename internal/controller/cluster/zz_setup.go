/*
Copyright 2026 Upbound Inc.
*/

package controller

import (
	ctrl "sigs.k8s.io/controller-runtime"

	"github.com/crossplane/upjet/v2/pkg/controller"

	management "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/cluster/account/management"
	channel "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/cluster/alert/channel"
	compoundcondition "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/cluster/alert/compoundcondition"
	destination "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/cluster/alert/destination"
	mutingrule "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/cluster/alert/mutingrule"
	policy "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/cluster/alert/policy"
	accesskey "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/cluster/api/accesskey"
	settings "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/cluster/application/settings"
	connection "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/cluster/aws/connection"
	application "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/cluster/browser/application"
	managementcardinality "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/cluster/cardinality/management"
	awseusovereignintegrations "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/cluster/cloud/awseusovereignintegrations"
	awseusovereignlinkaccount "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/cluster/cloud/awseusovereignlinkaccount"
	awsgovcloudintegrations "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/cluster/cloud/awsgovcloudintegrations"
	awsgovcloudlinkaccount "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/cluster/cloud/awsgovcloudlinkaccount"
	awsintegrations "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/cluster/cloud/awsintegrations"
	awslinkaccount "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/cluster/cloud/awslinkaccount"
	azureintegrations "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/cluster/cloud/azureintegrations"
	azurelinkaccount "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/cluster/cloud/azurelinkaccount"
	gcpdmintegrations "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/cluster/cloud/gcpdmintegrations"
	gcpintegrations "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/cluster/cloud/gcpintegrations"
	gcplinkaccount "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/cluster/cloud/gcplinkaccount"
	ocilinkaccount "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/cluster/cloud/ocilinkaccount"
	dashboard "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/cluster/dashboard/dashboard"
	dashboardjson "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/cluster/dashboard/dashboardjson"
	dashboardraw "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/cluster/dashboard/dashboardraw"
	partitionrule "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/cluster/data/partitionrule"
	tags "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/cluster/entity/tags"
	tometricsrule "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/cluster/events/tometricsrule"
	logspartition "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/cluster/federated/logspartition"
	logssetup "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/cluster/federated/logssetup"
	configuration "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/cluster/fleet/configuration"
	deployment "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/cluster/fleet/deployment"
	fleet "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/cluster/fleet/fleet"
	members "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/cluster/fleet/members"
	group "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/cluster/group/group"
	transaction "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/cluster/key/transaction"
	parsingrule "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/cluster/log/parsingrule"
	window "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/cluster/maintenance/window"
	pruningrule "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/cluster/metric/pruningrule"
	downtime "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/cluster/monitor/downtime"
	notebook "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/cluster/notebook/notebook"
	alertcondition "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/cluster/nrql/alertcondition"
	macro "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/cluster/nrql/macro"
	expression "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/cluster/obfuscation/expression"
	rule "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/cluster/obfuscation/rule"
	flow "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/cluster/pathpoint/flow"
	cloudrule "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/cluster/pipeline/cloudrule"
	providerconfig "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/cluster/providerconfig"
	rulescorecard "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/cluster/scorecard/rule"
	scorecard "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/cluster/scorecard/scorecard"
	level "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/cluster/service/level"
	brokenlinksmonitor "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/cluster/synthetics/brokenlinksmonitor"
	certcheckmonitor "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/cluster/synthetics/certcheckmonitor"
	monitor "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/cluster/synthetics/monitor"
	multilocationalertcondition "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/cluster/synthetics/multilocationalertcondition"
	privatelocation "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/cluster/synthetics/privatelocation"
	scriptmonitor "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/cluster/synthetics/scriptmonitor"
	securecredential "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/cluster/synthetics/securecredential"
	stepmonitor "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/cluster/synthetics/stepmonitor"
	organizationsettings "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/cluster/team/organizationsettings"
	team "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/cluster/team/team"
	user "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/cluster/user/user"
	automation "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/cluster/workflow/automation"
	workflow "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/cluster/workflow/workflow"
	workload "github.com/crossplane-contrib/crossplane-provider-newrelic/internal/controller/cluster/workload/workload"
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
