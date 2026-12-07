package shard01

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The resources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterResources("shard01", []OrderedResource{
        {Order: 2, New: NewTeamResource},
        {Order: 19, New: NewLogDropFilterResource},
        {Order: 62, New: NewPipelineOwnerRuleResource},
        {Order: 104, New: NewMonitorStatusResource},
        {Order: 174, New: NewIncidentOnCallRuleOwningTeamResource},
        {Order: 209, New: NewHostOwnerRuleResource},
        {Order: 226, New: NewIotFleetLabelRuleResource},
        {Order: 275, New: NewPostmortemRuleResource},
        {Order: 339, New: NewExceptionResource},
        {Order: 381, New: NewKubernetesClusterUserOwnerResource},
        {Order: 383, New: NewNetworkDeviceResource},
        {Order: 454, New: NewCloudTagSettingResource},
        {Order: 488, New: NewIotFleetLabelRuleLegacyResource},
    }, []LegacyResourceAlias{
        {Order: 226, Name: "iot_fleet_label_rule", LegacyName: "io_t_fleet_label_rule", New: NewIotFleetLabelRuleResource, NewLegacy: NewIotFleetLabelRuleLegacyResource},
    })
}
