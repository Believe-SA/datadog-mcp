# AppRelationship

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Connections** | Pointer to [**[]CustomConnection**](CustomConnection.md) | Array of custom connections used by the app. | [optional] 
**Deployment** | Pointer to [**DeploymentRelationship**](DeploymentRelationship.md) |  | [optional] 

## Methods

### NewAppRelationship

`func NewAppRelationship() *AppRelationship`

NewAppRelationship instantiates a new AppRelationship object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAppRelationshipWithDefaults

`func NewAppRelationshipWithDefaults() *AppRelationship`

NewAppRelationshipWithDefaults instantiates a new AppRelationship object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetConnections

`func (o *AppRelationship) GetConnections() []CustomConnection`

GetConnections returns the Connections field if non-nil, zero value otherwise.

### GetConnectionsOk

`func (o *AppRelationship) GetConnectionsOk() (*[]CustomConnection, bool)`

GetConnectionsOk returns a tuple with the Connections field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConnections

`func (o *AppRelationship) SetConnections(v []CustomConnection)`

SetConnections sets Connections field to given value.

### HasConnections

`func (o *AppRelationship) HasConnections() bool`

HasConnections returns a boolean if a field has been set.

### GetDeployment

`func (o *AppRelationship) GetDeployment() DeploymentRelationship`

GetDeployment returns the Deployment field if non-nil, zero value otherwise.

### GetDeploymentOk

`func (o *AppRelationship) GetDeploymentOk() (*DeploymentRelationship, bool)`

GetDeploymentOk returns a tuple with the Deployment field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDeployment

`func (o *AppRelationship) SetDeployment(v DeploymentRelationship)`

SetDeployment sets Deployment field to given value.

### HasDeployment

`func (o *AppRelationship) HasDeployment() bool`

HasDeployment returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


