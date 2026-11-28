package shard18

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The data sources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterDataSources("shard18", []OrderedDataSource{
        {Order: 13, New: NewLabelDataSource},
        {Order: 45, New: NewDataStoreDataSource},
        {Order: 103, New: NewMetricPipelineRuleDataSource},
        {Order: 156, New: NewFormDataSource},
        {Order: 163, New: NewAlertDataSource},
        {Order: 171, New: NewAlertNoteTemplateDataSource},
        {Order: 175, New: NewAlertEpisodeUserOwnerDataSource},
        {Order: 215, New: NewIncidentSlaRuleDataSource},
        {Order: 311, New: NewExternalMcpServerDataSource},
        {Order: 454, New: NewNetworkEndpointDataSource},
        {Order: 494, New: NewHostTeamOwnerDataSource},
        {Order: 511, New: NewTagCoverageDayDataSource},
        {Order: 523, New: NewCloudResourceLabelRuleDataSource},
        {Order: 536, New: NewQueueOwnerRuleDataSource},
    }, nil)
}
