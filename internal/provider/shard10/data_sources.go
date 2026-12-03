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
        {Order: 244, New: NewHostLabelRuleDataSource},
        {Order: 333, New: NewTelegramLogDataSource},
        {Order: 339, New: NewUserNotificationLogDataSource},
        {Order: 341, New: NewScheduledMaintenanceTemplateDataSource},
        {Order: 353, New: NewOnCallScheduleTeamOwnerDataSource},
        {Order: 357, New: NewOnCallDutyPolicyTeamOwnerDataSource},
        {Order: 373, New: NewCodeRepositoryDataSource},
        {Order: 449, New: NewSnmpCredentialProfileDataSource},
        {Order: 463, New: NewNetworkTopologySuppressionDataSource},
        {Order: 473, New: NewOpenstackCloudDataSource},
        {Order: 474, New: NewDockerSwarmClusterDataSource},
        {Order: 508, New: NewCloudAccountFeedDataSource},
        {Order: 580, New: NewOpenstackCloudLegacyDataSource},
    }, []LegacyDataSourceAlias{
        {Order: 473, Name: "openstack_cloud", LegacyName: "open_stack_cloud", New: NewOpenstackCloudDataSource, NewLegacy: NewOpenstackCloudLegacyDataSource},
    })
}
