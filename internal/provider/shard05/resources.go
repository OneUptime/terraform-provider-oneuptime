package shard05

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The resources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterResources("shard05", []OrderedResource{
        {Order: 29, New: NewAlertOwnerRuleResource},
        {Order: 44, New: NewCephClusterResource},
        {Order: 97, New: NewCustomDataTypeResource},
        {Order: 105, New: NewDataStoreOwnerRuleResource},
        {Order: 182, New: NewPostmortemVersionResource},
        {Order: 194, New: NewIncidentTemplateResource},
        {Order: 206, New: NewInventoryItemRelationshipResource},
        {Order: 293, New: NewOnCallScheduleOwnerRuleResource},
        {Order: 331, New: NewRumApplicationUserOwnerResource},
        {Order: 435, New: NewStorageArrayTeamOwnerResource},
        {Order: 464, New: NewVcenterLabelRuleResource},
        {Order: 508, New: NewVcenterLabelRuleLegacyResource},
    }, []LegacyResourceAlias{
        {Order: 464, Name: "vcenter_label_rule", LegacyName: "v_center_label_rule", New: NewVcenterLabelRuleResource, NewLegacy: NewVcenterLabelRuleLegacyResource},
    })
}
