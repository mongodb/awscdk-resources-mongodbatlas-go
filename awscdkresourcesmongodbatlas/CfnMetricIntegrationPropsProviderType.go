package awscdkresourcesmongodbatlas


// The provider type for the metric integration.
//
// Identifies the third-party service provider.
type CfnMetricIntegrationPropsProviderType string

const (
	// CUSTOM.
	CfnMetricIntegrationPropsProviderType_CUSTOM CfnMetricIntegrationPropsProviderType = "CUSTOM"
	// DATADOG.
	CfnMetricIntegrationPropsProviderType_DATADOG CfnMetricIntegrationPropsProviderType = "DATADOG"
	// DYNATRACE.
	CfnMetricIntegrationPropsProviderType_DYNATRACE CfnMetricIntegrationPropsProviderType = "DYNATRACE"
	// NEW_RELIC.
	CfnMetricIntegrationPropsProviderType_NEW_RELIC CfnMetricIntegrationPropsProviderType = "NEW_RELIC"
)

