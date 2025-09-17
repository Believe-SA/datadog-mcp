# ConfluentAccountResponseData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | [**ConfluentAccountResponseAttributes**](ConfluentAccountResponseAttributes.md) |  | 
**Id** | **string** | A randomly generated ID associated with a Confluent account. | 
**Type** | [**ConfluentAccountType**](ConfluentAccountType.md) |  | [default to CONFLUENT_CLOUD_ACCOUNTS]

## Methods

### NewConfluentAccountResponseData

`func NewConfluentAccountResponseData(attributes ConfluentAccountResponseAttributes, id string, type_ ConfluentAccountType, ) *ConfluentAccountResponseData`

NewConfluentAccountResponseData instantiates a new ConfluentAccountResponseData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewConfluentAccountResponseDataWithDefaults

`func NewConfluentAccountResponseDataWithDefaults() *ConfluentAccountResponseData`

NewConfluentAccountResponseDataWithDefaults instantiates a new ConfluentAccountResponseData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *ConfluentAccountResponseData) GetAttributes() ConfluentAccountResponseAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *ConfluentAccountResponseData) GetAttributesOk() (*ConfluentAccountResponseAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *ConfluentAccountResponseData) SetAttributes(v ConfluentAccountResponseAttributes)`

SetAttributes sets Attributes field to given value.


### GetId

`func (o *ConfluentAccountResponseData) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ConfluentAccountResponseData) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ConfluentAccountResponseData) SetId(v string)`

SetId sets Id field to given value.


### GetType

`func (o *ConfluentAccountResponseData) GetType() ConfluentAccountType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ConfluentAccountResponseData) GetTypeOk() (*ConfluentAccountType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ConfluentAccountResponseData) SetType(v ConfluentAccountType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


