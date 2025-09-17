# UpdateOutcomesAsyncRequestData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**UpdateOutcomesAsyncAttributes**](UpdateOutcomesAsyncAttributes.md) |  | [optional] 
**Type** | Pointer to [**UpdateOutcomesAsyncType**](UpdateOutcomesAsyncType.md) |  | [optional] [default to BATCHED_OUTCOME]

## Methods

### NewUpdateOutcomesAsyncRequestData

`func NewUpdateOutcomesAsyncRequestData() *UpdateOutcomesAsyncRequestData`

NewUpdateOutcomesAsyncRequestData instantiates a new UpdateOutcomesAsyncRequestData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUpdateOutcomesAsyncRequestDataWithDefaults

`func NewUpdateOutcomesAsyncRequestDataWithDefaults() *UpdateOutcomesAsyncRequestData`

NewUpdateOutcomesAsyncRequestDataWithDefaults instantiates a new UpdateOutcomesAsyncRequestData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *UpdateOutcomesAsyncRequestData) GetAttributes() UpdateOutcomesAsyncAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *UpdateOutcomesAsyncRequestData) GetAttributesOk() (*UpdateOutcomesAsyncAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *UpdateOutcomesAsyncRequestData) SetAttributes(v UpdateOutcomesAsyncAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *UpdateOutcomesAsyncRequestData) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetType

`func (o *UpdateOutcomesAsyncRequestData) GetType() UpdateOutcomesAsyncType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *UpdateOutcomesAsyncRequestData) GetTypeOk() (*UpdateOutcomesAsyncType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *UpdateOutcomesAsyncRequestData) SetType(v UpdateOutcomesAsyncType)`

SetType sets Type field to given value.

### HasType

`func (o *UpdateOutcomesAsyncRequestData) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


