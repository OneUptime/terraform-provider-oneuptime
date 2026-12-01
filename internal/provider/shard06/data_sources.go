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
        {Order: 289, New: NewStatusPagePrivateUserDataSource},
        {Order: 300, New: NewWorkflowVersionDataSource},
        {Order: 340, New: NewScheduledMaintenanceTemplateTeamOwnerDataSource},
        {Order: 389, New: NewTelemetryIngestionKeyDataSource},
        {Order: 402, New: NewDashboardPrivateUserDataSource},
        {Order: 443, New: NewNetworkDeviceAutoImportRuleDataSource},
        {Order: 459, New: NewNetworkDeviceLinkDataSource},
        {Order: 474, New: NewOpenstackCloudTeamOwnerDataSource},
        {Order: 475, New: NewDockerSwarmClusterTeamOwnerDataSource},
        {Order: 495, New: NewHostDataSource},
        {Order: 545, New: NewLogDataSource},
        {Order: 579, New: NewOpenstackCloudTeamOwnerLegacyDataSource},
    }, []LegacyDataSourceAlias{
        {Order: 474, Name: "openstack_cloud_team_owner", LegacyName: "open_stack_cloud_team_owner", New: NewOpenstackCloudTeamOwnerDataSource, NewLegacy: NewOpenstackCloudTeamOwnerLegacyDataSource},
    })
}
