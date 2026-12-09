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
        {Order: 258, New: NewOpenstackCloudLabelRuleDataSource},
        {Order: 259, New: NewDockerSwarmClusterLabelRuleDataSource},
        {Order: 264, New: NewStorageArrayOwnerRuleDataSource},
        {Order: 289, New: NewStatusPageSubscriberNotificationTemplateDataSource},
        {Order: 309, New: NewRunbookUserOwnerDataSource},
        {Order: 326, New: NewMonitorTeamOwnerDataSource},
        {Order: 347, New: NewMonitorGroupDataSource},
        {Order: 353, New: NewOnCallScheduleLayerUserDataSource},
        {Order: 389, New: NewLlmLogDataSource},
        {Order: 450, New: NewNetworkDeviceRoleDataSource},
        {Order: 459, New: NewNetworkSiteUserOwnerDataSource},
        {Order: 478, New: NewProxmoxClusterTeamOwnerDataSource},
        {Order: 494, New: NewXcpNgPoolDataSource},
        {Order: 509, New: NewServerlessFunctionOwnerRuleDataSource},
        {Order: 517, New: NewRequiredTagDataSource},
        {Order: 561, New: NewAuditLogDataSource},
        {Order: 568, New: NewOpenstackCloudLabelRuleLegacyDataSource},
    }, []LegacyDataSourceAlias{
        {Order: 258, Name: "openstack_cloud_label_rule", LegacyName: "open_stack_cloud_label_rule", New: NewOpenstackCloudLabelRuleDataSource, NewLegacy: NewOpenstackCloudLabelRuleLegacyDataSource},
    })
}
