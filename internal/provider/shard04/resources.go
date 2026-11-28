package shard04

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The resources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterResources("shard04", []OrderedResource{
        {Order: 37, New: NewSecurityPlaybookRunResource},
        {Order: 87, New: NewApiKeyPermissionResource},
        {Order: 95, New: NewEscalationRuleUserResource},
        {Order: 140, New: NewAlertNoteTemplateResource},
        {Order: 182, New: NewIncidentEpisodePrivacyRuleResource},
        {Order: 184, New: NewIncidentSlaRuleResource},
        {Order: 190, New: NewSloBurnRateRuleResource},
        {Order: 220, New: NewProxmoxClusterLabelRuleResource},
        {Order: 223, New: NewIotFleetOwnerRuleResource},
        {Order: 273, New: NewExternalMcpServerResource},
        {Order: 289, New: NewStatusPageUserOwnerResource},
        {Order: 296, New: NewMonitorGroupTeamOwnerResource},
        {Order: 313, New: NewIncomingCallPolicyUserOwnerResource},
        {Order: 333, New: NewTeamOrLabelBudgetResource},
        {Order: 347, New: NewDashboardUserOwnerResource},
        {Order: 408, New: NewProxmoxClusterResource},
        {Order: 452, New: NewCloudConnectionResource},
        {Order: 478, New: NewEscalationRuleUserLegacyResource},
        {Order: 481, New: NewIotFleetOwnerRuleLegacyResource},
    }, []LegacyResourceAlias{
        {Order: 95, Name: "escalation_rule_user", LegacyName: "users_on_call_duty_escalation_rule", New: NewEscalationRuleUserResource, NewLegacy: NewEscalationRuleUserLegacyResource},
        {Order: 223, Name: "iot_fleet_owner_rule", LegacyName: "io_t_fleet_owner_rule", New: NewIotFleetOwnerRuleResource, NewLegacy: NewIotFleetOwnerRuleLegacyResource},
    })
}
