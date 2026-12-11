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
        {Order: 161, New: NewFormPrivateUserDataSource},
        {Order: 196, New: NewIncidentEpisodeRoleMemberDataSource},
        {Order: 208, New: NewIncidentPrivacyRuleDataSource},
        {Order: 242, New: NewStatusPageMonitorRuleDataSource},
        {Order: 252, New: NewKubernetesClusterOwnerRuleDataSource},
        {Order: 262, New: NewCephClusterOwnerRuleDataSource},
        {Order: 273, New: NewRunbookLabelRuleDataSource},
        {Order: 306, New: NewRunbookDataSource},
        {Order: 349, New: NewMonitorGroupUserOwnerDataSource},
        {Order: 378, New: NewProbeUserOwnerDataSource},
        {Order: 380, New: NewAiAgentTeamOwnerDataSource},
        {Order: 384, New: NewAiConversationMessageDataSource},
        {Order: 390, New: NewDataSourceDataSource},
        {Order: 413, New: NewWorkspaceNotificationRuleDataSource},
        {Order: 422, New: NewDockerHostFeedDataSource},
        {Order: 433, New: NewServiceFeedDataSource},
        {Order: 457, New: NewNetworkSiteDataSource},
        {Order: 473, New: NewPodmanHostTeamOwnerDataSource},
        {Order: 496, New: NewXcpNgPoolUserOwnerDataSource},
        {Order: 580, New: NewAiAgentTeamOwnerLegacyDataSource},
    }, []LegacyDataSourceAlias{
        {Order: 380, Name: "ai_agent_team_owner", LegacyName: "ai_agent_owner_team", New: NewAiAgentTeamOwnerDataSource, NewLegacy: NewAiAgentTeamOwnerLegacyDataSource},
    })
}
