/*
Copyright 2026 Upbound Inc.
*/

package config

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/crossplane/upjet/v2/pkg/config"
	"github.com/pkg/errors"
)

// TODO: Inject account_id on Channel, Destination, alert condition, drop rule
// NR - please add ID in destination in the UI

// ExternalNameConfigs contains all external name configurations for this
// provider.
//
// Excluded upstream resources (7 of 72):
//   - newrelic_nrql_drop_rule: reached EOL on August 31, 2026 and is no longer functional
//     (replaced by newrelic_pipeline_cloud_rule and newrelic_metric_pruning_rule).
//   - newrelic_insights_event: write-only one-shot event submission with no-op Read,
//     RemoveFromState Delete, random ID, and no importer; not reconcilable by Crossplane.
//   - newrelic_alert_channel, newrelic_alert_condition, newrelic_alert_policy_channel,
//     newrelic_infra_alert_condition, newrelic_synthetics_alert_condition: deprecated
//     legacy upstream resources scheduled for removal in the next major release
//     (replaced by newrelic_notification_destination, newrelic_notification_channel,
//     newrelic_workflow, and newrelic_nrql_alert_condition).
var ExternalNameConfigs = map[string]config.ExternalName{
	// Import requires using a randomly generated ID from provider: nl-2e21sda
	"newrelic_account_management":                       config.IdentifierFromProvider,
	"newrelic_alert_compound_condition":                 config.IdentifierFromProvider,
	"newrelic_alert_muting_rule":                        config.IdentifierFromProvider,
	"newrelic_alert_policy":                             configAlertPolicy(),
	"newrelic_api_access_key":                           config.IdentifierFromProvider,
	"newrelic_application_settings":                     config.IdentifierFromProvider,
	"newrelic_aws_connection":                           config.IdentifierFromProvider,
	"newrelic_browser_application":                      config.IdentifierFromProvider,
	"newrelic_cardinality_management":                   config.IdentifierFromProvider,
	"newrelic_cloud_aws_eu_sovereign_integrations":      config.IdentifierFromProvider,
	"newrelic_cloud_aws_eu_sovereign_link_account":      config.IdentifierFromProvider,
	"newrelic_cloud_aws_govcloud_integrations":          config.IdentifierFromProvider,
	"newrelic_cloud_aws_govcloud_link_account":          config.IdentifierFromProvider,
	"newrelic_cloud_aws_integrations":                   config.IdentifierFromProvider,
	"newrelic_cloud_aws_link_account":                   config.IdentifierFromProvider,
	"newrelic_cloud_azure_integrations":                 config.IdentifierFromProvider,
	"newrelic_cloud_azure_link_account":                 config.IdentifierFromProvider,
	"newrelic_cloud_gcp_dm_integrations":                config.IdentifierFromProvider,
	"newrelic_cloud_gcp_integrations":                   config.IdentifierFromProvider,
	"newrelic_cloud_gcp_link_account":                   config.IdentifierFromProvider,
	"newrelic_cloud_oci_link_account":                   config.IdentifierFromProvider,
	"newrelic_data_partition_rule":                      config.IdentifierFromProvider,
	"newrelic_entity_tags":                              config.IdentifierFromProvider,
	"newrelic_events_to_metrics_rule":                   config.IdentifierFromProvider,
	"newrelic_federated_logs_partition":                 config.IdentifierFromProvider,
	"newrelic_federated_logs_setup":                     config.IdentifierFromProvider,
	"newrelic_fleet":                                    config.IdentifierFromProvider,
	"newrelic_fleet_configuration":                      config.IdentifierFromProvider,
	"newrelic_fleet_deployment":                         config.IdentifierFromProvider,
	"newrelic_fleet_members":                            config.IdentifierFromProvider,
	"newrelic_group":                                    config.IdentifierFromProvider,
	"newrelic_key_transaction":                          config.IdentifierFromProvider,
	"newrelic_log_parsing_rule":                         config.IdentifierFromProvider,
	"newrelic_maintenance_window":                       config.IdentifierFromProvider,
	"newrelic_metric_pruning_rule":                      config.IdentifierFromProvider,
	"newrelic_monitor_downtime":                         config.IdentifierFromProvider,
	"newrelic_notebook":                                 config.IdentifierFromProvider,
	"newrelic_notification_channel":                     config.IdentifierFromProvider,
	"newrelic_notification_destination":                 config.IdentifierFromProvider,
	"newrelic_nrql_alert_condition":                     configNrqAlertCondition(),
	"newrelic_nrql_macro":                               config.IdentifierFromProvider,
	"newrelic_obfuscation_expression":                   config.IdentifierFromProvider,
	"newrelic_obfuscation_rule":                         config.IdentifierFromProvider,
	"newrelic_one_dashboard":                            configDashboard(),
	"newrelic_one_dashboard_json":                       config.IdentifierFromProvider,
	"newrelic_one_dashboard_raw":                        config.IdentifierFromProvider,
	"newrelic_pathpoint_flow":                           config.IdentifierFromProvider,
	"newrelic_pipeline_cloud_rule":                      config.IdentifierFromProvider,
	"newrelic_scorecard":                                config.IdentifierFromProvider,
	"newrelic_scorecard_rule":                           config.IdentifierFromProvider,
	"newrelic_service_level":                            config.IdentifierFromProvider,
	"newrelic_synthetics_broken_links_monitor":          config.IdentifierFromProvider,
	"newrelic_synthetics_cert_check_monitor":            config.IdentifierFromProvider,
	"newrelic_synthetics_monitor":                       config.IdentifierFromProvider,
	"newrelic_synthetics_multilocation_alert_condition": config.IdentifierFromProvider,
	"newrelic_synthetics_private_location":              config.IdentifierFromProvider,
	"newrelic_synthetics_script_monitor":                config.IdentifierFromProvider,
	"newrelic_synthetics_secure_credential":             config.IdentifierFromProvider,
	"newrelic_synthetics_step_monitor":                  config.IdentifierFromProvider,
	"newrelic_team":                                     config.IdentifierFromProvider,
	"newrelic_teams_organization_settings":              config.IdentifierFromProvider,
	"newrelic_user":                                     config.IdentifierFromProvider,
	"newrelic_workflow":                                 config.IdentifierFromProvider,
	"newrelic_workflow_automation":                      config.IdentifierFromProvider,
	"newrelic_workload":                                 config.IdentifierFromProvider,
}

