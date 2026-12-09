package shard15

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The data sources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterDataSources("shard15", []OrderedDataSource{
        {Order: 6, New: NewTeamMemberCustomFieldDataSource},
        {Order: 61, New: NewCustomDataTypeDataSource},
        {Order: 89, New: NewBlockDataSource},
        {Order: 100, New: NewSecurityLogSourceDataSource},
        {Order: 136, New: NewMonitorTemplateDataSource},
        {Order: 146, New: NewIncidentTemplateUserOwnerDataSource},
        {Order: 220, New: NewAlertMeasurementDataSource},
        {Order: 244, New: NewHostOwnerRuleDataSource},
        {Order: 265, New: NewStorageArrayLabelRuleDataSource},
        {Order: 283, New: NewStatusPageCustomFieldDataSource},
        {Order: 286, New: NewStatusPageAnnouncementTemplateDataSource},
        {Order: 338, New: NewCallLogDataSource},
        {Order: 387, New: NewAiInsightDataSource},
        {Order: 439, New: NewKubernetesClusterDataSource},
        {Order: 488, New: NewCephClusterDataSource},
        {Order: 492, New: NewStorageArrayTeamOwnerDataSource},
        {Order: 506, New: NewServerlessFunctionTeamOwnerDataSource},
        {Order: 508, New: NewServerlessFunctionLabelRuleDataSource},
        {Order: 564, New: NewThreatIntelIndicatorDataSource},
    }, nil)
}
