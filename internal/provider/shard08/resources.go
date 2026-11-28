package shard08

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The resources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterResources("shard08", []OrderedResource{
        {Order: 0, New: NewProbeResource},
        {Order: 68, New: NewBlocklistFeedResource},
        {Order: 101, New: NewMonitorResource},
        {Order: 117, New: NewIncidentTeamOwnerResource},
        {Order: 158, New: NewAlertEpisodePrivacyRuleResource},
        {Order: 176, New: NewIncidentLabelRuleResource},
        {Order: 177, New: NewScheduledMaintenanceOwnerRuleResource},
        {Order: 211, New: NewDockerHostOwnerRuleResource},
        {Order: 221, New: NewOpenstackCloudLabelRuleResource},
        {Order: 240, New: NewMonitorStatusEventResource},
        {Order: 247, New: NewStatusPageAnnouncementResource},
        {Order: 263, New: NewWorkflowVariableResource},
        {Order: 275, New: NewRunnerTeamOwnerResource},
        {Order: 332, New: NewTelemetryIngestionKeyResource},
        {Order: 412, New: NewOpenstackCloudTeamOwnerResource},
        {Order: 427, New: NewXcpNgPoolResource},
        {Order: 460, New: NewDatabaseFeedResource},
        {Order: 469, New: NewQueueOwnerRuleResource},
        {Order: 480, New: NewOpenstackCloudLabelRuleLegacyResource},
        {Order: 494, New: NewOpenstackCloudTeamOwnerLegacyResource},
    }, []LegacyResourceAlias{
        {Order: 221, Name: "openstack_cloud_label_rule", LegacyName: "open_stack_cloud_label_rule", New: NewOpenstackCloudLabelRuleResource, NewLegacy: NewOpenstackCloudLabelRuleLegacyResource},
        {Order: 412, Name: "openstack_cloud_team_owner", LegacyName: "open_stack_cloud_team_owner", New: NewOpenstackCloudTeamOwnerResource, NewLegacy: NewOpenstackCloudTeamOwnerLegacyResource},
    })
}
