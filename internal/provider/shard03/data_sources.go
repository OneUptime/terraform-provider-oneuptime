package shard03

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The data sources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterDataSources("shard03", []OrderedDataSource{
        {Order: 118, New: NewDataSecurityAiDecisionDataSource},
        {Order: 129, New: NewDataSecurityScanDataSource},
        {Order: 147, New: NewDatabaseUserOwnerDataSource},
        {Order: 159, New: NewDockerSwarmClusterOwnerRuleDataSource},
        {Order: 178, New: NewCollectorConfigVersionDataSource},
        {Order: 203, New: NewIncidentGroupingRuleDataSource},
        {Order: 212, New: NewIncidentOwnerRuleDataSource},
        {Order: 218, New: NewPostmortemStatusDataSource},
        {Order: 249, New: NewIotFleetLabelRuleDataSource},
        {Order: 265, New: NewLlmProviderDataSource},
        {Order: 304, New: NewNetworkDeviceDiagnosticDataSource},
        {Order: 352, New: NewOpenstackCloudOwnerRuleDataSource},
        {Order: 514, New: NewTeamPermissionDataSource},
        {Order: 536, New: NewVideoCallConnectionDataSource},
        {Order: 541, New: NewVcenterLabelRuleDataSource},
        {Order: 570, New: NewIotFleetLabelRuleLegacyDataSource},
        {Order: 580, New: NewOpenstackCloudOwnerRuleLegacyDataSource},
        {Order: 589, New: NewVcenterLabelRuleLegacyDataSource},
    }, []LegacyDataSourceAlias{
        {Order: 249, Name: "iot_fleet_label_rule", LegacyName: "io_t_fleet_label_rule", New: NewIotFleetLabelRuleDataSource, NewLegacy: NewIotFleetLabelRuleLegacyDataSource},
        {Order: 352, Name: "openstack_cloud_owner_rule", LegacyName: "open_stack_cloud_owner_rule", New: NewOpenstackCloudOwnerRuleDataSource, NewLegacy: NewOpenstackCloudOwnerRuleLegacyDataSource},
        {Order: 541, Name: "vcenter_label_rule", LegacyName: "v_center_label_rule", New: NewVcenterLabelRuleDataSource, NewLegacy: NewVcenterLabelRuleLegacyDataSource},
    })
}
