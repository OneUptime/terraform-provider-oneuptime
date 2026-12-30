package shard11

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The data sources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterDataSources("shard11", []OrderedDataSource{
        {Order: 25, New: NewAlertGroupingRuleDataSource},
        {Order: 34, New: NewAlertOwnerRuleDataSource},
        {Order: 49, New: NewAiRuleDataSource},
        {Order: 111, New: NewPipelineOwnerRuleDataSource},
        {Order: 137, New: NewDataStoreOwnerRuleDataSource},
        {Order: 141, New: NewDatabaseDataSource},
        {Order: 165, New: NewExceptionInstanceDataSource},
        {Order: 220, New: NewPostmortemVersionDataSource},
        {Order: 251, New: NewIotFleetTeamOwnerDataSource},
        {Order: 324, New: NewNetworkSiteTypeDataSource},
        {Order: 378, New: NewRecommendationDismissalDataSource},
        {Order: 386, New: NewRunbookExecutionDataSource},
        {Order: 392, New: NewRunbookVariableDataSource},
        {Order: 420, New: NewBlocklistFeedFetchDataSource},
        {Order: 440, New: NewHuntDataSource},
        {Order: 462, New: NewSloFeedDataSource},
        {Order: 493, New: NewStatusPageScimDataSource},
        {Order: 533, New: NewTwoFactorBackupCodeDataSource},
        {Order: 543, New: NewVcenterTeamOwnerDataSource},
        {Order: 567, New: NewAiRuleLegacyDataSource},
        {Order: 572, New: NewIotFleetTeamOwnerLegacyDataSource},
        {Order: 591, New: NewVcenterTeamOwnerLegacyDataSource},
    }, []LegacyDataSourceAlias{
        {Order: 49, Name: "ai_rule", LegacyName: "auto_remediation_rule", New: NewAiRuleDataSource, NewLegacy: NewAiRuleLegacyDataSource},
        {Order: 251, Name: "iot_fleet_team_owner", LegacyName: "io_t_fleet_team_owner", New: NewIotFleetTeamOwnerDataSource, NewLegacy: NewIotFleetTeamOwnerLegacyDataSource},
        {Order: 543, Name: "vcenter_team_owner", LegacyName: "v_center_team_owner", New: NewVcenterTeamOwnerDataSource, NewLegacy: NewVcenterTeamOwnerLegacyDataSource},
    })
}
