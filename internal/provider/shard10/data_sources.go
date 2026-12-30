package shard10

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The data sources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterDataSources("shard10", []OrderedDataSource{
        {Order: 45, New: NewApiKeyPermissionDataSource},
        {Order: 61, New: NewCloudAccountFeedDataSource},
        {Order: 84, New: NewCodeRepositoryDataSource},
        {Order: 86, New: NewCustomRolePermissionDataSource},
        {Order: 156, New: NewDockerSwarmClusterDataSource},
        {Order: 181, New: NewHostLabelRuleDataSource},
        {Order: 185, New: NewIncidentDataSource},
        {Order: 197, New: NewIncidentEpisodeUserOwnerDataSource},
        {Order: 209, New: NewIncidentNoteTemplateDataSource},
        {Order: 213, New: NewIncidentOwnerRuleOwningTeamDataSource},
        {Order: 325, New: NewSnmpCredentialProfileDataSource},
        {Order: 326, New: NewNetworkTopologySuppressionDataSource},
        {Order: 338, New: NewOnCallDutyPolicyTeamOwnerDataSource},
        {Order: 342, New: NewOnCallScheduleTeamOwnerDataSource},
        {Order: 349, New: NewOpenstackCloudDataSource},
        {Order: 411, New: NewScheduledMaintenanceTemplateDataSource},
        {Order: 436, New: NewSecurityEventConnectionDataSource},
        {Order: 466, New: NewServiceLevelObjectiveTeamOwnerDataSource},
        {Order: 515, New: NewTelegramLogDataSource},
        {Order: 531, New: NewUserNotificationLogDataSource},
        {Order: 577, New: NewOpenstackCloudLegacyDataSource},
    }, []LegacyDataSourceAlias{
        {Order: 349, Name: "openstack_cloud", LegacyName: "open_stack_cloud", New: NewOpenstackCloudDataSource, NewLegacy: NewOpenstackCloudLegacyDataSource},
    })
}
