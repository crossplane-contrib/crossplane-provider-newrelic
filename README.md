# Provider NewRelic

`crossplane-provider-newrelic` is a [Crossplane](https://crossplane.io/) provider that
is built using [Upjet](https://github.com/crossplane/upjet) code
generation tools and exposes XRM-conformant managed resources for the
New Relic API (wrapping `newrelic/terraform-provider-newrelic` **v3.102.4**).

Both **cluster-scoped** (`*.newrelic.upbound.io`) and **namespaced** (`*.newrelic.m.upbound.io`) managed resources are supported.

## Getting Started

Install the provider by using the following command after changing the image tag
to the [latest release](https://marketplace.upbound.io/providers/crossplane-contrib/crossplane-provider-newrelic):

```console
up ctp provider install crossplane-contrib/crossplane-provider-newrelic:v0.1.0
```

Alternatively, you can use declarative installation:

```yaml
cat <<EOF | kubectl apply -f -
apiVersion: pkg.crossplane.io/v1
kind: Provider
metadata:
  name: provider-newrelic
spec:
  package: xpkg.upbound.io/crossplane-contrib/crossplane-provider-newrelic:v0.1.0
EOF
```

You can see the API reference [here](https://doc.crds.dev/github.com/crossplane-contrib/crossplane-provider-newrelic).

## Authentication

This is documented in [AUTHENTICATION.md](AUTHENTICATION.md).
* [examples/providerconfig/providerconfig.yaml](examples/providerconfig/providerconfig.yaml)
* [examples/providerconfig/secret.yaml.tmpl](examples/providerconfig/secret.yaml.tmpl)

## Supported Resources

All 65 active resources from `newrelic/terraform-provider-newrelic` v3.102.4 are supported in both cluster-scoped (`*.newrelic.upbound.io`) and namespaced (`*.newrelic.m.upbound.io`) variants:

| Terraform Resource | API Group | Kind | Examples |
| --- | --- | --- | --- |
| `newrelic_account_management` | `account.newrelic[.m].upbound.io` | `Management` | [cluster](examples-generated/cluster/account/v1alpha1/management.yaml), [namespaced](examples-generated/namespaced/account/v1alpha1/management.yaml) |
| `newrelic_notification_channel` | `alert.newrelic[.m].upbound.io` | `Channel` | [cluster](examples-generated/cluster/alert/v1alpha1/channel.yaml), [namespaced](examples-generated/namespaced/alert/v1alpha1/channel.yaml) |
| `newrelic_alert_compound_condition` | `alert.newrelic[.m].upbound.io` | `CompoundCondition` | [cluster](examples-generated/cluster/alert/v1alpha1/compoundcondition.yaml), [namespaced](examples-generated/namespaced/alert/v1alpha1/compoundcondition.yaml) |
| `newrelic_notification_destination` | `alert.newrelic[.m].upbound.io` | `Destination` | [cluster](examples-generated/cluster/alert/v1alpha1/destination.yaml), [namespaced](examples-generated/namespaced/alert/v1alpha1/destination.yaml) |
| `newrelic_alert_muting_rule` | `alert.newrelic[.m].upbound.io` | `MutingRule` | [cluster](examples-generated/cluster/alert/v1alpha1/mutingrule.yaml), [namespaced](examples-generated/namespaced/alert/v1alpha1/mutingrule.yaml) |
| `newrelic_alert_policy` | `alert.newrelic[.m].upbound.io` | `Policy` | [cluster](examples-generated/cluster/alert/v1alpha1/policy.yaml), [namespaced](examples-generated/namespaced/alert/v1alpha1/policy.yaml) |
| `newrelic_api_access_key` | `api.newrelic[.m].upbound.io` | `AccessKey` | [example](examples/api/accesskey.yaml) |
| `newrelic_application_settings` | `application.newrelic[.m].upbound.io` | `Settings` | [cluster](examples-generated/cluster/application/v1alpha1/settings.yaml), [namespaced](examples-generated/namespaced/application/v1alpha1/settings.yaml) |
| `newrelic_aws_connection` | `aws.newrelic[.m].upbound.io` | `Connection` | [cluster](examples-generated/cluster/aws/v1alpha1/connection.yaml), [namespaced](examples-generated/namespaced/aws/v1alpha1/connection.yaml) |
| `newrelic_browser_application` | `browser.newrelic[.m].upbound.io` | `Application` | [cluster](examples-generated/cluster/browser/v1alpha1/application.yaml), [namespaced](examples-generated/namespaced/browser/v1alpha1/application.yaml) |
| `newrelic_cardinality_management` | `cardinality.newrelic[.m].upbound.io` | `Management` | [cluster](examples-generated/cluster/cardinality/v1alpha1/management.yaml), [namespaced](examples-generated/namespaced/cardinality/v1alpha1/management.yaml) |
| `newrelic_cloud_aws_eu_sovereign_integrations` | `cloud.newrelic[.m].upbound.io` | `AwsEuSovereignIntegrations` | [cluster](examples-generated/cluster/cloud/v1alpha1/awseusovereignintegrations.yaml), [namespaced](examples-generated/namespaced/cloud/v1alpha1/awseusovereignintegrations.yaml) |
| `newrelic_cloud_aws_eu_sovereign_link_account` | `cloud.newrelic[.m].upbound.io` | `AwsEuSovereignLinkAccount` | [cluster](examples-generated/cluster/cloud/v1alpha1/awseusovereignlinkaccount.yaml), [namespaced](examples-generated/namespaced/cloud/v1alpha1/awseusovereignlinkaccount.yaml) |
| `newrelic_cloud_aws_govcloud_integrations` | `cloud.newrelic[.m].upbound.io` | `AwsGovcloudIntegrations` | [cluster](examples-generated/cluster/cloud/v1alpha1/awsgovcloudintegrations.yaml), [namespaced](examples-generated/namespaced/cloud/v1alpha1/awsgovcloudintegrations.yaml) |
| `newrelic_cloud_aws_govcloud_link_account` | `cloud.newrelic[.m].upbound.io` | `AwsGovcloudLinkAccount` | [cluster](examples-generated/cluster/cloud/v1alpha1/awsgovcloudlinkaccount.yaml), [namespaced](examples-generated/namespaced/cloud/v1alpha1/awsgovcloudlinkaccount.yaml) |
| `newrelic_cloud_aws_integrations` | `cloud.newrelic[.m].upbound.io` | `AwsIntegrations` | [cluster](examples-generated/cluster/cloud/v1alpha1/awsintegrations.yaml), [namespaced](examples-generated/namespaced/cloud/v1alpha1/awsintegrations.yaml) |
| `newrelic_cloud_aws_link_account` | `cloud.newrelic[.m].upbound.io` | `AwsLinkAccount` | [cluster](examples-generated/cluster/cloud/v1alpha1/awslinkaccount.yaml), [namespaced](examples-generated/namespaced/cloud/v1alpha1/awslinkaccount.yaml) |
| `newrelic_cloud_azure_integrations` | `cloud.newrelic[.m].upbound.io` | `AzureIntegrations` | [cluster](examples-generated/cluster/cloud/v1alpha1/azureintegrations.yaml), [namespaced](examples-generated/namespaced/cloud/v1alpha1/azureintegrations.yaml) |
| `newrelic_cloud_azure_link_account` | `cloud.newrelic[.m].upbound.io` | `AzureLinkAccount` | [cluster](examples-generated/cluster/cloud/v1alpha1/azurelinkaccount.yaml), [namespaced](examples-generated/namespaced/cloud/v1alpha1/azurelinkaccount.yaml) |
| `newrelic_cloud_gcp_dm_integrations` | `cloud.newrelic[.m].upbound.io` | `GCPDmIntegrations` | [cluster](examples-generated/cluster/cloud/v1alpha1/gcpdmintegrations.yaml), [namespaced](examples-generated/namespaced/cloud/v1alpha1/gcpdmintegrations.yaml) |
| `newrelic_cloud_gcp_integrations` | `cloud.newrelic[.m].upbound.io` | `GCPIntegrations` | [cluster](examples-generated/cluster/cloud/v1alpha1/gcpintegrations.yaml), [namespaced](examples-generated/namespaced/cloud/v1alpha1/gcpintegrations.yaml) |
| `newrelic_cloud_gcp_link_account` | `cloud.newrelic[.m].upbound.io` | `GCPLinkAccount` | [cluster](examples-generated/cluster/cloud/v1alpha1/gcplinkaccount.yaml), [namespaced](examples-generated/namespaced/cloud/v1alpha1/gcplinkaccount.yaml) |
| `newrelic_cloud_oci_link_account` | `cloud.newrelic[.m].upbound.io` | `OciLinkAccount` | [cluster](examples-generated/cluster/cloud/v1alpha1/ocilinkaccount.yaml), [namespaced](examples-generated/namespaced/cloud/v1alpha1/ocilinkaccount.yaml) |
| `newrelic_one_dashboard` | `dashboard.newrelic[.m].upbound.io` | `Dashboard` | [cluster](examples-generated/cluster/dashboard/v1alpha1/dashboard.yaml), [namespaced](examples-generated/namespaced/dashboard/v1alpha1/dashboard.yaml) |
| `newrelic_one_dashboard_json` | `dashboard.newrelic[.m].upbound.io` | `DashboardJSON` | [cluster](examples-generated/cluster/dashboard/v1alpha1/dashboardjson.yaml), [namespaced](examples-generated/namespaced/dashboard/v1alpha1/dashboardjson.yaml) |
| `newrelic_one_dashboard_raw` | `dashboard.newrelic[.m].upbound.io` | `DashboardRaw` | [cluster](examples-generated/cluster/dashboard/v1alpha1/dashboardraw.yaml), [namespaced](examples-generated/namespaced/dashboard/v1alpha1/dashboardraw.yaml) |
| `newrelic_data_partition_rule` | `data.newrelic[.m].upbound.io` | `PartitionRule` | [cluster](examples-generated/cluster/data/v1alpha1/partitionrule.yaml), [namespaced](examples-generated/namespaced/data/v1alpha1/partitionrule.yaml) |
| `newrelic_entity_tags` | `entity.newrelic[.m].upbound.io` | `Tags` | [cluster](examples-generated/cluster/entity/v1alpha1/tags.yaml), [namespaced](examples-generated/namespaced/entity/v1alpha1/tags.yaml) |
| `newrelic_events_to_metrics_rule` | `events.newrelic[.m].upbound.io` | `ToMetricsRule` | [cluster](examples-generated/cluster/events/v1alpha1/tometricsrule.yaml), [namespaced](examples-generated/namespaced/events/v1alpha1/tometricsrule.yaml) |
| `newrelic_federated_logs_partition` | `federated.newrelic[.m].upbound.io` | `LogsPartition` | [cluster](examples-generated/cluster/federated/v1alpha1/logspartition.yaml), [namespaced](examples-generated/namespaced/federated/v1alpha1/logspartition.yaml) |
| `newrelic_federated_logs_setup` | `federated.newrelic[.m].upbound.io` | `LogsSetup` | [cluster](examples-generated/cluster/federated/v1alpha1/logssetup.yaml), [namespaced](examples-generated/namespaced/federated/v1alpha1/logssetup.yaml) |
| `newrelic_fleet_configuration` | `fleet.newrelic[.m].upbound.io` | `Configuration` | [cluster](examples-generated/cluster/fleet/v1alpha1/configuration.yaml), [namespaced](examples-generated/namespaced/fleet/v1alpha1/configuration.yaml) |
| `newrelic_fleet_deployment` | `fleet.newrelic[.m].upbound.io` | `Deployment` | [cluster](examples-generated/cluster/fleet/v1alpha1/deployment.yaml), [namespaced](examples-generated/namespaced/fleet/v1alpha1/deployment.yaml) |
| `newrelic_fleet` | `fleet.newrelic[.m].upbound.io` | `Fleet` | [cluster](examples-generated/cluster/fleet/v1alpha1/fleet.yaml), [namespaced](examples-generated/namespaced/fleet/v1alpha1/fleet.yaml) |
| `newrelic_fleet_members` | `fleet.newrelic[.m].upbound.io` | `Members` | [cluster](examples-generated/cluster/fleet/v1alpha1/members.yaml), [namespaced](examples-generated/namespaced/fleet/v1alpha1/members.yaml) |
| `newrelic_group` | `group.newrelic[.m].upbound.io` | `Group` | [cluster](examples-generated/cluster/group/v1alpha1/group.yaml), [namespaced](examples-generated/namespaced/group/v1alpha1/group.yaml) |
| `newrelic_key_transaction` | `key.newrelic[.m].upbound.io` | `Transaction` | [cluster](examples-generated/cluster/key/v1alpha1/transaction.yaml), [namespaced](examples-generated/namespaced/key/v1alpha1/transaction.yaml) |
| `newrelic_log_parsing_rule` | `log.newrelic[.m].upbound.io` | `ParsingRule` | [cluster](examples-generated/cluster/log/v1alpha1/parsingrule.yaml), [namespaced](examples-generated/namespaced/log/v1alpha1/parsingrule.yaml) |
| `newrelic_maintenance_window` | `maintenance.newrelic[.m].upbound.io` | `Window` | [cluster](examples-generated/cluster/maintenance/v1alpha1/window.yaml), [namespaced](examples-generated/namespaced/maintenance/v1alpha1/window.yaml) |
| `newrelic_metric_pruning_rule` | `metric.newrelic[.m].upbound.io` | `PruningRule` | [cluster](examples-generated/cluster/metric/v1alpha1/pruningrule.yaml), [namespaced](examples-generated/namespaced/metric/v1alpha1/pruningrule.yaml) |
| `newrelic_monitor_downtime` | `monitor.newrelic[.m].upbound.io` | `Downtime` | [cluster](examples-generated/cluster/monitor/v1alpha1/downtime.yaml), [namespaced](examples-generated/namespaced/monitor/v1alpha1/downtime.yaml) |
| `newrelic_notebook` | `notebook.newrelic[.m].upbound.io` | `Notebook` | [cluster](examples-generated/cluster/notebook/v1alpha1/notebook.yaml), [namespaced](examples-generated/namespaced/notebook/v1alpha1/notebook.yaml) |
| `newrelic_nrql_alert_condition` | `nrql.newrelic[.m].upbound.io` | `AlertCondition` | [cluster](examples-generated/cluster/nrql/v1alpha1/alertcondition.yaml), [namespaced](examples-generated/namespaced/nrql/v1alpha1/alertcondition.yaml) |
| `newrelic_nrql_macro` | `nrql.newrelic[.m].upbound.io` | `Macro` | [cluster](examples-generated/cluster/nrql/v1alpha1/macro.yaml), [namespaced](examples-generated/namespaced/nrql/v1alpha1/macro.yaml) |
| `newrelic_obfuscation_expression` | `obfuscation.newrelic[.m].upbound.io` | `Expression` | [cluster](examples-generated/cluster/obfuscation/v1alpha1/expression.yaml), [namespaced](examples-generated/namespaced/obfuscation/v1alpha1/expression.yaml) |
| `newrelic_obfuscation_rule` | `obfuscation.newrelic[.m].upbound.io` | `Rule` | [cluster](examples-generated/cluster/obfuscation/v1alpha1/rule.yaml), [namespaced](examples-generated/namespaced/obfuscation/v1alpha1/rule.yaml) |
| `newrelic_pathpoint_flow` | `pathpoint.newrelic[.m].upbound.io` | `Flow` | [cluster](examples-generated/cluster/pathpoint/v1alpha1/flow.yaml), [namespaced](examples-generated/namespaced/pathpoint/v1alpha1/flow.yaml) |
| `newrelic_pipeline_cloud_rule` | `pipeline.newrelic[.m].upbound.io` | `CloudRule` | [cluster](examples-generated/cluster/pipeline/v1alpha1/cloudrule.yaml), [namespaced](examples-generated/namespaced/pipeline/v1alpha1/cloudrule.yaml) |
| `newrelic_scorecard_rule` | `scorecard.newrelic[.m].upbound.io` | `Rule` | [cluster](examples-generated/cluster/scorecard/v1alpha1/rule.yaml), [namespaced](examples-generated/namespaced/scorecard/v1alpha1/rule.yaml) |
| `newrelic_scorecard` | `scorecard.newrelic[.m].upbound.io` | `Scorecard` | [cluster](examples-generated/cluster/scorecard/v1alpha1/scorecard.yaml), [namespaced](examples-generated/namespaced/scorecard/v1alpha1/scorecard.yaml) |
| `newrelic_service_level` | `service.newrelic[.m].upbound.io` | `Level` | [cluster](examples-generated/cluster/service/v1alpha1/level.yaml), [namespaced](examples-generated/namespaced/service/v1alpha1/level.yaml) |
| `newrelic_synthetics_broken_links_monitor` | `synthetics.newrelic[.m].upbound.io` | `BrokenLinksMonitor` | [cluster](examples-generated/cluster/synthetics/v1alpha1/brokenlinksmonitor.yaml), [namespaced](examples-generated/namespaced/synthetics/v1alpha1/brokenlinksmonitor.yaml) |
| `newrelic_synthetics_cert_check_monitor` | `synthetics.newrelic[.m].upbound.io` | `CertCheckMonitor` | [cluster](examples-generated/cluster/synthetics/v1alpha1/certcheckmonitor.yaml), [namespaced](examples-generated/namespaced/synthetics/v1alpha1/certcheckmonitor.yaml) |
| `newrelic_synthetics_monitor` | `synthetics.newrelic[.m].upbound.io` | `Monitor` | [cluster](examples-generated/cluster/synthetics/v1alpha1/monitor.yaml), [namespaced](examples-generated/namespaced/synthetics/v1alpha1/monitor.yaml) |
| `newrelic_synthetics_multilocation_alert_condition` | `synthetics.newrelic[.m].upbound.io` | `MultilocationAlertCondition` | [cluster](examples-generated/cluster/synthetics/v1alpha1/multilocationalertcondition.yaml), [namespaced](examples-generated/namespaced/synthetics/v1alpha1/multilocationalertcondition.yaml) |
| `newrelic_synthetics_private_location` | `synthetics.newrelic[.m].upbound.io` | `PrivateLocation` | [cluster](examples-generated/cluster/synthetics/v1alpha1/privatelocation.yaml), [namespaced](examples-generated/namespaced/synthetics/v1alpha1/privatelocation.yaml) |
| `newrelic_synthetics_script_monitor` | `synthetics.newrelic[.m].upbound.io` | `ScriptMonitor` | [cluster](examples-generated/cluster/synthetics/v1alpha1/scriptmonitor.yaml), [namespaced](examples-generated/namespaced/synthetics/v1alpha1/scriptmonitor.yaml) |
| `newrelic_synthetics_secure_credential` | `synthetics.newrelic[.m].upbound.io` | `SecureCredential` | [cluster](examples-generated/cluster/synthetics/v1alpha1/securecredential.yaml), [namespaced](examples-generated/namespaced/synthetics/v1alpha1/securecredential.yaml) |
| `newrelic_synthetics_step_monitor` | `synthetics.newrelic[.m].upbound.io` | `StepMonitor` | [cluster](examples-generated/cluster/synthetics/v1alpha1/stepmonitor.yaml), [namespaced](examples-generated/namespaced/synthetics/v1alpha1/stepmonitor.yaml) |
| `newrelic_teams_organization_settings` | `team.newrelic[.m].upbound.io` | `OrganizationSettings` | [cluster](examples-generated/cluster/team/v1alpha1/organizationsettings.yaml), [namespaced](examples-generated/namespaced/team/v1alpha1/organizationsettings.yaml) |
| `newrelic_team` | `team.newrelic[.m].upbound.io` | `Team` | [cluster](examples-generated/cluster/team/v1alpha1/team.yaml), [namespaced](examples-generated/namespaced/team/v1alpha1/team.yaml) |
| `newrelic_user` | `user.newrelic[.m].upbound.io` | `User` | [cluster](examples-generated/cluster/user/v1alpha1/user.yaml), [namespaced](examples-generated/namespaced/user/v1alpha1/user.yaml) |
| `newrelic_workflow_automation` | `workflow.newrelic[.m].upbound.io` | `Automation` | [example](examples/workflow/automation.yaml) |
| `newrelic_workflow` | `workflow.newrelic[.m].upbound.io` | `Workflow` | [cluster](examples-generated/cluster/workflow/v1alpha1/workflow.yaml), [namespaced](examples-generated/namespaced/workflow/v1alpha1/workflow.yaml) |
| `newrelic_workload` | `workload.newrelic[.m].upbound.io` | `Workload` | [cluster](examples-generated/cluster/workload/v1alpha1/workload.yaml), [namespaced](examples-generated/namespaced/workload/v1alpha1/workload.yaml) |

### Excluded Upstream Resources

The following 7 upstream resources are intentionally excluded:

* `newrelic_nrql_drop_rule`: Reached end-of-life on August 31, 2026 and is no longer functional (use `newrelic_pipeline_cloud_rule` or `newrelic_metric_pruning_rule` instead).
* `newrelic_insights_event`: Write-only one-shot event submission with no-op Read, `RemoveFromState` Delete, random ID, and no importer; not reconcilable as a Crossplane managed resource.
* `newrelic_alert_channel`, `newrelic_alert_condition`, `newrelic_alert_policy_channel`, `newrelic_infra_alert_condition`, `newrelic_synthetics_alert_condition`: Deprecated legacy upstream resources scheduled for removal in the next major release (use `newrelic_notification_destination`, `newrelic_notification_channel`, `newrelic_workflow`, and `newrelic_nrql_alert_condition` instead).

## Upstream Documentation

* https://github.com/newrelic/terraform-provider-newrelic/tree/main/newrelic
* https://github.com/crossplane/upjet

## Developing

Run the full code-generation pipeline:

```console
make generate
```

Run unit tests and linter:

```console
make test
make lint
```

Run against a Kubernetes cluster:

```console
make run
```

Build binary:

```console
make build
```

## Report a Bug

For filing bugs, suggesting improvements, or requesting new features, please
open an [issue](https://github.com/crossplane-contrib/crossplane-provider-newrelic/issues).
