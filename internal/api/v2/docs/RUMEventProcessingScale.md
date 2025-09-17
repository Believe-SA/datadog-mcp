# RUMEventProcessingScale

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**LastModifiedAt** | Pointer to **int64** | Timestamp in milliseconds when this scale was last modified. | [optional] 
**State** | Pointer to [**RUMEventProcessingState**](RUMEventProcessingState.md) |  | [optional] 

## Methods

### NewRUMEventProcessingScale

`func NewRUMEventProcessingScale() *RUMEventProcessingScale`

NewRUMEventProcessingScale instantiates a new RUMEventProcessingScale object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRUMEventProcessingScaleWithDefaults

`func NewRUMEventProcessingScaleWithDefaults() *RUMEventProcessingScale`

NewRUMEventProcessingScaleWithDefaults instantiates a new RUMEventProcessingScale object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetLastModifiedAt

`func (o *RUMEventProcessingScale) GetLastModifiedAt() int64`

GetLastModifiedAt returns the LastModifiedAt field if non-nil, zero value otherwise.

### GetLastModifiedAtOk

`func (o *RUMEventProcessingScale) GetLastModifiedAtOk() (*int64, bool)`

GetLastModifiedAtOk returns a tuple with the LastModifiedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastModifiedAt

`func (o *RUMEventProcessingScale) SetLastModifiedAt(v int64)`

SetLastModifiedAt sets LastModifiedAt field to given value.

### HasLastModifiedAt

`func (o *RUMEventProcessingScale) HasLastModifiedAt() bool`

HasLastModifiedAt returns a boolean if a field has been set.

### GetState

`func (o *RUMEventProcessingScale) GetState() RUMEventProcessingState`

GetState returns the State field if non-nil, zero value otherwise.

### GetStateOk

`func (o *RUMEventProcessingScale) GetStateOk() (*RUMEventProcessingState, bool)`

GetStateOk returns a tuple with the State field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetState

`func (o *RUMEventProcessingScale) SetState(v RUMEventProcessingState)`

SetState sets State field to given value.

### HasState

`func (o *RUMEventProcessingScale) HasState() bool`

HasState returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


