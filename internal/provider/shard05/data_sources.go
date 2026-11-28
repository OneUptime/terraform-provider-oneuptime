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
        {Order: 157, New: NewFormSubmissionDataSource},
        {Order: 165, New: NewAlertCustomFieldDataSource},
        {Order: 230, New: NewSloOwnerRuleDataSource},
        {Order: 271, New: NewWorkflowLabelRuleDataSource},
        {Order: 321, New: NewMonitorProbeDataSource},
        {Order: 356, New: NewOnCallPolicyLabelRuleDataSource},
        {Order: 363, New: NewIncomingCallPolicyOwnerRuleDataSource},
        {Order: 369, New: NewServiceUserOwnerDataSource},
        {Order: 416, New: NewDockerSwarmClusterFeedDataSource},
        {Order: 422, New: NewOpenstackCloudFeedDataSource},
        {Order: 464, New: NewDockerHostUserOwnerDataSource},
        {Order: 477, New: NewIotFleetDataSource},
        {Order: 490, New: NewVcenterDataSource},
        {Order: 549, New: NewNetworkFlowDataSource},
        {Order: 573, New: NewOpenstackCloudFeedLegacyDataSource},
        {Order: 578, New: NewIotFleetLegacyDataSource},
        {Order: 582, New: NewVcenterLegacyDataSource},
    }, []LegacyDataSourceAlias{
        {Order: 422, Name: "openstack_cloud_feed", LegacyName: "open_stack_cloud_feed", New: NewOpenstackCloudFeedDataSource, NewLegacy: NewOpenstackCloudFeedLegacyDataSource},
        {Order: 477, Name: "iot_fleet", LegacyName: "io_t_fleet", New: NewIotFleetDataSource, NewLegacy: NewIotFleetLegacyDataSource},
        {Order: 490, Name: "vcenter", LegacyName: "v_center", New: NewVcenterDataSource, NewLegacy: NewVcenterLegacyDataSource},
    })
}
