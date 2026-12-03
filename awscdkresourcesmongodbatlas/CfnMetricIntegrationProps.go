package awscdkresourcesmongodbatlas


// Configures a push-based OpenTelemetry (OTLP) metrics export integration for MongoDB Atlas.
//
// Atlas exports the metric categories you select to your OTLP endpoint, authenticated either with static HTTP headers or with OAuth 2.0. Requires your Project ID.
type CfnMetricIntegrationProps struct {
	// The temporality to send to the metric integration.
	//
	// When `ProviderType` is `DATADOG`, this value must be `DELTA`.
	AggregationTemporality CfnMetricIntegrationPropsAggregationTemporality `field:"required" json:"aggregationTemporality" yaml:"aggregationTemporality"`
	// Authentication method the integration uses when exporting metrics to the endpoint.
	//
	// `HEADER` authenticates with the static HTTP headers provided in the `Headers` field, which must be set when this value is used. `OAUTH2` acquires a bearer token from an OAuth 2.0 token endpoint using the `Oauth` field.
	AuthType CfnMetricIntegrationPropsAuthType `field:"required" json:"authType" yaml:"authType"`
	// OpenTelemetry collector endpoint URL.
	//
	// Must use HTTPS.
	Endpoint *string `field:"required" json:"endpoint" yaml:"endpoint"`
	// Type of metric integration.
	//
	// Identifies which protocol will be used for the integration. This value cannot be modified after the integration is created.
	IntegrationType CfnMetricIntegrationPropsIntegrationType `field:"required" json:"integrationType" yaml:"integrationType"`
	// Array of metric categories to export.
	//
	// Determines which types of metrics are sent to the integration.
	MetricSelection *[]CfnMetricIntegrationPropsMetricSelection `field:"required" json:"metricSelection" yaml:"metricSelection"`
	// Unique 24-hexadecimal digit string that identifies your project, also known as `groupId` in the official documentation.
	ProjectId *string `field:"required" json:"projectId" yaml:"projectId"`
	// The provider type for the metric integration.
	//
	// Identifies the third-party service provider.
	ProviderType CfnMetricIntegrationPropsProviderType `field:"required" json:"providerType" yaml:"providerType"`
	// Required for AuthType: HEADER.
	//
	// HTTP headers for authentication and configuration. Total size limit 2KB.
	Headers *[]*Header `field:"optional" json:"headers" yaml:"headers"`
	// HTTP headers for authentication and configuration.
	//
	// Values are redacted and never returned in plaintext.
	HeadersRedacted *[]*RedactedHeader `field:"optional" json:"headersRedacted" yaml:"headersRedacted"`
	Oauth *Oauth `field:"optional" json:"oauth" yaml:"oauth"`
	// The profile is defined in AWS Secret manager.
	//
	// See [Secret Manager Profile setup](../../../examples/profile-secret.yaml).
	Profile *string `field:"optional" json:"profile" yaml:"profile"`
}

