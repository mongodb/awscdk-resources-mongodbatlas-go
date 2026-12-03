package awscdkresourcesmongodbatlas


// The temporality to send to the metric integration.
//
// When `ProviderType` is `DATADOG`, this value must be `DELTA`.
type CfnMetricIntegrationPropsAggregationTemporality string

const (
	// DELTA.
	CfnMetricIntegrationPropsAggregationTemporality_DELTA CfnMetricIntegrationPropsAggregationTemporality = "DELTA"
	// CUMULATIVE.
	CfnMetricIntegrationPropsAggregationTemporality_CUMULATIVE CfnMetricIntegrationPropsAggregationTemporality = "CUMULATIVE"
)

