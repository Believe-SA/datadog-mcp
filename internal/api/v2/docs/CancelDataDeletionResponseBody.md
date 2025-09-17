# CancelDataDeletionResponseBody

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | Pointer to [**DataDeletionResponseItem**](DataDeletionResponseItem.md) |  | [optional] 
**Meta** | Pointer to [**DataDeletionResponseMeta**](DataDeletionResponseMeta.md) |  | [optional] 

## Methods

### NewCancelDataDeletionResponseBody

`func NewCancelDataDeletionResponseBody() *CancelDataDeletionResponseBody`

NewCancelDataDeletionResponseBody instantiates a new CancelDataDeletionResponseBody object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCancelDataDeletionResponseBodyWithDefaults

`func NewCancelDataDeletionResponseBodyWithDefaults() *CancelDataDeletionResponseBody`

NewCancelDataDeletionResponseBodyWithDefaults instantiates a new CancelDataDeletionResponseBody object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *CancelDataDeletionResponseBody) GetData() DataDeletionResponseItem`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *CancelDataDeletionResponseBody) GetDataOk() (*DataDeletionResponseItem, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *CancelDataDeletionResponseBody) SetData(v DataDeletionResponseItem)`

SetData sets Data field to given value.

### HasData

`func (o *CancelDataDeletionResponseBody) HasData() bool`

HasData returns a boolean if a field has been set.

### GetMeta

`func (o *CancelDataDeletionResponseBody) GetMeta() DataDeletionResponseMeta`

GetMeta returns the Meta field if non-nil, zero value otherwise.

### GetMetaOk

`func (o *CancelDataDeletionResponseBody) GetMetaOk() (*DataDeletionResponseMeta, bool)`

GetMetaOk returns a tuple with the Meta field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMeta

`func (o *CancelDataDeletionResponseBody) SetMeta(v DataDeletionResponseMeta)`

SetMeta sets Meta field to given value.

### HasMeta

`func (o *CancelDataDeletionResponseBody) HasMeta() bool`

HasMeta returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


