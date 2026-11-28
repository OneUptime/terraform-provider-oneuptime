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
        {Order: 218, New: NewAlertMeasurementDataSource},
        {Order: 241, New: NewHostOwnerRuleDataSource},
        {Order: 262, New: NewStorageArrayLabelRuleDataSource},
        {Order: 279, New: NewStatusPageCustomFieldDataSource},
        {Order: 282, New: NewStatusPageAnnouncementTemplateDataSource},
        {Order: 334, New: NewCallLogDataSource},
        {Order: 381, New: NewAiInsightDataSource},
        {Order: 432, New: NewKubernetesClusterDataSource},
        {Order: 481, New: NewCephClusterDataSource},
        {Order: 485, New: NewStorageArrayTeamOwnerDataSource},
        {Order: 499, New: NewServerlessFunctionTeamOwnerDataSource},
        {Order: 501, New: NewServerlessFunctionLabelRuleDataSource},
        {Order: 557, New: NewThreatIntelIndicatorDataSource},
    }, nil)
}
