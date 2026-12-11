package shard08

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The data sources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterDataSources("shard08", []OrderedDataSource{
        {Order: 8, New: NewCustomRoleDataSource},
        {Order: 12, New: NewApiKeyDataSource},
        {Order: 29, New: NewThreatIntelFeedDataSource},
        {Order: 91, New: NewCloudWafDataSource},
        {Order: 112, New: NewTraceRecordingRuleDataSource},
        {Order: 121, New: NewEscalationRuleTeamDataSource},
        {Order: 129, New: NewIncomingCallLogDataSource},
        {Order: 148, New: NewIncidentUserOwnerDataSource},
        {Order: 156, New: NewPostmortemCommentDataSource},
        {Order: 178, New: NewAlertEpisodeTeamOwnerDataSource},
        {Order: 192, New: NewAlertEpisodeLabelRuleDataSource},
        {Order: 230, New: NewSloMonitorRuleDataSource},
        {Order: 280, New: NewDomainDataSource},
        {Order: 298, New: NewScheduledMaintenanceCustomFieldDataSource},
        {Order: 332, New: NewSmsLogDataSource},
        {Order: 344, New: NewScheduledMaintenanceTemplateUserOwnerDataSource},
        {Order: 449, New: NewOidCollectionTemplateDataSource},
        {Order: 482, New: NewOpenstackCloudUserOwnerDataSource},
        {Order: 483, New: NewDockerSwarmClusterUserOwnerDataSource},
        {Order: 517, New: NewCloudCostLineItemDataSource},
        {Order: 539, New: NewDatabaseOwnerRuleDataSource},
        {Order: 566, New: NewEscalationRuleTeamLegacyDataSource},
        {Order: 586, New: NewOpenstackCloudUserOwnerLegacyDataSource},
    }, []LegacyDataSourceAlias{
        {Order: 121, Name: "escalation_rule_team", LegacyName: "team_on_call_duty_escalation_rule", New: NewEscalationRuleTeamDataSource, NewLegacy: NewEscalationRuleTeamLegacyDataSource},
        {Order: 482, Name: "openstack_cloud_user_owner", LegacyName: "open_stack_cloud_user_owner", New: NewOpenstackCloudUserOwnerDataSource, NewLegacy: NewOpenstackCloudUserOwnerLegacyDataSource},
    })
}
