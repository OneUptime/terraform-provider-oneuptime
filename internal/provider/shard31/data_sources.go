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
        {Order: 200, New: NewIncidentEpisodeInternalNoteDataSource},
        {Order: 201, New: NewIncidentEpisodeFeedDataSource},
        {Order: 202, New: NewIncidentEpisodePublicNoteDataSource},
        {Order: 205, New: NewIncidentOnCallRuleOwningTeamDataSource},
        {Order: 211, New: NewScheduledMaintenanceLabelRuleDataSource},
        {Order: 265, New: NewXcpNgPoolOwnerRuleDataSource},
        {Order: 296, New: NewScheduledEventPublicNoteDataSource},
        {Order: 327, New: NewScheduledMaintenanceTeamOwnerDataSource},
        {Order: 434, New: NewScimLogDataSource},
        {Order: 438, New: NewKubernetesClusterUserOwnerDataSource},
        {Order: 487, New: NewCephClusterUserOwnerDataSource},
    }, nil)
}
