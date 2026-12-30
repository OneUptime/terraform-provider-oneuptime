package shard31

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The data sources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterDataSources("shard31", []OrderedDataSource{
        {Order: 58, New: NewCephClusterUserOwnerDataSource},
        {Order: 97, New: NewDataAlertDataSource},
        {Order: 101, New: NewDataAssetLineageDataSource},
        {Order: 114, New: NewDataPipelineRunDataSource},
        {Order: 189, New: NewIncidentEpisodeFeedDataSource},
        {Order: 190, New: NewIncidentEpisodeInternalNoteDataSource},
        {Order: 199, New: NewIncidentEpisodePublicNoteDataSource},
        {Order: 208, New: NewIncidentMemberDataSource},
        {Order: 211, New: NewIncidentOnCallRuleOwningTeamDataSource},
        {Order: 232, New: NewIncidentTemplateDataSource},
        {Order: 258, New: NewKubernetesClusterUserOwnerDataSource},
        {Order: 368, New: NewScimLogDataSource},
        {Order: 400, New: NewScheduledMaintenanceLabelRuleDataSource},
        {Order: 405, New: NewScheduledMaintenanceTeamOwnerDataSource},
        {Order: 407, New: NewScheduledEventPublicNoteDataSource},
        {Order: 429, New: NewSecurityCasePullRequestDataSource},
        {Order: 563, New: NewXcpNgPoolOwnerRuleDataSource},
    }, nil)
}
