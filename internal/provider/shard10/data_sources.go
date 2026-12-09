package shard10

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The data sources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterDataSources("shard10", []OrderedDataSource{
        {Order: 9, New: NewCustomRolePermissionDataSource},
        {Order: 27, New: NewSecurityEventConnectionDataSource},
        {Order: 114, New: NewApiKeyPermissionDataSource},
        {Order: 138, New: NewIncidentDataSource},
        {Order: 152, New: NewIncidentNoteTemplateDataSource},
        {Order: 198, New: NewIncidentEpisodeUserOwnerDataSource},
        {Order: 207, New: NewIncidentOwnerRuleOwningTeamDataSource},
        {Order: 229, New: NewServiceLevelObjectiveTeamOwnerDataSource},
        {Order: 245, New: NewHostLabelRuleDataSource},
        {Order: 334, New: NewTelegramLogDataSource},
        {Order: 340, New: NewUserNotificationLogDataSource},
        {Order: 342, New: NewScheduledMaintenanceTemplateDataSource},
        {Order: 356, New: NewOnCallScheduleTeamOwnerDataSource},
        {Order: 360, New: NewOnCallDutyPolicyTeamOwnerDataSource},
        {Order: 376, New: NewCodeRepositoryDataSource},
        {Order: 452, New: NewSnmpCredentialProfileDataSource},
        {Order: 466, New: NewNetworkTopologySuppressionDataSource},
        {Order: 476, New: NewOpenstackCloudDataSource},
        {Order: 477, New: NewDockerSwarmClusterDataSource},
        {Order: 511, New: NewCloudAccountFeedDataSource},
        {Order: 583, New: NewOpenstackCloudLegacyDataSource},
    }, []LegacyDataSourceAlias{
        {Order: 476, Name: "openstack_cloud", LegacyName: "open_stack_cloud", New: NewOpenstackCloudDataSource, NewLegacy: NewOpenstackCloudLegacyDataSource},
    })
}
