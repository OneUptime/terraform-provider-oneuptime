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
        {Order: 162, New: NewFormSsoDataSource},
        {Order: 210, New: NewScheduledMaintenanceOwnerRuleDataSource},
        {Order: 239, New: NewMonitorLabelRuleDataSource},
        {Order: 257, New: NewProxmoxClusterLabelRuleDataSource},
        {Order: 292, New: NewStatusPagePrivateUserDataSource},
        {Order: 303, New: NewWorkflowVersionDataSource},
        {Order: 343, New: NewScheduledMaintenanceTemplateTeamOwnerDataSource},
        {Order: 394, New: NewTelemetryIngestionKeyDataSource},
        {Order: 407, New: NewDashboardPrivateUserDataSource},
        {Order: 448, New: NewNetworkDeviceAutoImportRuleDataSource},
        {Order: 464, New: NewNetworkDeviceLinkDataSource},
        {Order: 479, New: NewOpenstackCloudTeamOwnerDataSource},
        {Order: 480, New: NewDockerSwarmClusterTeamOwnerDataSource},
        {Order: 500, New: NewHostDataSource},
        {Order: 551, New: NewLogDataSource},
        {Order: 585, New: NewOpenstackCloudTeamOwnerLegacyDataSource},
    }, []LegacyDataSourceAlias{
        {Order: 479, Name: "openstack_cloud_team_owner", LegacyName: "open_stack_cloud_team_owner", New: NewOpenstackCloudTeamOwnerDataSource, NewLegacy: NewOpenstackCloudTeamOwnerLegacyDataSource},
    })
}
