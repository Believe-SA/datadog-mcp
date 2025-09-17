# ContainerImageMetaPage

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Cursor** | Pointer to **string** | The cursor used to get the current results, if any. | [optional] 
**Limit** | Pointer to **int32** | Number of results returned | [optional] 
**NextCursor** | Pointer to **string** | The cursor used to get the next results, if any. | [optional] 
**PrevCursor** | Pointer to **NullableString** | The cursor used to get the previous results, if any. | [optional] 
**Total** | Pointer to **int64** | Total number of records that match the query. | [optional] 
**Type** | Pointer to [**ContainerImageMetaPageType**](ContainerImageMetaPageType.md) |  | [optional] [default to CURSOR_LIMIT]

## Methods

### NewContainerImageMetaPage

`func NewContainerImageMetaPage() *ContainerImageMetaPage`

NewContainerImageMetaPage instantiates a new ContainerImageMetaPage object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewContainerImageMetaPageWithDefaults

`func NewContainerImageMetaPageWithDefaults() *ContainerImageMetaPage`

NewContainerImageMetaPageWithDefaults instantiates a new ContainerImageMetaPage object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCursor

`func (o *ContainerImageMetaPage) GetCursor() string`

GetCursor returns the Cursor field if non-nil, zero value otherwise.

### GetCursorOk

`func (o *ContainerImageMetaPage) GetCursorOk() (*string, bool)`

GetCursorOk returns a tuple with the Cursor field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCursor

`func (o *ContainerImageMetaPage) SetCursor(v string)`

SetCursor sets Cursor field to given value.

### HasCursor

`func (o *ContainerImageMetaPage) HasCursor() bool`

HasCursor returns a boolean if a field has been set.

### GetLimit

`func (o *ContainerImageMetaPage) GetLimit() int32`

GetLimit returns the Limit field if non-nil, zero value otherwise.

### GetLimitOk

`func (o *ContainerImageMetaPage) GetLimitOk() (*int32, bool)`

GetLimitOk returns a tuple with the Limit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLimit

`func (o *ContainerImageMetaPage) SetLimit(v int32)`

SetLimit sets Limit field to given value.

### HasLimit

`func (o *ContainerImageMetaPage) HasLimit() bool`

HasLimit returns a boolean if a field has been set.

### GetNextCursor

`func (o *ContainerImageMetaPage) GetNextCursor() string`

GetNextCursor returns the NextCursor field if non-nil, zero value otherwise.

### GetNextCursorOk

`func (o *ContainerImageMetaPage) GetNextCursorOk() (*string, bool)`

GetNextCursorOk returns a tuple with the NextCursor field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNextCursor

`func (o *ContainerImageMetaPage) SetNextCursor(v string)`

SetNextCursor sets NextCursor field to given value.

### HasNextCursor

`func (o *ContainerImageMetaPage) HasNextCursor() bool`

HasNextCursor returns a boolean if a field has been set.

### GetPrevCursor

`func (o *ContainerImageMetaPage) GetPrevCursor() string`

GetPrevCursor returns the PrevCursor field if non-nil, zero value otherwise.

### GetPrevCursorOk

`func (o *ContainerImageMetaPage) GetPrevCursorOk() (*string, bool)`

GetPrevCursorOk returns a tuple with the PrevCursor field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrevCursor

`func (o *ContainerImageMetaPage) SetPrevCursor(v string)`

SetPrevCursor sets PrevCursor field to given value.

### HasPrevCursor

`func (o *ContainerImageMetaPage) HasPrevCursor() bool`

HasPrevCursor returns a boolean if a field has been set.

### SetPrevCursorNil

`func (o *ContainerImageMetaPage) SetPrevCursorNil(b bool)`

 SetPrevCursorNil sets the value for PrevCursor to be an explicit nil

### UnsetPrevCursor
`func (o *ContainerImageMetaPage) UnsetPrevCursor()`

UnsetPrevCursor ensures that no value is present for PrevCursor, not even an explicit nil
### GetTotal

`func (o *ContainerImageMetaPage) GetTotal() int64`

GetTotal returns the Total field if non-nil, zero value otherwise.

### GetTotalOk

`func (o *ContainerImageMetaPage) GetTotalOk() (*int64, bool)`

GetTotalOk returns a tuple with the Total field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotal

`func (o *ContainerImageMetaPage) SetTotal(v int64)`

SetTotal sets Total field to given value.

### HasTotal

`func (o *ContainerImageMetaPage) HasTotal() bool`

HasTotal returns a boolean if a field has been set.

### GetType

`func (o *ContainerImageMetaPage) GetType() ContainerImageMetaPageType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ContainerImageMetaPage) GetTypeOk() (*ContainerImageMetaPageType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ContainerImageMetaPage) SetType(v ContainerImageMetaPageType)`

SetType sets Type field to given value.

### HasType

`func (o *ContainerImageMetaPage) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


