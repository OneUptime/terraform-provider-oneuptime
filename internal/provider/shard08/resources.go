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
        {Order: 160, New: NewAlertEpisodePrivacyRuleResource},
        {Order: 178, New: NewIncidentLabelRuleResource},
        {Order: 179, New: NewScheduledMaintenanceOwnerRuleResource},
        {Order: 213, New: NewDockerHostOwnerRuleResource},
        {Order: 223, New: NewOpenstackCloudLabelRuleResource},
        {Order: 243, New: NewMonitorStatusEventResource},
        {Order: 250, New: NewStatusPageAnnouncementResource},
        {Order: 266, New: NewWorkflowVariableResource},
        {Order: 278, New: NewRunnerTeamOwnerResource},
        {Order: 335, New: NewTelemetryIngestionKeyResource},
        {Order: 416, New: NewOpenstackCloudTeamOwnerResource},
        {Order: 431, New: NewXcpNgPoolResource},
        {Order: 464, New: NewDatabaseFeedResource},
        {Order: 473, New: NewQueueOwnerRuleResource},
        {Order: 484, New: NewOpenstackCloudLabelRuleLegacyResource},
        {Order: 499, New: NewOpenstackCloudTeamOwnerLegacyResource},
    }, []LegacyResourceAlias{
        {Order: 223, Name: "openstack_cloud_label_rule", LegacyName: "open_stack_cloud_label_rule", New: NewOpenstackCloudLabelRuleResource, NewLegacy: NewOpenstackCloudLabelRuleLegacyResource},
        {Order: 416, Name: "openstack_cloud_team_owner", LegacyName: "open_stack_cloud_team_owner", New: NewOpenstackCloudTeamOwnerResource, NewLegacy: NewOpenstackCloudTeamOwnerLegacyResource},
    })
}
