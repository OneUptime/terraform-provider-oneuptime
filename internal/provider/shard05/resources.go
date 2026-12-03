package shard05

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The resources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterResources("shard05", []OrderedResource{
        {Order: 42, New: NewDataStoreOwnerRuleResource},
        {Order: 45, New: NewCustomDataTypeResource},
        {Order: 114, New: NewIncidentTemplateResource},
        {Order: 127, New: NewPostmortemVersionResource},
        {Order: 154, New: NewAlertOwnerRuleResource},
        {Order: 234, New: NewVcenterLabelRuleResource},
        {Order: 314, New: NewOnCallScheduleOwnerRuleResource},
        {Order: 342, New: NewInventoryItemRelationshipResource},
        {Order: 425, New: NewCephClusterResource},
        {Order: 429, New: NewStorageArrayTeamOwnerResource},
        {Order: 476, New: NewRumApplicationUserOwnerResource},
        {Order: 488, New: NewVcenterLabelRuleLegacyResource},
    }, []LegacyResourceAlias{
        {Order: 234, Name: "vcenter_label_rule", LegacyName: "v_center_label_rule", New: NewVcenterLabelRuleResource, NewLegacy: NewVcenterLabelRuleLegacyResource},
    })
}
