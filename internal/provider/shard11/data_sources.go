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
        {Order: 179, New: NewAlertGroupingRuleDataSource},
        {Order: 183, New: NewAlertOwnerRuleDataSource},
        {Order: 229, New: NewSloFeedDataSource},
        {Order: 304, New: NewRunbookExecutionDataSource},
        {Order: 308, New: NewAiRuleDataSource},
        {Order: 318, New: NewRunbookVariableDataSource},
        {Order: 321, New: NewStatusPageScimDataSource},
        {Order: 343, New: NewRecommendationDismissalDataSource},
        {Order: 387, New: NewTwoFactorBackupCodeDataSource},
        {Order: 455, New: NewNetworkSiteTypeDataSource},
        {Order: 480, New: NewIotFleetTeamOwnerDataSource},
        {Order: 493, New: NewVcenterTeamOwnerDataSource},
        {Order: 527, New: NewDatabaseDataSource},
        {Order: 549, New: NewExceptionInstanceDataSource},
        {Order: 570, New: NewAiRuleLegacyDataSource},
        {Order: 582, New: NewIotFleetTeamOwnerLegacyDataSource},
        {Order: 586, New: NewVcenterTeamOwnerLegacyDataSource},
    }, []LegacyDataSourceAlias{
        {Order: 308, Name: "ai_rule", LegacyName: "auto_remediation_rule", New: NewAiRuleDataSource, NewLegacy: NewAiRuleLegacyDataSource},
        {Order: 480, Name: "iot_fleet_team_owner", LegacyName: "io_t_fleet_team_owner", New: NewIotFleetTeamOwnerDataSource, NewLegacy: NewIotFleetTeamOwnerLegacyDataSource},
        {Order: 493, Name: "vcenter_team_owner", LegacyName: "v_center_team_owner", New: NewVcenterTeamOwnerDataSource, NewLegacy: NewVcenterTeamOwnerLegacyDataSource},
    })
}
