# ContainerMetaPage

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Cursor** | Pointer to **string** | The cursor used to get the current results, if any. | [optional] 
**Limit** | Pointer to **int32** | Number of results returned | [optional] 
**NextCursor** | Pointer to **string** | The cursor used to get the next results, if any. | [optional] 
**PrevCursor** | Pointer to **NullableString** | The cursor used to get the previous results, if any. | [optional] 
**Total** | Pointer to **int64** | Total number of records that match the query. | [optional] 
**Type** | Pointer to [**ContainerMetaPageType**](ContainerMetaPageType.md) |  | [optional] [default to CURSOR_LIMIT]

## Methods

### NewContainerMetaPage

`func NewContainerMetaPage() *ContainerMetaPage`

NewContainerMetaPage instantiates a new ContainerMetaPage object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewContainerMetaPageWithDefaults

`func NewContainerMetaPageWithDefaults() *ContainerMetaPage`

NewContainerMetaPageWithDefaults instantiates a new ContainerMetaPage object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCursor

`func (o *ContainerMetaPage) GetCursor() string`

GetCursor returns the Cursor field if non-nil, zero value otherwise.

### GetCursorOk

`func (o *ContainerMetaPage) GetCursorOk() (*string, bool)`

GetCursorOk returns a tuple with the Cursor field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCursor

`func (o *ContainerMetaPage) SetCursor(v string)`

SetCursor sets Cursor field to given value.

### HasCursor

`func (o *ContainerMetaPage) HasCursor() bool`

HasCursor returns a boolean if a field has been set.

### GetLimit

`func (o *ContainerMetaPage) GetLimit() int32`

GetLimit returns the Limit field if non-nil, zero value otherwise.

### GetLimitOk

`func (o *ContainerMetaPage) GetLimitOk() (*int32, bool)`

GetLimitOk returns a tuple with the Limit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLimit

`func (o *ContainerMetaPage) SetLimit(v int32)`

SetLimit sets Limit field to given value.

### HasLimit

`func (o *ContainerMetaPage) HasLimit() bool`

HasLimit returns a boolean if a field has been set.

### GetNextCursor

`func (o *ContainerMetaPage) GetNextCursor() string`

GetNextCursor returns the NextCursor field if non-nil, zero value otherwise.

### GetNextCursorOk

`func (o *ContainerMetaPage) GetNextCursorOk() (*string, bool)`

GetNextCursorOk returns a tuple with the NextCursor field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNextCursor

`func (o *ContainerMetaPage) SetNextCursor(v string)`

SetNextCursor sets NextCursor field to given value.

### HasNextCursor

`func (o *ContainerMetaPage) HasNextCursor() bool`

HasNextCursor returns a boolean if a field has been set.

### GetPrevCursor

`func (o *ContainerMetaPage) GetPrevCursor() string`

GetPrevCursor returns the PrevCursor field if non-nil, zero value otherwise.

### GetPrevCursorOk

`func (o *ContainerMetaPage) GetPrevCursorOk() (*string, bool)`

GetPrevCursorOk returns a tuple with the PrevCursor field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrevCursor

`func (o *ContainerMetaPage) SetPrevCursor(v string)`

SetPrevCursor sets PrevCursor field to given value.

### HasPrevCursor

`func (o *ContainerMetaPage) HasPrevCursor() bool`

HasPrevCursor returns a boolean if a field has been set.

### SetPrevCursorNil

`func (o *ContainerMetaPage) SetPrevCursorNil(b bool)`

 SetPrevCursorNil sets the value for PrevCursor to be an explicit nil

### UnsetPrevCursor
`func (o *ContainerMetaPage) UnsetPrevCursor()`

UnsetPrevCursor ensures that no value is present for PrevCursor, not even an explicit nil
### GetTotal

`func (o *ContainerMetaPage) GetTotal() int64`

GetTotal returns the Total field if non-nil, zero value otherwise.

### GetTotalOk

`func (o *ContainerMetaPage) GetTotalOk() (*int64, bool)`

GetTotalOk returns a tuple with the Total field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotal

`func (o *ContainerMetaPage) SetTotal(v int64)`

SetTotal sets Total field to given value.

### HasTotal

`func (o *ContainerMetaPage) HasTotal() bool`

HasTotal returns a boolean if a field has been set.

### GetType

`func (o *ContainerMetaPage) GetType() ContainerMetaPageType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ContainerMetaPage) GetTypeOk() (*ContainerMetaPageType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ContainerMetaPage) SetType(v ContainerMetaPageType)`

SetType sets Type field to given value.

### HasType

`func (o *ContainerMetaPage) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


