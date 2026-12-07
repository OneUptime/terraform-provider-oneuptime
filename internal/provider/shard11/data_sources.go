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
        {Order: 306, New: NewRunbookExecutionDataSource},
        {Order: 310, New: NewAiRuleDataSource},
        {Order: 320, New: NewRunbookVariableDataSource},
        {Order: 323, New: NewStatusPageScimDataSource},
        {Order: 345, New: NewRecommendationDismissalDataSource},
        {Order: 391, New: NewTwoFactorBackupCodeDataSource},
        {Order: 459, New: NewNetworkSiteTypeDataSource},
        {Order: 484, New: NewIotFleetTeamOwnerDataSource},
        {Order: 497, New: NewVcenterTeamOwnerDataSource},
        {Order: 531, New: NewDatabaseDataSource},
        {Order: 553, New: NewExceptionInstanceDataSource},
        {Order: 574, New: NewAiRuleLegacyDataSource},
        {Order: 586, New: NewIotFleetTeamOwnerLegacyDataSource},
        {Order: 590, New: NewVcenterTeamOwnerLegacyDataSource},
    }, []LegacyDataSourceAlias{
        {Order: 310, Name: "ai_rule", LegacyName: "auto_remediation_rule", New: NewAiRuleDataSource, NewLegacy: NewAiRuleLegacyDataSource},
        {Order: 484, Name: "iot_fleet_team_owner", LegacyName: "io_t_fleet_team_owner", New: NewIotFleetTeamOwnerDataSource, NewLegacy: NewIotFleetTeamOwnerLegacyDataSource},
        {Order: 497, Name: "vcenter_team_owner", LegacyName: "v_center_team_owner", New: NewVcenterTeamOwnerDataSource, NewLegacy: NewVcenterTeamOwnerLegacyDataSource},
    })
}
