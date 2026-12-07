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
        {Order: 243, New: NewHostOwnerRuleDataSource},
        {Order: 264, New: NewStorageArrayLabelRuleDataSource},
        {Order: 282, New: NewStatusPageCustomFieldDataSource},
        {Order: 285, New: NewStatusPageAnnouncementTemplateDataSource},
        {Order: 337, New: NewCallLogDataSource},
        {Order: 386, New: NewAiInsightDataSource},
        {Order: 438, New: NewKubernetesClusterDataSource},
        {Order: 487, New: NewCephClusterDataSource},
        {Order: 491, New: NewStorageArrayTeamOwnerDataSource},
        {Order: 505, New: NewServerlessFunctionTeamOwnerDataSource},
        {Order: 507, New: NewServerlessFunctionLabelRuleDataSource},
        {Order: 563, New: NewThreatIntelIndicatorDataSource},
    }, nil)
}
