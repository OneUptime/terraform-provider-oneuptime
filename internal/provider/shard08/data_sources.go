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
        {Order: 176, New: NewAlertEpisodeTeamOwnerDataSource},
        {Order: 190, New: NewAlertEpisodeLabelRuleDataSource},
        {Order: 228, New: NewSloMonitorRuleDataSource},
        {Order: 277, New: NewDomainDataSource},
        {Order: 295, New: NewScheduledMaintenanceCustomFieldDataSource},
        {Order: 329, New: NewSmsLogDataSource},
        {Order: 341, New: NewScheduledMaintenanceTemplateUserOwnerDataSource},
        {Order: 444, New: NewOidCollectionTemplateDataSource},
        {Order: 477, New: NewOpenstackCloudUserOwnerDataSource},
        {Order: 478, New: NewDockerSwarmClusterUserOwnerDataSource},
        {Order: 511, New: NewCloudCostLineItemDataSource},
        {Order: 533, New: NewDatabaseOwnerRuleDataSource},
        {Order: 560, New: NewEscalationRuleTeamLegacyDataSource},
        {Order: 580, New: NewOpenstackCloudUserOwnerLegacyDataSource},
    }, []LegacyDataSourceAlias{
        {Order: 121, Name: "escalation_rule_team", LegacyName: "team_on_call_duty_escalation_rule", New: NewEscalationRuleTeamDataSource, NewLegacy: NewEscalationRuleTeamLegacyDataSource},
        {Order: 477, Name: "openstack_cloud_user_owner", LegacyName: "open_stack_cloud_user_owner", New: NewOpenstackCloudUserOwnerDataSource, NewLegacy: NewOpenstackCloudUserOwnerLegacyDataSource},
    })
}
