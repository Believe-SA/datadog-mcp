# DeploymentRelationship

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | Pointer to [**DeploymentRelationshipData**](DeploymentRelationshipData.md) |  | [optional] 
**Meta** | Pointer to [**DeploymentMetadata**](DeploymentMetadata.md) |  | [optional] 

## Methods

### NewDeploymentRelationship

`func NewDeploymentRelationship() *DeploymentRelationship`

NewDeploymentRelationship instantiates a new DeploymentRelationship object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDeploymentRelationshipWithDefaults

`func NewDeploymentRelationshipWithDefaults() *DeploymentRelationship`

NewDeploymentRelationshipWithDefaults instantiates a new DeploymentRelationship object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *DeploymentRelationship) GetData() DeploymentRelationshipData`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *DeploymentRelationship) GetDataOk() (*DeploymentRelationshipData, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *DeploymentRelationship) SetData(v DeploymentRelationshipData)`

SetData sets Data field to given value.

### HasData

`func (o *DeploymentRelationship) HasData() bool`

HasData returns a boolean if a field has been set.

### GetMeta

`func (o *DeploymentRelationship) GetMeta() DeploymentMetadata`

GetMeta returns the Meta field if non-nil, zero value otherwise.

### GetMetaOk

`func (o *DeploymentRelationship) GetMetaOk() (*DeploymentMetadata, bool)`

GetMetaOk returns a tuple with the Meta field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMeta

`func (o *DeploymentRelationship) SetMeta(v DeploymentMetadata)`

SetMeta sets Meta field to given value.

### HasMeta

`func (o *DeploymentRelationship) HasMeta() bool`

HasMeta returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


