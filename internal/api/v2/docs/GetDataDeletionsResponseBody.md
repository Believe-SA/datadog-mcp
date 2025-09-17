# GetDataDeletionsResponseBody

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | Pointer to [**[]DataDeletionResponseItem**](DataDeletionResponseItem.md) | The list of data deletion requests that matches the query. | [optional] 
**Meta** | Pointer to [**DataDeletionResponseMeta**](DataDeletionResponseMeta.md) |  | [optional] 

## Methods

### NewGetDataDeletionsResponseBody

`func NewGetDataDeletionsResponseBody() *GetDataDeletionsResponseBody`

NewGetDataDeletionsResponseBody instantiates a new GetDataDeletionsResponseBody object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGetDataDeletionsResponseBodyWithDefaults

`func NewGetDataDeletionsResponseBodyWithDefaults() *GetDataDeletionsResponseBody`

NewGetDataDeletionsResponseBodyWithDefaults instantiates a new GetDataDeletionsResponseBody object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *GetDataDeletionsResponseBody) GetData() []DataDeletionResponseItem`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *GetDataDeletionsResponseBody) GetDataOk() (*[]DataDeletionResponseItem, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *GetDataDeletionsResponseBody) SetData(v []DataDeletionResponseItem)`

SetData sets Data field to given value.

### HasData

`func (o *GetDataDeletionsResponseBody) HasData() bool`

HasData returns a boolean if a field has been set.

### GetMeta

`func (o *GetDataDeletionsResponseBody) GetMeta() DataDeletionResponseMeta`

GetMeta returns the Meta field if non-nil, zero value otherwise.

### GetMetaOk

`func (o *GetDataDeletionsResponseBody) GetMetaOk() (*DataDeletionResponseMeta, bool)`

GetMetaOk returns a tuple with the Meta field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMeta

`func (o *GetDataDeletionsResponseBody) SetMeta(v DataDeletionResponseMeta)`

SetMeta sets Meta field to given value.

### HasMeta

`func (o *GetDataDeletionsResponseBody) HasMeta() bool`

HasMeta returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


