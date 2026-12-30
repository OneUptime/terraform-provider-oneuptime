package shard28

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The data sources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterDataSources("shard28", []OrderedDataSource{
        {Order: 1, New: NewAiAgentTeamOwnerDataSource},
        {Order: 5, New: NewAiConversationMessageDataSource},
        {Order: 56, New: NewCephClusterOwnerRuleDataSource},
        {Order: 99, New: NewDataAssetFeedDataSource},
        {Order: 106, New: NewBiToolDataSource},
        {Order: 130, New: NewDataSecuritySettingDataSource},
        {Order: 131, New: NewDataSourceDataSource},
        {Order: 151, New: NewDockerHostFeedDataSource},
        {Order: 171, New: NewFormPrivateUserDataSource},
        {Order: 200, New: NewIncidentEpisodeRoleMemberDataSource},
        {Order: 221, New: NewIncidentPrivacyRuleDataSource},
        {Order: 256, New: NewKubernetesClusterOwnerRuleDataSource},
        {Order: 288, New: NewMonitorGroupUserOwnerDataSource},
        {Order: 318, New: NewNetworkSiteDataSource},
        {Order: 329, New: NewEscalationRuleDataSource},
        {Order: 360, New: NewPodmanHostTeamOwnerDataSource},
        {Order: 364, New: NewProbeUserOwnerDataSource},
        {Order: 385, New: NewRunbookDataSource},
        {Order: 387, New: NewRunbookLabelRuleDataSource},
        {Order: 423, New: NewSecurityCaseCustomFieldDataSource},
        {Order: 457, New: NewServiceFeedDataSource},
        {Order: 486, New: NewStatusPageMonitorRuleDataSource},
        {Order: 556, New: NewWorkspaceNotificationRuleDataSource},
        {Order: 565, New: NewXcpNgPoolUserOwnerDataSource},
        {Order: 566, New: NewAiAgentTeamOwnerLegacyDataSource},
    }, []LegacyDataSourceAlias{
        {Order: 1, Name: "ai_agent_team_owner", LegacyName: "ai_agent_owner_team", New: NewAiAgentTeamOwnerDataSource, NewLegacy: NewAiAgentTeamOwnerLegacyDataSource},
    })
}
