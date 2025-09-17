# FastlyAccountUpdateRequestData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**FastlyAccountUpdateRequestAttributes**](FastlyAccountUpdateRequestAttributes.md) |  | [optional] 
**Type** | Pointer to [**FastlyAccountType**](FastlyAccountType.md) |  | [optional] [default to FASTLY_ACCOUNTS]

## Methods

### NewFastlyAccountUpdateRequestData

`func NewFastlyAccountUpdateRequestData() *FastlyAccountUpdateRequestData`

NewFastlyAccountUpdateRequestData instantiates a new FastlyAccountUpdateRequestData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewFastlyAccountUpdateRequestDataWithDefaults

`func NewFastlyAccountUpdateRequestDataWithDefaults() *FastlyAccountUpdateRequestData`

NewFastlyAccountUpdateRequestDataWithDefaults instantiates a new FastlyAccountUpdateRequestData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *FastlyAccountUpdateRequestData) GetAttributes() FastlyAccountUpdateRequestAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *FastlyAccountUpdateRequestData) GetAttributesOk() (*FastlyAccountUpdateRequestAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *FastlyAccountUpdateRequestData) SetAttributes(v FastlyAccountUpdateRequestAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *FastlyAccountUpdateRequestData) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetType

`func (o *FastlyAccountUpdateRequestData) GetType() FastlyAccountType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *FastlyAccountUpdateRequestData) GetTypeOk() (*FastlyAccountType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *FastlyAccountUpdateRequestData) SetType(v FastlyAccountType)`

SetType sets Type field to given value.

### HasType

`func (o *FastlyAccountUpdateRequestData) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


