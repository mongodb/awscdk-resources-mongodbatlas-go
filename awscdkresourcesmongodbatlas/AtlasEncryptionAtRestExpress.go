package awscdkresourcesmongodbatlas

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/mongodb/awscdk-resources-mongodbatlas-go/awscdkresourcesmongodbatlas/v4/jsii"

	"github.com/aws/constructs-go/constructs/v10"
	"github.com/mongodb/awscdk-resources-mongodbatlas-go/awscdkresourcesmongodbatlas/v4/internal"
)

type AtlasEncryptionAtRestExpress interface {
	constructs.Construct
	AccessList() CfnProjectIpAccessList
	Cluster() CfnCluster
	DatabaseUser() CfnDatabaseUser
	EncryptionAtRest() CfnEncryptionAtRest
	// The tree node.
	Node() constructs.Node
	// Returns a string representation of this construct.
	ToString() *string
	// Applies one or more mixins to this construct.
	//
	// Mixins are applied in order. The list of constructs is captured at the
	// start of the call, so constructs added by a mixin will not be visited.
	// Use multiple `with()` calls if subsequent mixins should apply to added
	// constructs.
	//
	// Returns: This construct for chaining.
	With(mixins ...constructs.IMixin) constructs.IConstruct
}

// The jsii proxy struct for AtlasEncryptionAtRestExpress
type jsiiProxy_AtlasEncryptionAtRestExpress struct {
	internal.Type__constructsConstruct
}

func (j *jsiiProxy_AtlasEncryptionAtRestExpress) AccessList() CfnProjectIpAccessList {
	var returns CfnProjectIpAccessList
	_jsii_.Get(
		j,
		"accessList",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AtlasEncryptionAtRestExpress) Cluster() CfnCluster {
	var returns CfnCluster
	_jsii_.Get(
		j,
		"cluster",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AtlasEncryptionAtRestExpress) DatabaseUser() CfnDatabaseUser {
	var returns CfnDatabaseUser
	_jsii_.Get(
		j,
		"databaseUser",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AtlasEncryptionAtRestExpress) EncryptionAtRest() CfnEncryptionAtRest {
	var returns CfnEncryptionAtRest
	_jsii_.Get(
		j,
		"encryptionAtRest",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AtlasEncryptionAtRestExpress) Node() constructs.Node {
	var returns constructs.Node
	_jsii_.Get(
		j,
		"node",
		&returns,
	)
	return returns
}


func NewAtlasEncryptionAtRestExpress(scope constructs.Construct, id *string, props *AtlasEncryptionAtRestExpressProps) AtlasEncryptionAtRestExpress {
	_init_.Initialize()

	if err := validateNewAtlasEncryptionAtRestExpressParameters(scope, id, props); err != nil {
		panic(err)
	}
	j := jsiiProxy_AtlasEncryptionAtRestExpress{}

	_jsii_.Create(
		"awscdk-resources-mongodbatlas.AtlasEncryptionAtRestExpress",
		[]interface{}{scope, id, props},
		&j,
	)

	return &j
}

func NewAtlasEncryptionAtRestExpress_Override(a AtlasEncryptionAtRestExpress, scope constructs.Construct, id *string, props *AtlasEncryptionAtRestExpressProps) {
	_init_.Initialize()

	_jsii_.Create(
		"awscdk-resources-mongodbatlas.AtlasEncryptionAtRestExpress",
		[]interface{}{scope, id, props},
		a,
	)
}

// Checks if `x` is a construct.
//
// Use this method instead of `instanceof` to properly detect `Construct`
// instances, even when the construct library is symlinked.
//
// Explanation: in JavaScript, multiple copies of the `constructs` library on
// disk are seen as independent, completely different libraries. As a
// consequence, the class `Construct` in each copy of the `constructs` library
// is seen as a different class, and an instance of one class will not test as
// `instanceof` the other class. `npm install` will not create installations
// like this, but users may manually symlink construct libraries together or
// use a monorepo tool: in those cases, multiple copies of the `constructs`
// library can be accidentally installed, and `instanceof` will behave
// unpredictably. It is safest to avoid using `instanceof`, and using
// this type-testing method instead.
//
// Returns: true if `x` is an object created from a class which extends `Construct`.
func AtlasEncryptionAtRestExpress_IsConstruct(x interface{}) *bool {
	_init_.Initialize()

	if err := validateAtlasEncryptionAtRestExpress_IsConstructParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"awscdk-resources-mongodbatlas.AtlasEncryptionAtRestExpress",
		"isConstruct",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func (a *jsiiProxy_AtlasEncryptionAtRestExpress) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		a,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (a *jsiiProxy_AtlasEncryptionAtRestExpress) With(mixins ...constructs.IMixin) constructs.IConstruct {
	args := []interface{}{}
	for _, a := range mixins {
		args = append(args, a)
	}

	var returns constructs.IConstruct

	_jsii_.Invoke(
		a,
		"with",
		args,
		&returns,
	)

	return returns
}

