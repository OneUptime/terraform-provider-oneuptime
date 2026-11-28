package shard28

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The data sources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterDataSources("shard28", []OrderedDataSource{
        {Order: 41, New: NewSecurityCaseCustomFieldDataSource},
        {Order: 65, New: NewDataSecuritySettingDataSource},
        {Order: 67, New: NewDataAssetFeedDataSource},
        {Order: 73, New: NewBiToolDataSource},
        {Order: 120, New: NewEscalationRuleDataSource},
        {Order: 159, New: NewFormPrivateUserDataSource},
        {Order: 194, New: NewIncidentEpisodeRoleMemberDataSource},
        {Order: 206, New: NewIncidentPrivacyRuleDataSource},
        {Order: 240, New: NewStatusPageMonitorRuleDataSource},
        {Order: 249, New: NewKubernetesClusterOwnerRuleDataSource},
        {Order: 259, New: NewCephClusterOwnerRuleDataSource},
        {Order: 269, New: NewRunbookLabelRuleDataSource},
        {Order: 302, New: NewRunbookDataSource},
        {Order: 345, New: NewMonitorGroupUserOwnerDataSource},
        {Order: 372, New: NewProbeUserOwnerDataSource},
        {Order: 374, New: NewAiAgentTeamOwnerDataSource},
        {Order: 378, New: NewAiConversationMessageDataSource},
        {Order: 384, New: NewDataSourceDataSource},
        {Order: 406, New: NewWorkspaceNotificationRuleDataSource},
        {Order: 415, New: NewDockerHostFeedDataSource},
        {Order: 426, New: NewServiceFeedDataSource},
        {Order: 450, New: NewNetworkSiteDataSource},
        {Order: 466, New: NewPodmanHostTeamOwnerDataSource},
        {Order: 489, New: NewXcpNgPoolUserOwnerDataSource},
        {Order: 571, New: NewAiAgentTeamOwnerLegacyDataSource},
    }, []LegacyDataSourceAlias{
        {Order: 374, Name: "ai_agent_team_owner", LegacyName: "ai_agent_owner_team", New: NewAiAgentTeamOwnerDataSource, NewLegacy: NewAiAgentTeamOwnerLegacyDataSource},
    })
}
