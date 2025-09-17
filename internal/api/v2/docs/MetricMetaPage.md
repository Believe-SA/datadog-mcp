# MetricMetaPage

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Cursor** | Pointer to **NullableString** | The cursor used to get the current results, if any. | [optional] 
**Limit** | Pointer to **int32** | Number of results returned | [optional] 
**NextCursor** | Pointer to **NullableString** | The cursor used to get the next results, if any. | [optional] 
**Type** | Pointer to [**MetricMetaPageType**](MetricMetaPageType.md) |  | [optional] [default to CURSOR_LIMIT]

## Methods

### NewMetricMetaPage

`func NewMetricMetaPage() *MetricMetaPage`

NewMetricMetaPage instantiates a new MetricMetaPage object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMetricMetaPageWithDefaults

`func NewMetricMetaPageWithDefaults() *MetricMetaPage`

NewMetricMetaPageWithDefaults instantiates a new MetricMetaPage object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCursor

`func (o *MetricMetaPage) GetCursor() string`

GetCursor returns the Cursor field if non-nil, zero value otherwise.

### GetCursorOk

`func (o *MetricMetaPage) GetCursorOk() (*string, bool)`

GetCursorOk returns a tuple with the Cursor field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCursor

`func (o *MetricMetaPage) SetCursor(v string)`

SetCursor sets Cursor field to given value.

### HasCursor

`func (o *MetricMetaPage) HasCursor() bool`

HasCursor returns a boolean if a field has been set.

### SetCursorNil

`func (o *MetricMetaPage) SetCursorNil(b bool)`

 SetCursorNil sets the value for Cursor to be an explicit nil

### UnsetCursor
`func (o *MetricMetaPage) UnsetCursor()`

UnsetCursor ensures that no value is present for Cursor, not even an explicit nil
### GetLimit

`func (o *MetricMetaPage) GetLimit() int32`

GetLimit returns the Limit field if non-nil, zero value otherwise.

### GetLimitOk

`func (o *MetricMetaPage) GetLimitOk() (*int32, bool)`

GetLimitOk returns a tuple with the Limit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLimit

`func (o *MetricMetaPage) SetLimit(v int32)`

SetLimit sets Limit field to given value.

### HasLimit

`func (o *MetricMetaPage) HasLimit() bool`

HasLimit returns a boolean if a field has been set.

### GetNextCursor

`func (o *MetricMetaPage) GetNextCursor() string`

GetNextCursor returns the NextCursor field if non-nil, zero value otherwise.

### GetNextCursorOk

`func (o *MetricMetaPage) GetNextCursorOk() (*string, bool)`

GetNextCursorOk returns a tuple with the NextCursor field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNextCursor

`func (o *MetricMetaPage) SetNextCursor(v string)`

SetNextCursor sets NextCursor field to given value.

### HasNextCursor

`func (o *MetricMetaPage) HasNextCursor() bool`

HasNextCursor returns a boolean if a field has been set.

### SetNextCursorNil

`func (o *MetricMetaPage) SetNextCursorNil(b bool)`

 SetNextCursorNil sets the value for NextCursor to be an explicit nil

### UnsetNextCursor
`func (o *MetricMetaPage) UnsetNextCursor()`

UnsetNextCursor ensures that no value is present for NextCursor, not even an explicit nil
### GetType

`func (o *MetricMetaPage) GetType() MetricMetaPageType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *MetricMetaPage) GetTypeOk() (*MetricMetaPageType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *MetricMetaPage) SetType(v MetricMetaPageType)`

SetType sets Type field to given value.

### HasType

`func (o *MetricMetaPage) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


