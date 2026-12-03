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
        {Order: 158, New: NewFormDataSource},
        {Order: 165, New: NewAlertDataSource},
        {Order: 173, New: NewAlertNoteTemplateDataSource},
        {Order: 177, New: NewAlertEpisodeUserOwnerDataSource},
        {Order: 217, New: NewIncidentSlaRuleDataSource},
        {Order: 314, New: NewExternalMcpServerDataSource},
        {Order: 458, New: NewNetworkEndpointDataSource},
        {Order: 498, New: NewHostTeamOwnerDataSource},
        {Order: 515, New: NewTagCoverageDayDataSource},
        {Order: 527, New: NewCloudResourceLabelRuleDataSource},
        {Order: 540, New: NewQueueOwnerRuleDataSource},
    }, nil)
}
