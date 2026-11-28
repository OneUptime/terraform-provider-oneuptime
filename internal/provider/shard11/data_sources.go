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
        {Order: 303, New: NewRunbookExecutionDataSource},
        {Order: 307, New: NewAiRuleDataSource},
        {Order: 317, New: NewRunbookVariableDataSource},
        {Order: 320, New: NewStatusPageScimDataSource},
        {Order: 342, New: NewRecommendationDismissalDataSource},
        {Order: 386, New: NewTwoFactorBackupCodeDataSource},
        {Order: 453, New: NewNetworkSiteTypeDataSource},
        {Order: 478, New: NewIotFleetTeamOwnerDataSource},
        {Order: 491, New: NewVcenterTeamOwnerDataSource},
        {Order: 525, New: NewDatabaseDataSource},
        {Order: 547, New: NewExceptionInstanceDataSource},
        {Order: 567, New: NewAiRuleLegacyDataSource},
        {Order: 579, New: NewIotFleetTeamOwnerLegacyDataSource},
        {Order: 583, New: NewVcenterTeamOwnerLegacyDataSource},
    }, []LegacyDataSourceAlias{
        {Order: 307, Name: "ai_rule", LegacyName: "auto_remediation_rule", New: NewAiRuleDataSource, NewLegacy: NewAiRuleLegacyDataSource},
        {Order: 478, Name: "iot_fleet_team_owner", LegacyName: "io_t_fleet_team_owner", New: NewIotFleetTeamOwnerDataSource, NewLegacy: NewIotFleetTeamOwnerLegacyDataSource},
        {Order: 491, Name: "vcenter_team_owner", LegacyName: "v_center_team_owner", New: NewVcenterTeamOwnerDataSource, NewLegacy: NewVcenterTeamOwnerLegacyDataSource},
    })
}
