package awscdkresourcesmongodbatlas


// One Atlas feature that uses the Cloud Provider Access role.
//
// A role that a feature still uses cannot be deleted.
type FeatureUsage struct {
	FeatureId *FeatureId `field:"optional" json:"featureId" yaml:"featureId"`
	// Human-readable label that describes the Atlas feature that uses the role, for example ENCRYPTION_AT_REST.
	FeatureType *string `field:"optional" json:"featureType" yaml:"featureType"`
}

