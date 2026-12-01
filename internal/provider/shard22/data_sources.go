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
        {Order: 166, New: NewAlertStateTimelineDataSource},
        {Order: 180, New: NewAlertOnCallRuleDataSource},
        {Order: 189, New: NewAlertEpisodePrivacyRuleDataSource},
        {Order: 207, New: NewIncidentLabelRuleDataSource},
        {Order: 255, New: NewOpenstackCloudLabelRuleDataSource},
        {Order: 256, New: NewDockerSwarmClusterLabelRuleDataSource},
        {Order: 261, New: NewStorageArrayOwnerRuleDataSource},
        {Order: 286, New: NewStatusPageSubscriberNotificationTemplateDataSource},
        {Order: 306, New: NewRunbookUserOwnerDataSource},
        {Order: 323, New: NewMonitorTeamOwnerDataSource},
        {Order: 344, New: NewMonitorGroupDataSource},
        {Order: 350, New: NewOnCallScheduleLayerUserDataSource},
        {Order: 384, New: NewLlmLogDataSource},
        {Order: 445, New: NewNetworkDeviceRoleDataSource},
        {Order: 454, New: NewNetworkSiteUserOwnerDataSource},
        {Order: 473, New: NewProxmoxClusterTeamOwnerDataSource},
        {Order: 489, New: NewXcpNgPoolDataSource},
        {Order: 504, New: NewServerlessFunctionOwnerRuleDataSource},
        {Order: 512, New: NewRequiredTagDataSource},
        {Order: 556, New: NewAuditLogDataSource},
        {Order: 563, New: NewOpenstackCloudLabelRuleLegacyDataSource},
    }, []LegacyDataSourceAlias{
        {Order: 255, Name: "openstack_cloud_label_rule", LegacyName: "open_stack_cloud_label_rule", New: NewOpenstackCloudLabelRuleDataSource, NewLegacy: NewOpenstackCloudLabelRuleLegacyDataSource},
    })
}
