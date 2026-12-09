package shard11

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The data sources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterDataSources("shard11", []OrderedDataSource{
        {Order: 25, New: NewHuntDataSource},
        {Order: 52, New: NewDataStoreOwnerRuleDataSource},
        {Order: 83, New: NewPipelineOwnerRuleDataSource},
        {Order: 93, New: NewBlocklistFeedFetchDataSource},
        {Order: 157, New: NewPostmortemVersionDataSource},
        {Order: 181, New: NewAlertGroupingRuleDataSource},
        {Order: 185, New: NewAlertOwnerRuleDataSource},
        {Order: 231, New: NewSloFeedDataSource},
        {Order: 307, New: NewRunbookExecutionDataSource},
        {Order: 311, New: NewAiRuleDataSource},
        {Order: 321, New: NewRunbookVariableDataSource},
        {Order: 324, New: NewStatusPageScimDataSource},
        {Order: 346, New: NewRecommendationDismissalDataSource},
        {Order: 392, New: NewTwoFactorBackupCodeDataSource},
        {Order: 460, New: NewNetworkSiteTypeDataSource},
        {Order: 485, New: NewIotFleetTeamOwnerDataSource},
        {Order: 498, New: NewVcenterTeamOwnerDataSource},
        {Order: 532, New: NewDatabaseDataSource},
        {Order: 554, New: NewExceptionInstanceDataSource},
        {Order: 575, New: NewAiRuleLegacyDataSource},
        {Order: 587, New: NewIotFleetTeamOwnerLegacyDataSource},
        {Order: 591, New: NewVcenterTeamOwnerLegacyDataSource},
    }, []LegacyDataSourceAlias{
        {Order: 311, Name: "ai_rule", LegacyName: "auto_remediation_rule", New: NewAiRuleDataSource, NewLegacy: NewAiRuleLegacyDataSource},
        {Order: 485, Name: "iot_fleet_team_owner", LegacyName: "io_t_fleet_team_owner", New: NewIotFleetTeamOwnerDataSource, NewLegacy: NewIotFleetTeamOwnerLegacyDataSource},
        {Order: 498, Name: "vcenter_team_owner", LegacyName: "v_center_team_owner", New: NewVcenterTeamOwnerDataSource, NewLegacy: NewVcenterTeamOwnerLegacyDataSource},
    })
}
