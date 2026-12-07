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
        {Order: 256, New: NewProxmoxClusterLabelRuleDataSource},
        {Order: 291, New: NewStatusPagePrivateUserDataSource},
        {Order: 302, New: NewWorkflowVersionDataSource},
        {Order: 342, New: NewScheduledMaintenanceTemplateTeamOwnerDataSource},
        {Order: 393, New: NewTelemetryIngestionKeyDataSource},
        {Order: 406, New: NewDashboardPrivateUserDataSource},
        {Order: 447, New: NewNetworkDeviceAutoImportRuleDataSource},
        {Order: 463, New: NewNetworkDeviceLinkDataSource},
        {Order: 478, New: NewOpenstackCloudTeamOwnerDataSource},
        {Order: 479, New: NewDockerSwarmClusterTeamOwnerDataSource},
        {Order: 499, New: NewHostDataSource},
        {Order: 549, New: NewLogDataSource},
        {Order: 583, New: NewOpenstackCloudTeamOwnerLegacyDataSource},
    }, []LegacyDataSourceAlias{
        {Order: 478, Name: "openstack_cloud_team_owner", LegacyName: "open_stack_cloud_team_owner", New: NewOpenstackCloudTeamOwnerDataSource, NewLegacy: NewOpenstackCloudTeamOwnerLegacyDataSource},
    })
}
