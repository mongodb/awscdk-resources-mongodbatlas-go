package awscdkresourcesmongodbatlas


// Identifying characteristics of the feature that uses the role, when Atlas returns them, for example the S3 bucket name for a push-based log export.
//
// Not set for features that Atlas does not identify, for example ENCRYPTION_AT_REST.
type FeatureId struct {
	// Name of the AWS S3 bucket that the push-based log export writes to.
	BucketName *string `field:"optional" json:"bucketName" yaml:"bucketName"`
	// Unique 24-hexadecimal digit string that identifies the project.
	ProjectId *string `field:"optional" json:"projectId" yaml:"projectId"`
}

