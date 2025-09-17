# LayerAttributesInterval

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Days** | Pointer to **int32** | The number of days in each rotation cycle. | [optional] 
**Seconds** | Pointer to **int64** | Any additional seconds for the rotation cycle (up to 30 days). | [optional] 

## Methods

### NewLayerAttributesInterval

`func NewLayerAttributesInterval() *LayerAttributesInterval`

NewLayerAttributesInterval instantiates a new LayerAttributesInterval object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewLayerAttributesIntervalWithDefaults

`func NewLayerAttributesIntervalWithDefaults() *LayerAttributesInterval`

NewLayerAttributesIntervalWithDefaults instantiates a new LayerAttributesInterval object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDays

`func (o *LayerAttributesInterval) GetDays() int32`

GetDays returns the Days field if non-nil, zero value otherwise.

### GetDaysOk

`func (o *LayerAttributesInterval) GetDaysOk() (*int32, bool)`

GetDaysOk returns a tuple with the Days field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDays

`func (o *LayerAttributesInterval) SetDays(v int32)`

SetDays sets Days field to given value.

### HasDays

`func (o *LayerAttributesInterval) HasDays() bool`

HasDays returns a boolean if a field has been set.

### GetSeconds

`func (o *LayerAttributesInterval) GetSeconds() int64`

GetSeconds returns the Seconds field if non-nil, zero value otherwise.

### GetSecondsOk

`func (o *LayerAttributesInterval) GetSecondsOk() (*int64, bool)`

GetSecondsOk returns a tuple with the Seconds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSeconds

`func (o *LayerAttributesInterval) SetSeconds(v int64)`

SetSeconds sets Seconds field to given value.

### HasSeconds

`func (o *LayerAttributesInterval) HasSeconds() bool`

HasSeconds returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


