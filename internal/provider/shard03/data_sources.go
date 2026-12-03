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
        {Order: 254, New: NewOpenstackCloudOwnerRuleDataSource},
        {Order: 255, New: NewDockerSwarmClusterOwnerRuleDataSource},
        {Order: 260, New: NewIotFleetLabelRuleDataSource},
        {Order: 268, New: NewVcenterLabelRuleDataSource},
        {Order: 385, New: NewLlmProviderDataSource},
        {Order: 412, New: NewVideoCallConnectionDataSource},
        {Order: 451, New: NewNetworkDeviceDiagnosticDataSource},
        {Order: 501, New: NewCollectorConfigVersionDataSource},
        {Order: 533, New: NewDatabaseUserOwnerDataSource},
        {Order: 564, New: NewOpenstackCloudOwnerRuleLegacyDataSource},
        {Order: 567, New: NewIotFleetLabelRuleLegacyDataSource},
        {Order: 569, New: NewVcenterLabelRuleLegacyDataSource},
    }, []LegacyDataSourceAlias{
        {Order: 254, Name: "openstack_cloud_owner_rule", LegacyName: "open_stack_cloud_owner_rule", New: NewOpenstackCloudOwnerRuleDataSource, NewLegacy: NewOpenstackCloudOwnerRuleLegacyDataSource},
        {Order: 260, Name: "iot_fleet_label_rule", LegacyName: "io_t_fleet_label_rule", New: NewIotFleetLabelRuleDataSource, NewLegacy: NewIotFleetLabelRuleLegacyDataSource},
        {Order: 268, Name: "vcenter_label_rule", LegacyName: "v_center_label_rule", New: NewVcenterLabelRuleDataSource, NewLegacy: NewVcenterLabelRuleLegacyDataSource},
    })
}
