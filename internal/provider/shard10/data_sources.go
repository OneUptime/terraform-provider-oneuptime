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
        {Order: 196, New: NewIncidentEpisodeUserOwnerDataSource},
        {Order: 205, New: NewIncidentOwnerRuleOwningTeamDataSource},
        {Order: 227, New: NewServiceLevelObjectiveTeamOwnerDataSource},
        {Order: 242, New: NewHostLabelRuleDataSource},
        {Order: 331, New: NewTelegramLogDataSource},
        {Order: 337, New: NewUserNotificationLogDataSource},
        {Order: 339, New: NewScheduledMaintenanceTemplateDataSource},
        {Order: 351, New: NewOnCallScheduleTeamOwnerDataSource},
        {Order: 355, New: NewOnCallDutyPolicyTeamOwnerDataSource},
        {Order: 371, New: NewCodeRepositoryDataSource},
        {Order: 447, New: NewSnmpCredentialProfileDataSource},
        {Order: 461, New: NewNetworkTopologySuppressionDataSource},
        {Order: 471, New: NewOpenstackCloudDataSource},
        {Order: 472, New: NewDockerSwarmClusterDataSource},
        {Order: 506, New: NewCloudAccountFeedDataSource},
        {Order: 578, New: NewOpenstackCloudLegacyDataSource},
    }, []LegacyDataSourceAlias{
        {Order: 471, Name: "openstack_cloud", LegacyName: "open_stack_cloud", New: NewOpenstackCloudDataSource, NewLegacy: NewOpenstackCloudLegacyDataSource},
    })
}
