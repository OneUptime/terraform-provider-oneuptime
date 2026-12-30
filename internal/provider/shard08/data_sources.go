package shard08

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The data sources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterDataSources("shard08", []OrderedDataSource{
        {Order: 15, New: NewAlertEpisodeLabelRuleDataSource},
        {Order: 20, New: NewAlertEpisodeTeamOwnerDataSource},
        {Order: 43, New: NewApiKeyDataSource},
        {Order: 66, New: NewCloudCostLineItemDataSource},
        {Order: 85, New: NewCustomRoleDataSource},
        {Order: 145, New: NewDatabaseOwnerRuleDataSource},
        {Order: 161, New: NewDockerSwarmClusterUserOwnerDataSource},
        {Order: 162, New: NewDomainDataSource},
        {Order: 215, New: NewIncidentUserOwnerDataSource},
        {Order: 217, New: NewPostmortemCommentDataSource},
        {Order: 235, New: NewIncomingCallLogDataSource},
        {Order: 310, New: NewOidCollectionTemplateDataSource},
        {Order: 331, New: NewEscalationRuleTeamDataSource},
        {Order: 354, New: NewOpenstackCloudUserOwnerDataSource},
        {Order: 397, New: NewScheduledMaintenanceCustomFieldDataSource},
        {Order: 412, New: NewScheduledMaintenanceTemplateUserOwnerDataSource},
        {Order: 417, New: NewCloudWafDataSource},
        {Order: 464, New: NewSloMonitorRuleDataSource},
        {Order: 472, New: NewSmsLogDataSource},
        {Order: 522, New: NewThreatIntelFeedDataSource},
        {Order: 527, New: NewTraceRecordingRuleDataSource},
        {Order: 575, New: NewEscalationRuleTeamLegacyDataSource},
        {Order: 582, New: NewOpenstackCloudUserOwnerLegacyDataSource},
    }, []LegacyDataSourceAlias{
        {Order: 331, Name: "escalation_rule_team", LegacyName: "team_on_call_duty_escalation_rule", New: NewEscalationRuleTeamDataSource, NewLegacy: NewEscalationRuleTeamLegacyDataSource},
        {Order: 354, Name: "openstack_cloud_user_owner", LegacyName: "open_stack_cloud_user_owner", New: NewOpenstackCloudUserOwnerDataSource, NewLegacy: NewOpenstackCloudUserOwnerLegacyDataSource},
    })
}
