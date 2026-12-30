package shard06

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The data sources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterDataSources("shard06", []OrderedDataSource{
        {Order: 95, New: NewDashboardPrivateUserDataSource},
        {Order: 160, New: NewDockerSwarmClusterTeamOwnerDataSource},
        {Order: 172, New: NewFormSsoDataSource},
        {Order: 176, New: NewHostDataSource},
        {Order: 214, New: NewIncidentTeamOwnerDataSource},
        {Order: 272, New: NewLogDataSource},
        {Order: 290, New: NewMonitorLabelRuleDataSource},
        {Order: 303, New: NewNetworkDeviceAutoImportRuleDataSource},
        {Order: 307, New: NewNetworkDeviceLinkDataSource},
        {Order: 353, New: NewOpenstackCloudTeamOwnerDataSource},
        {Order: 372, New: NewProxmoxClusterLabelRuleDataSource},
        {Order: 404, New: NewScheduledMaintenanceOwnerRuleDataSource},
        {Order: 413, New: NewScheduledMaintenanceTemplateTeamOwnerDataSource},
        {Order: 414, New: NewAutomaticResponseActionDataSource},
        {Order: 425, New: NewSecurityCaseFeedItemDataSource},
        {Order: 491, New: NewStatusPagePrivateUserDataSource},
        {Order: 509, New: NewTeamCustomRoleDataSource},
        {Order: 519, New: NewTelemetryIngestionKeyDataSource},
        {Order: 524, New: NewTraceDropFilterDataSource},
        {Order: 554, New: NewWorkflowVersionDataSource},
        {Order: 581, New: NewOpenstackCloudTeamOwnerLegacyDataSource},
    }, []LegacyDataSourceAlias{
        {Order: 353, Name: "openstack_cloud_team_owner", LegacyName: "open_stack_cloud_team_owner", New: NewOpenstackCloudTeamOwnerDataSource, NewLegacy: NewOpenstackCloudTeamOwnerLegacyDataSource},
    })
}
