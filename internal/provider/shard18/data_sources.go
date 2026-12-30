package shard18

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The data sources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterDataSources("shard18", []OrderedDataSource{
        {Order: 10, New: NewAlertDataSource},
        {Order: 21, New: NewAlertEpisodeUserOwnerDataSource},
        {Order: 31, New: NewAlertNoteTemplateDataSource},
        {Order: 76, New: NewCloudResourceLabelRuleDataSource},
        {Order: 81, New: NewTagCoverageDayDataSource},
        {Order: 132, New: NewDataStoreDataSource},
        {Order: 166, New: NewExternalMcpServerDataSource},
        {Order: 168, New: NewFormDataSource},
        {Order: 183, New: NewHostTeamOwnerDataSource},
        {Order: 227, New: NewIncidentSlaRuleDataSource},
        {Order: 260, New: NewLabelDataSource},
        {Order: 275, New: NewQueueOwnerRuleDataSource},
        {Order: 278, New: NewMetricPipelineRuleDataSource},
        {Order: 315, New: NewNetworkEndpointDataSource},
    }, nil)
}
