# OutcomesBatchRequestData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**OutcomesBatchAttributes**](OutcomesBatchAttributes.md) |  | [optional] 
**Type** | Pointer to [**OutcomesBatchType**](OutcomesBatchType.md) |  | [optional] [default to BATCHED_OUTCOME]

## Methods

### NewOutcomesBatchRequestData

`func NewOutcomesBatchRequestData() *OutcomesBatchRequestData`

NewOutcomesBatchRequestData instantiates a new OutcomesBatchRequestData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOutcomesBatchRequestDataWithDefaults

`func NewOutcomesBatchRequestDataWithDefaults() *OutcomesBatchRequestData`

NewOutcomesBatchRequestDataWithDefaults instantiates a new OutcomesBatchRequestData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *OutcomesBatchRequestData) GetAttributes() OutcomesBatchAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *OutcomesBatchRequestData) GetAttributesOk() (*OutcomesBatchAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *OutcomesBatchRequestData) SetAttributes(v OutcomesBatchAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *OutcomesBatchRequestData) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetType

`func (o *OutcomesBatchRequestData) GetType() OutcomesBatchType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *OutcomesBatchRequestData) GetTypeOk() (*OutcomesBatchType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *OutcomesBatchRequestData) SetType(v OutcomesBatchType)`

SetType sets Type field to given value.

### HasType

`func (o *OutcomesBatchRequestData) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


