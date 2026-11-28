package shard31

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The data sources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterDataSources("shard31", []OrderedDataSource{
        {Order: 35, New: NewSecurityCasePullRequestDataSource},
        {Order: 71, New: NewDataPipelineRunDataSource},
        {Order: 86, New: NewDataAssetLineageDataSource},
        {Order: 87, New: NewDataAlertDataSource},
        {Order: 144, New: NewIncidentTemplateDataSource},
        {Order: 150, New: NewIncidentMemberDataSource},
        {Order: 198, New: NewIncidentEpisodeInternalNoteDataSource},
        {Order: 199, New: NewIncidentEpisodeFeedDataSource},
        {Order: 200, New: NewIncidentEpisodePublicNoteDataSource},
        {Order: 203, New: NewIncidentOnCallRuleOwningTeamDataSource},
        {Order: 209, New: NewScheduledMaintenanceLabelRuleDataSource},
        {Order: 263, New: NewXcpNgPoolOwnerRuleDataSource},
        {Order: 293, New: NewScheduledEventPublicNoteDataSource},
        {Order: 324, New: NewScheduledMaintenanceTeamOwnerDataSource},
        {Order: 430, New: NewScimLogDataSource},
        {Order: 434, New: NewKubernetesClusterUserOwnerDataSource},
        {Order: 483, New: NewCephClusterUserOwnerDataSource},
    }, nil)
}
