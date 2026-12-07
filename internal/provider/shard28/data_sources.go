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
        {Order: 251, New: NewKubernetesClusterOwnerRuleDataSource},
        {Order: 261, New: NewCephClusterOwnerRuleDataSource},
        {Order: 272, New: NewRunbookLabelRuleDataSource},
        {Order: 305, New: NewRunbookDataSource},
        {Order: 348, New: NewMonitorGroupUserOwnerDataSource},
        {Order: 377, New: NewProbeUserOwnerDataSource},
        {Order: 379, New: NewAiAgentTeamOwnerDataSource},
        {Order: 383, New: NewAiConversationMessageDataSource},
        {Order: 389, New: NewDataSourceDataSource},
        {Order: 412, New: NewWorkspaceNotificationRuleDataSource},
        {Order: 421, New: NewDockerHostFeedDataSource},
        {Order: 432, New: NewServiceFeedDataSource},
        {Order: 456, New: NewNetworkSiteDataSource},
        {Order: 472, New: NewPodmanHostTeamOwnerDataSource},
        {Order: 495, New: NewXcpNgPoolUserOwnerDataSource},
        {Order: 578, New: NewAiAgentTeamOwnerLegacyDataSource},
    }, []LegacyDataSourceAlias{
        {Order: 379, Name: "ai_agent_team_owner", LegacyName: "ai_agent_owner_team", New: NewAiAgentTeamOwnerDataSource, NewLegacy: NewAiAgentTeamOwnerLegacyDataSource},
    })
}
