package awscdkresourcesmongodbatlas


// One HTTP header that Atlas sends with each metrics export.
type Header struct {
	// Header name.
	Name *string `field:"required" json:"name" yaml:"name"`
	// Header value.
	Value *string `field:"required" json:"value" yaml:"value"`
}

