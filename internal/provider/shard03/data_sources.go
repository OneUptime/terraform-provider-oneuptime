package shard03

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The data sources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterDataSources("shard03", []OrderedDataSource{
        {Order: 7, New: NewTeamPermissionDataSource},
        {Order: 59, New: NewDataSecurityAiDecisionDataSource},
        {Order: 60, New: NewDataSecurityScanDataSource},
        {Order: 154, New: NewPostmortemStatusDataSource},
        {Order: 201, New: NewIncidentGroupingRuleDataSource},
        {Order: 204, New: NewIncidentOwnerRuleDataSource},
        {Order: 252, New: NewOpenstackCloudOwnerRuleDataSource},
        {Order: 253, New: NewDockerSwarmClusterOwnerRuleDataSource},
        {Order: 258, New: NewIotFleetLabelRuleDataSource},
        {Order: 266, New: NewVcenterLabelRuleDataSource},
        {Order: 383, New: NewLlmProviderDataSource},
        {Order: 410, New: NewVideoCallConnectionDataSource},
        {Order: 449, New: NewNetworkDeviceDiagnosticDataSource},
        {Order: 499, New: NewCollectorConfigVersionDataSource},
        {Order: 531, New: NewDatabaseUserOwnerDataSource},
        {Order: 562, New: NewOpenstackCloudOwnerRuleLegacyDataSource},
        {Order: 565, New: NewIotFleetLabelRuleLegacyDataSource},
        {Order: 567, New: NewVcenterLabelRuleLegacyDataSource},
    }, []LegacyDataSourceAlias{
        {Order: 252, Name: "openstack_cloud_owner_rule", LegacyName: "open_stack_cloud_owner_rule", New: NewOpenstackCloudOwnerRuleDataSource, NewLegacy: NewOpenstackCloudOwnerRuleLegacyDataSource},
        {Order: 258, Name: "iot_fleet_label_rule", LegacyName: "io_t_fleet_label_rule", New: NewIotFleetLabelRuleDataSource, NewLegacy: NewIotFleetLabelRuleLegacyDataSource},
        {Order: 266, Name: "vcenter_label_rule", LegacyName: "v_center_label_rule", New: NewVcenterLabelRuleDataSource, NewLegacy: NewVcenterLabelRuleLegacyDataSource},
    })
}
