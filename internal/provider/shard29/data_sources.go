package shard29

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The data sources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterDataSources("shard29", []OrderedDataSource{
        {Order: 144, New: NewDatabaseLabelRuleDataSource},
        {Order: 186, New: NewIncidentAlertDataSource},
        {Order: 261, New: NewLlmCostBudgetDataSource},
        {Order: 284, New: NewMonitorCustomFieldDataSource},
        {Order: 344, New: NewOnCallTimeLogDataSource},
        {Order: 435, New: NewEntityRiskDataSource},
        {Order: 453, New: NewServerlessFunctionUserOwnerDataSource},
        {Order: 496, New: NewStatusPageSubscriberDataSource},
        {Order: 504, New: NewStorageArrayUserOwnerDataSource},
    }, nil)
}
