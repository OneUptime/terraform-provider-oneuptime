package shard15

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The data sources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterDataSources("shard15", []OrderedDataSource{
        {Order: 6, New: NewAiInsightDataSource},
        {Order: 29, New: NewAlertMeasurementDataSource},
        {Order: 51, New: NewCallLogDataSource},
        {Order: 53, New: NewCephClusterDataSource},
        {Order: 122, New: NewCustomDataTypeDataSource},
        {Order: 182, New: NewHostOwnerRuleDataSource},
        {Order: 231, New: NewIncidentTemplateUserOwnerDataSource},
        {Order: 253, New: NewKubernetesClusterDataSource},
        {Order: 299, New: NewMonitorTemplateDataSource},
        {Order: 416, New: NewBlockDataSource},
        {Order: 442, New: NewSecurityLogSourceDataSource},
        {Order: 450, New: NewServerlessFunctionLabelRuleDataSource},
        {Order: 452, New: NewServerlessFunctionTeamOwnerDataSource},
        {Order: 477, New: NewStatusPageAnnouncementTemplateDataSource},
        {Order: 478, New: NewStatusPageCustomFieldDataSource},
        {Order: 501, New: NewStorageArrayLabelRuleDataSource},
        {Order: 503, New: NewStorageArrayTeamOwnerDataSource},
        {Order: 511, New: NewTeamMemberCustomFieldDataSource},
        {Order: 523, New: NewThreatIntelIndicatorDataSource},
    }, nil)
}
