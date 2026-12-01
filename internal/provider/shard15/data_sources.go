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
        {Order: 280, New: NewStatusPageCustomFieldDataSource},
        {Order: 283, New: NewStatusPageAnnouncementTemplateDataSource},
        {Order: 335, New: NewCallLogDataSource},
        {Order: 382, New: NewAiInsightDataSource},
        {Order: 434, New: NewKubernetesClusterDataSource},
        {Order: 483, New: NewCephClusterDataSource},
        {Order: 487, New: NewStorageArrayTeamOwnerDataSource},
        {Order: 501, New: NewServerlessFunctionTeamOwnerDataSource},
        {Order: 503, New: NewServerlessFunctionLabelRuleDataSource},
        {Order: 559, New: NewThreatIntelIndicatorDataSource},
    }, nil)
}
