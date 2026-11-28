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
        {Order: 330, New: NewTelegramLogDataSource},
        {Order: 336, New: NewUserNotificationLogDataSource},
        {Order: 338, New: NewScheduledMaintenanceTemplateDataSource},
        {Order: 350, New: NewOnCallScheduleTeamOwnerDataSource},
        {Order: 354, New: NewOnCallDutyPolicyTeamOwnerDataSource},
        {Order: 370, New: NewCodeRepositoryDataSource},
        {Order: 445, New: NewSnmpCredentialProfileDataSource},
        {Order: 459, New: NewNetworkTopologySuppressionDataSource},
        {Order: 469, New: NewOpenstackCloudDataSource},
        {Order: 470, New: NewDockerSwarmClusterDataSource},
        {Order: 504, New: NewCloudAccountFeedDataSource},
        {Order: 575, New: NewOpenstackCloudLegacyDataSource},
    }, []LegacyDataSourceAlias{
        {Order: 469, Name: "openstack_cloud", LegacyName: "open_stack_cloud", New: NewOpenstackCloudDataSource, NewLegacy: NewOpenstackCloudLegacyDataSource},
    })
}
