package awscdkresourcesmongodbatlas


// One HTTP header that Atlas stores for the integration, with the value redacted.
type RedactedHeader struct {
	// Header name.
	Name *string `field:"optional" json:"name" yaml:"name"`
	// Redacted header value.
	Value *string `field:"optional" json:"value" yaml:"value"`
}

