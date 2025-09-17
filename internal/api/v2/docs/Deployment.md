# Deployment

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**DeploymentAttributes**](DeploymentAttributes.md) |  | [optional] 
**Id** | Pointer to **string** | The deployment ID. | [optional] 
**Meta** | Pointer to [**DeploymentMetadata**](DeploymentMetadata.md) |  | [optional] 
**Type** | Pointer to [**AppDeploymentType**](AppDeploymentType.md) |  | [optional] [default to DEPLOYMENT]

## Methods

### NewDeployment

`func NewDeployment() *Deployment`

NewDeployment instantiates a new Deployment object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDeploymentWithDefaults

`func NewDeploymentWithDefaults() *Deployment`

NewDeploymentWithDefaults instantiates a new Deployment object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *Deployment) GetAttributes() DeploymentAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *Deployment) GetAttributesOk() (*DeploymentAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *Deployment) SetAttributes(v DeploymentAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *Deployment) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *Deployment) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *Deployment) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *Deployment) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *Deployment) HasId() bool`

HasId returns a boolean if a field has been set.

### GetMeta

`func (o *Deployment) GetMeta() DeploymentMetadata`

GetMeta returns the Meta field if non-nil, zero value otherwise.

### GetMetaOk

`func (o *Deployment) GetMetaOk() (*DeploymentMetadata, bool)`

GetMetaOk returns a tuple with the Meta field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMeta

`func (o *Deployment) SetMeta(v DeploymentMetadata)`

SetMeta sets Meta field to given value.

### HasMeta

`func (o *Deployment) HasMeta() bool`

HasMeta returns a boolean if a field has been set.

### GetType

`func (o *Deployment) GetType() AppDeploymentType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *Deployment) GetTypeOk() (*AppDeploymentType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *Deployment) SetType(v AppDeploymentType)`

SetType sets Type field to given value.

### HasType

`func (o *Deployment) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


