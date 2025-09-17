# ConfluentAccountCreateRequestData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | [**ConfluentAccountCreateRequestAttributes**](ConfluentAccountCreateRequestAttributes.md) |  | 
**Type** | [**ConfluentAccountType**](ConfluentAccountType.md) |  | [default to CONFLUENT_CLOUD_ACCOUNTS]

## Methods

### NewConfluentAccountCreateRequestData

`func NewConfluentAccountCreateRequestData(attributes ConfluentAccountCreateRequestAttributes, type_ ConfluentAccountType, ) *ConfluentAccountCreateRequestData`

NewConfluentAccountCreateRequestData instantiates a new ConfluentAccountCreateRequestData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewConfluentAccountCreateRequestDataWithDefaults

`func NewConfluentAccountCreateRequestDataWithDefaults() *ConfluentAccountCreateRequestData`

NewConfluentAccountCreateRequestDataWithDefaults instantiates a new ConfluentAccountCreateRequestData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *ConfluentAccountCreateRequestData) GetAttributes() ConfluentAccountCreateRequestAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *ConfluentAccountCreateRequestData) GetAttributesOk() (*ConfluentAccountCreateRequestAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *ConfluentAccountCreateRequestData) SetAttributes(v ConfluentAccountCreateRequestAttributes)`

SetAttributes sets Attributes field to given value.


### GetType

`func (o *ConfluentAccountCreateRequestData) GetType() ConfluentAccountType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ConfluentAccountCreateRequestData) GetTypeOk() (*ConfluentAccountType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ConfluentAccountCreateRequestData) SetType(v ConfluentAccountType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


