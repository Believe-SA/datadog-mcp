# DeploymentRelationshipData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** | The deployment ID. | [optional] 
**Type** | Pointer to [**AppDeploymentType**](AppDeploymentType.md) |  | [optional] [default to DEPLOYMENT]

## Methods

### NewDeploymentRelationshipData

`func NewDeploymentRelationshipData() *DeploymentRelationshipData`

NewDeploymentRelationshipData instantiates a new DeploymentRelationshipData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDeploymentRelationshipDataWithDefaults

`func NewDeploymentRelationshipDataWithDefaults() *DeploymentRelationshipData`

NewDeploymentRelationshipDataWithDefaults instantiates a new DeploymentRelationshipData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *DeploymentRelationshipData) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *DeploymentRelationshipData) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *DeploymentRelationshipData) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *DeploymentRelationshipData) HasId() bool`

HasId returns a boolean if a field has been set.

### GetType

`func (o *DeploymentRelationshipData) GetType() AppDeploymentType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *DeploymentRelationshipData) GetTypeOk() (*AppDeploymentType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *DeploymentRelationshipData) SetType(v AppDeploymentType)`

SetType sets Type field to given value.

### HasType

`func (o *DeploymentRelationshipData) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


