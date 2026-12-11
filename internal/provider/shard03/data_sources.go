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
        {Order: 203, New: NewIncidentGroupingRuleDataSource},
        {Order: 206, New: NewIncidentOwnerRuleDataSource},
        {Order: 255, New: NewOpenstackCloudOwnerRuleDataSource},
        {Order: 256, New: NewDockerSwarmClusterOwnerRuleDataSource},
        {Order: 261, New: NewIotFleetLabelRuleDataSource},
        {Order: 269, New: NewVcenterLabelRuleDataSource},
        {Order: 388, New: NewLlmProviderDataSource},
        {Order: 415, New: NewVideoCallConnectionDataSource},
        {Order: 454, New: NewNetworkDeviceDiagnosticDataSource},
        {Order: 505, New: NewCollectorConfigVersionDataSource},
        {Order: 537, New: NewDatabaseUserOwnerDataSource},
        {Order: 568, New: NewOpenstackCloudOwnerRuleLegacyDataSource},
        {Order: 571, New: NewIotFleetLabelRuleLegacyDataSource},
        {Order: 573, New: NewVcenterLabelRuleLegacyDataSource},
    }, []LegacyDataSourceAlias{
        {Order: 255, Name: "openstack_cloud_owner_rule", LegacyName: "open_stack_cloud_owner_rule", New: NewOpenstackCloudOwnerRuleDataSource, NewLegacy: NewOpenstackCloudOwnerRuleLegacyDataSource},
        {Order: 261, Name: "iot_fleet_label_rule", LegacyName: "io_t_fleet_label_rule", New: NewIotFleetLabelRuleDataSource, NewLegacy: NewIotFleetLabelRuleLegacyDataSource},
        {Order: 269, Name: "vcenter_label_rule", LegacyName: "v_center_label_rule", New: NewVcenterLabelRuleDataSource, NewLegacy: NewVcenterLabelRuleLegacyDataSource},
    })
}
