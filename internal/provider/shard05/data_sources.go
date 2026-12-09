package shard05

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The data sources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterDataSources("shard05", []OrderedDataSource{
        {Order: 40, New: NewSecurityCaseNoteTemplateDataSource},
        {Order: 64, New: NewResidencyRuleDataSource},
        {Order: 69, New: NewDataCheckDataSource},
        {Order: 105, New: NewLlmModelPriceDataSource},
        {Order: 116, New: NewSmtpConfigDataSource},
        {Order: 124, New: NewOnCallDutyExecutionLogTimelineDataSource},
        {Order: 139, New: NewIncidentFeedDataSource},
        {Order: 142, New: NewIncidentInternalNoteDataSource},
        {Order: 149, New: NewIncidentRoleDataSource},
        {Order: 159, New: NewFormSubmissionDataSource},
        {Order: 167, New: NewAlertCustomFieldDataSource},
        {Order: 232, New: NewSloOwnerRuleDataSource},
        {Order: 275, New: NewWorkflowLabelRuleDataSource},
        {Order: 325, New: NewMonitorProbeDataSource},
        {Order: 362, New: NewOnCallPolicyLabelRuleDataSource},
        {Order: 369, New: NewIncomingCallPolicyOwnerRuleDataSource},
        {Order: 375, New: NewServiceUserOwnerDataSource},
        {Order: 423, New: NewDockerSwarmClusterFeedDataSource},
        {Order: 429, New: NewOpenstackCloudFeedDataSource},
        {Order: 471, New: NewDockerHostUserOwnerDataSource},
        {Order: 484, New: NewIotFleetDataSource},
        {Order: 497, New: NewVcenterDataSource},
        {Order: 556, New: NewNetworkFlowDataSource},
        {Order: 581, New: NewOpenstackCloudFeedLegacyDataSource},
        {Order: 586, New: NewIotFleetLegacyDataSource},
        {Order: 590, New: NewVcenterLegacyDataSource},
    }, []LegacyDataSourceAlias{
        {Order: 429, Name: "openstack_cloud_feed", LegacyName: "open_stack_cloud_feed", New: NewOpenstackCloudFeedDataSource, NewLegacy: NewOpenstackCloudFeedLegacyDataSource},
        {Order: 484, Name: "iot_fleet", LegacyName: "io_t_fleet", New: NewIotFleetDataSource, NewLegacy: NewIotFleetLegacyDataSource},
        {Order: 497, Name: "vcenter", LegacyName: "v_center", New: NewVcenterDataSource, NewLegacy: NewVcenterLegacyDataSource},
    })
}
