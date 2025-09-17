# AwsCURConfig

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | [**AwsCURConfigAttributes**](AwsCURConfigAttributes.md) |  | 
**Id** | Pointer to **string** | The ID of the AWS CUR config. | [optional] 
**Type** | [**AwsCURConfigType**](AwsCURConfigType.md) |  | [default to AWS_CUR_CONFIG]

## Methods

### NewAwsCURConfig

`func NewAwsCURConfig(attributes AwsCURConfigAttributes, type_ AwsCURConfigType, ) *AwsCURConfig`

NewAwsCURConfig instantiates a new AwsCURConfig object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAwsCURConfigWithDefaults

`func NewAwsCURConfigWithDefaults() *AwsCURConfig`

NewAwsCURConfigWithDefaults instantiates a new AwsCURConfig object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *AwsCURConfig) GetAttributes() AwsCURConfigAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *AwsCURConfig) GetAttributesOk() (*AwsCURConfigAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *AwsCURConfig) SetAttributes(v AwsCURConfigAttributes)`

SetAttributes sets Attributes field to given value.


### GetId

`func (o *AwsCURConfig) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *AwsCURConfig) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *AwsCURConfig) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *AwsCURConfig) HasId() bool`

HasId returns a boolean if a field has been set.

### GetType

`func (o *AwsCURConfig) GetType() AwsCURConfigType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *AwsCURConfig) GetTypeOk() (*AwsCURConfigType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *AwsCURConfig) SetType(v AwsCURConfigType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


