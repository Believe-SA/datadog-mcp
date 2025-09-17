# AwsOnDemandData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**AwsOnDemandAttributes**](AwsOnDemandAttributes.md) |  | [optional] 
**Id** | Pointer to **string** | The UUID of the task. | [optional] 
**Type** | Pointer to [**AwsOnDemandType**](AwsOnDemandType.md) |  | [optional] [default to AWS_RESOURCE]

## Methods

### NewAwsOnDemandData

`func NewAwsOnDemandData() *AwsOnDemandData`

NewAwsOnDemandData instantiates a new AwsOnDemandData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAwsOnDemandDataWithDefaults

`func NewAwsOnDemandDataWithDefaults() *AwsOnDemandData`

NewAwsOnDemandDataWithDefaults instantiates a new AwsOnDemandData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *AwsOnDemandData) GetAttributes() AwsOnDemandAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *AwsOnDemandData) GetAttributesOk() (*AwsOnDemandAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *AwsOnDemandData) SetAttributes(v AwsOnDemandAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *AwsOnDemandData) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *AwsOnDemandData) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *AwsOnDemandData) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *AwsOnDemandData) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *AwsOnDemandData) HasId() bool`

HasId returns a boolean if a field has been set.

### GetType

`func (o *AwsOnDemandData) GetType() AwsOnDemandType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *AwsOnDemandData) GetTypeOk() (*AwsOnDemandType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *AwsOnDemandData) SetType(v AwsOnDemandType)`

SetType sets Type field to given value.

### HasType

`func (o *AwsOnDemandData) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


