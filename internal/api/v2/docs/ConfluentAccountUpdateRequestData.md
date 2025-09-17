# ConfluentAccountUpdateRequestData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | [**ConfluentAccountUpdateRequestAttributes**](ConfluentAccountUpdateRequestAttributes.md) |  | 
**Type** | [**ConfluentAccountType**](ConfluentAccountType.md) |  | [default to CONFLUENT_CLOUD_ACCOUNTS]

## Methods

### NewConfluentAccountUpdateRequestData

`func NewConfluentAccountUpdateRequestData(attributes ConfluentAccountUpdateRequestAttributes, type_ ConfluentAccountType, ) *ConfluentAccountUpdateRequestData`

NewConfluentAccountUpdateRequestData instantiates a new ConfluentAccountUpdateRequestData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewConfluentAccountUpdateRequestDataWithDefaults

`func NewConfluentAccountUpdateRequestDataWithDefaults() *ConfluentAccountUpdateRequestData`

NewConfluentAccountUpdateRequestDataWithDefaults instantiates a new ConfluentAccountUpdateRequestData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *ConfluentAccountUpdateRequestData) GetAttributes() ConfluentAccountUpdateRequestAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *ConfluentAccountUpdateRequestData) GetAttributesOk() (*ConfluentAccountUpdateRequestAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *ConfluentAccountUpdateRequestData) SetAttributes(v ConfluentAccountUpdateRequestAttributes)`

SetAttributes sets Attributes field to given value.


### GetType

`func (o *ConfluentAccountUpdateRequestData) GetType() ConfluentAccountType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ConfluentAccountUpdateRequestData) GetTypeOk() (*ConfluentAccountType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ConfluentAccountUpdateRequestData) SetType(v ConfluentAccountType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


