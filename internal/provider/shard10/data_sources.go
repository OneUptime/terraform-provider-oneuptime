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
        {Order: 355, New: NewOnCallScheduleTeamOwnerDataSource},
        {Order: 359, New: NewOnCallDutyPolicyTeamOwnerDataSource},
        {Order: 375, New: NewCodeRepositoryDataSource},
        {Order: 451, New: NewSnmpCredentialProfileDataSource},
        {Order: 465, New: NewNetworkTopologySuppressionDataSource},
        {Order: 475, New: NewOpenstackCloudDataSource},
        {Order: 476, New: NewDockerSwarmClusterDataSource},
        {Order: 510, New: NewCloudAccountFeedDataSource},
        {Order: 582, New: NewOpenstackCloudLegacyDataSource},
    }, []LegacyDataSourceAlias{
        {Order: 475, Name: "openstack_cloud", LegacyName: "open_stack_cloud", New: NewOpenstackCloudDataSource, NewLegacy: NewOpenstackCloudLegacyDataSource},
    })
}
