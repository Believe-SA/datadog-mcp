# FastlyAccountCreateRequestData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | [**FastlyAccountCreateRequestAttributes**](FastlyAccountCreateRequestAttributes.md) |  | 
**Type** | [**FastlyAccountType**](FastlyAccountType.md) |  | [default to FASTLY_ACCOUNTS]

## Methods

### NewFastlyAccountCreateRequestData

`func NewFastlyAccountCreateRequestData(attributes FastlyAccountCreateRequestAttributes, type_ FastlyAccountType, ) *FastlyAccountCreateRequestData`

NewFastlyAccountCreateRequestData instantiates a new FastlyAccountCreateRequestData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewFastlyAccountCreateRequestDataWithDefaults

`func NewFastlyAccountCreateRequestDataWithDefaults() *FastlyAccountCreateRequestData`

NewFastlyAccountCreateRequestDataWithDefaults instantiates a new FastlyAccountCreateRequestData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *FastlyAccountCreateRequestData) GetAttributes() FastlyAccountCreateRequestAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *FastlyAccountCreateRequestData) GetAttributesOk() (*FastlyAccountCreateRequestAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *FastlyAccountCreateRequestData) SetAttributes(v FastlyAccountCreateRequestAttributes)`

SetAttributes sets Attributes field to given value.


### GetType

`func (o *FastlyAccountCreateRequestData) GetType() FastlyAccountType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *FastlyAccountCreateRequestData) GetTypeOk() (*FastlyAccountType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *FastlyAccountCreateRequestData) SetType(v FastlyAccountType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


