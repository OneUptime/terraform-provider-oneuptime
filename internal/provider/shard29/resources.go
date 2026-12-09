package shard29

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The resources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterResources("shard29", []OrderedResource{
        {Order: 5, New: NewTeamMemberCustomFieldResource},
        {Order: 72, New: NewAuditLogExportResource},
        {Order: 86, New: NewLogRecordingRuleResource},
        {Order: 106, New: NewMonitorTemplateResource},
        {Order: 152, New: NewAlertOnCallRuleOwningTeamResource},
        {Order: 180, New: NewScheduledMaintenanceLabelRuleResource},
        {Order: 215, New: NewDockerHostLabelRuleResource},
        {Order: 252, New: NewStatusPageAnnouncementTemplateResource},
        {Order: 269, New: NewWorkflowUserOwnerResource},
        {Order: 396, New: NewPacketCaptureResource},
        {Order: 475, New: NewQueueLabelRuleResource},
    }, nil)
}
