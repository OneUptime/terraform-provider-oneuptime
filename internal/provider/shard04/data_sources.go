package shard04

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The data sources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterDataSources("shard04", []OrderedDataSource{
        {Order: 46, New: NewDataStoreFindingDataSource},
        {Order: 186, New: NewAlertPrivacyRuleDataSource},
        {Order: 250, New: NewPodmanHostLabelRuleDataSource},
        {Order: 280, New: NewStatusPageGroupDataSource},
        {Order: 312, New: NewAutoRemediationDecisionDataSource},
        {Order: 317, New: NewRunnerUserOwnerDataSource},
        {Order: 378, New: NewAiAgentDataSource},
        {Order: 424, New: NewStorageArrayFeedDataSource},
        {Order: 445, New: NewNetworkDeviceOwnerRuleDataSource},
        {Order: 471, New: NewPodmanHostDataSource},
        {Order: 528, New: NewCloudResourceUserOwnerDataSource},
        {Order: 547, New: NewRumApplicationOwnerRuleDataSource},
    }, nil)
}
