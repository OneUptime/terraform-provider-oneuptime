package shard06

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The data sources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterDataSources("shard06", []OrderedDataSource{
        {Order: 10, New: NewTeamCustomRoleDataSource},
        {Order: 31, New: NewSecurityCaseFeedItemDataSource},
        {Order: 95, New: NewAutomaticResponseActionDataSource},
        {Order: 110, New: NewTraceDropFilterDataSource},
        {Order: 147, New: NewIncidentTeamOwnerDataSource},
        {Order: 160, New: NewFormSsoDataSource},
        {Order: 208, New: NewScheduledMaintenanceOwnerRuleDataSource},
        {Order: 237, New: NewMonitorLabelRuleDataSource},
        {Order: 254, New: NewProxmoxClusterLabelRuleDataSource},
        {Order: 288, New: NewStatusPagePrivateUserDataSource},
        {Order: 299, New: NewWorkflowVersionDataSource},
        {Order: 339, New: NewScheduledMaintenanceTemplateTeamOwnerDataSource},
        {Order: 388, New: NewTelemetryIngestionKeyDataSource},
        {Order: 400, New: NewDashboardPrivateUserDataSource},
        {Order: 441, New: NewNetworkDeviceAutoImportRuleDataSource},
        {Order: 457, New: NewNetworkDeviceLinkDataSource},
        {Order: 472, New: NewOpenstackCloudTeamOwnerDataSource},
        {Order: 473, New: NewDockerSwarmClusterTeamOwnerDataSource},
        {Order: 493, New: NewHostDataSource},
        {Order: 543, New: NewLogDataSource},
        {Order: 576, New: NewOpenstackCloudTeamOwnerLegacyDataSource},
    }, []LegacyDataSourceAlias{
        {Order: 472, Name: "openstack_cloud_team_owner", LegacyName: "open_stack_cloud_team_owner", New: NewOpenstackCloudTeamOwnerDataSource, NewLegacy: NewOpenstackCloudTeamOwnerLegacyDataSource},
    })
}