// ExternalNameConfigurations applies all external name configs listed in the
// table ExternalNameConfigs and sets the version of those resources to v1beta1
// assuming they will be tested.
func ExternalNameConfigurations() config.ResourceOption {
	return func(r *config.Resource) {
		if e, ok := ExternalNameConfigs[r.Name]; ok {
			r.ExternalName = e
		}
	}
}

// ExternalNameConfigured returns the list of all resources whose external name
// is configured manually.
func ExternalNameConfigured() []string {
	l := make([]string, len(ExternalNameConfigs))
	i := 0
	for name := range ExternalNameConfigs {
		// $ is added to match the exact string since the format is regex.
		l[i] = name + "$"
		i++
	}
	return l
}

// See - https://registry.terraform.io/providers/newrelic/newrelic/latest/docs/resources/alert_policy#import
// Alert policies can be imported using a composite ID of <id>:<account_id>,
// where account_id is the account number scoped to the alert policy resource.
//
//nolint:dupl // Similar structure to other external name configs but with unique ID format
func configAlertPolicy() config.ExternalName {
	e := config.IdentifierFromProvider

	// Gets the policy id as the external-name even though terraform internal uses policy_id:account_id
	e.GetExternalNameFn = func(tfstate map[string]interface{}) (string, error) {
		id, ok := tfstate["id"]
		if !ok {
			return "", errors.New("unable to get id from tfstate")
		}
		idStr, ok := id.(string)
		if !ok {
			return "", errors.New("Can't format id from tfstate as string")
		}
		// <id>:<account_id>
		words := strings.Split(idStr, ":")
		return words[0], nil
	}

	e.GetIDFn = func(_ context.Context, externalName string, parameters map[string]interface{}, _ map[string]interface{}) (string, error) {
		// Using a stub value to pass validation.
		if len(externalName) == 0 {
			return "", nil
		}

		accountID, ok := parameters["account_id"]
		if !ok {
			return "", errors.New("Can't get account_id from alert policy")
		}
		accountIDStr := strconv.FormatFloat(accountID.(float64), 'f', 0, 64)

		// <id>:<account_id>
		return fmt.Sprintf("%s:%s", externalName, accountIDStr), nil
	}
	return e
}

// See - https://registry.terraform.io/providers/newrelic/newrelic/latest/docs/resources/nrql_alert_condition#import
// NRQL alert conditions can be imported using a composite ID of <policy_id>:<condition_id>, e.g.
//
//nolint:dupl // Similar structure to other external name configs but with unique ID format
func configNrqAlertCondition() config.ExternalName {
	e := config.IdentifierFromProvider

	// Gets the condition id as the external-name even though terraform internal uses <policy_id>:<condition_id>:<conditionType>
	e.GetExternalNameFn = func(tfstate map[string]interface{}) (string, error) {
		id, ok := tfstate["id"]
		if !ok {
			return "", errors.New("unable to get id from tfstate")
		}
		idStr, ok := id.(string)
		if !ok {
			return "", errors.New("Can't format id from tfstate as string")
		}
		// <policy_id>:<condition_id>
		words := strings.Split(idStr, ":")
		return words[1], nil
	}

	// See - https://registry.terraform.io/providers/newrelic/newrelic/latest/docs/resources/nrql_alert_condition#import
	// Formats the condition id as <policy_id>:<condition_id>
	e.GetIDFn = func(_ context.Context, externalName string, parameters map[string]interface{}, _ map[string]interface{}) (string, error) {
		// Using a stub value to pass validation.
		if len(externalName) == 0 {
			return "", nil
		}

		policyID, ok := parameters["policy_id"]
		if !ok {
			return "", errors.New("Can't get policy_id from nrql alert condition")
		}
		policyIDStr := strconv.FormatFloat(policyID.(float64), 'f', 0, 64)

		// <policy_id>:<condition_id>
		return fmt.Sprintf("%s:%s", policyIDStr, externalName), nil
	}
	return e
}

// See - https://registry.terraform.io/providers/newrelic/newrelic/latest/docs/resources/one_dashboard#import
func configDashboard() config.ExternalName {
	e := config.IdentifierFromProvider
	e.GetExternalNameFn = func(tfstate map[string]interface{}) (string, error) {
		id, ok := tfstate["id"]
		if !ok {
			return "", errors.New("unable to get id from tfstate")
		}
		idStr, ok := id.(string)
		if !ok {
			return "", errors.New("Can't format id from tfstate as string")
		}
		return idStr, nil
	}
	return e
}
