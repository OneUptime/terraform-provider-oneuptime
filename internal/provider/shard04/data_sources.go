package shard04

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The data sources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterDataSources("shard04", []OrderedDataSource{
        {Order: 0, New: NewAiAgentDataSource},
        {Order: 37, New: NewAlertPrivacyRuleDataSource},
        {Order: 48, New: NewAutoRemediationDecisionDataSource},
        {Order: 79, New: NewCloudResourceUserOwnerDataSource},
        {Order: 135, New: NewDataStoreFindingDataSource},
        {Order: 311, New: NewNetworkDeviceOwnerRuleDataSource},
        {Order: 356, New: NewPodmanHostDataSource},
        {Order: 358, New: NewPodmanHostLabelRuleDataSource},
        {Order: 381, New: NewRumApplicationOwnerRuleDataSource},
        {Order: 395, New: NewRunnerUserOwnerDataSource},
        {Order: 481, New: NewStatusPageGroupDataSource},
        {Order: 500, New: NewStorageArrayFeedDataSource},
    }, nil)
}
