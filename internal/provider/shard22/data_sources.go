package shard22

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The data sources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterDataSources("shard22", []OrderedDataSource{
        {Order: 1, New: NewProbeDataSource},
        {Order: 11, New: NewTeamComplianceSettingDataSource},
        {Order: 39, New: NewSecurityCaseStatusDataSource},
        {Order: 42, New: NewSecurityDetectionDataSource},
        {Order: 47, New: NewDataStoreAccessEntryDataSource},
        {Order: 168, New: NewAlertStateTimelineDataSource},
        {Order: 182, New: NewAlertOnCallRuleDataSource},
        {Order: 191, New: NewAlertEpisodePrivacyRuleDataSource},
        {Order: 209, New: NewIncidentLabelRuleDataSource},
        {Order: 257, New: NewOpenstackCloudLabelRuleDataSource},
        {Order: 258, New: NewDockerSwarmClusterLabelRuleDataSource},
        {Order: 263, New: NewStorageArrayOwnerRuleDataSource},
        {Order: 288, New: NewStatusPageSubscriberNotificationTemplateDataSource},
        {Order: 308, New: NewRunbookUserOwnerDataSource},
        {Order: 325, New: NewMonitorTeamOwnerDataSource},
        {Order: 346, New: NewMonitorGroupDataSource},
        {Order: 352, New: NewOnCallScheduleLayerUserDataSource},
        {Order: 388, New: NewLlmLogDataSource},
        {Order: 449, New: NewNetworkDeviceRoleDataSource},
        {Order: 458, New: NewNetworkSiteUserOwnerDataSource},
        {Order: 477, New: NewProxmoxClusterTeamOwnerDataSource},
        {Order: 493, New: NewXcpNgPoolDataSource},
        {Order: 508, New: NewServerlessFunctionOwnerRuleDataSource},
        {Order: 516, New: NewRequiredTagDataSource},
        {Order: 560, New: NewAuditLogDataSource},
        {Order: 567, New: NewOpenstackCloudLabelRuleLegacyDataSource},
    }, []LegacyDataSourceAlias{
        {Order: 257, Name: "openstack_cloud_label_rule", LegacyName: "open_stack_cloud_label_rule", New: NewOpenstackCloudLabelRuleDataSource, NewLegacy: NewOpenstackCloudLabelRuleLegacyDataSource},
    })
}
