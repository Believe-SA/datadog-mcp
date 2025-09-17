# TimeseriesResponseAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Series** | Pointer to [**[]TimeseriesResponseSeries**](TimeseriesResponseSeries.md) | Array of response series. The index here corresponds to the index in the &#x60;formulas&#x60; or &#x60;queries&#x60; array from the request. | [optional] 
**Times** | Pointer to **[]int64** | Array of times, 1-1 match with individual values arrays. | [optional] 
**Values** | Pointer to **[][]*float64** | Array of value-arrays. The index here corresponds to the index in the &#x60;formulas&#x60; or &#x60;queries&#x60; array from the request. | [optional] 

## Methods

### NewTimeseriesResponseAttributes

`func NewTimeseriesResponseAttributes() *TimeseriesResponseAttributes`

NewTimeseriesResponseAttributes instantiates a new TimeseriesResponseAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTimeseriesResponseAttributesWithDefaults

`func NewTimeseriesResponseAttributesWithDefaults() *TimeseriesResponseAttributes`

NewTimeseriesResponseAttributesWithDefaults instantiates a new TimeseriesResponseAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetSeries

`func (o *TimeseriesResponseAttributes) GetSeries() []TimeseriesResponseSeries`

GetSeries returns the Series field if non-nil, zero value otherwise.

### GetSeriesOk

`func (o *TimeseriesResponseAttributes) GetSeriesOk() (*[]TimeseriesResponseSeries, bool)`

GetSeriesOk returns a tuple with the Series field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSeries

`func (o *TimeseriesResponseAttributes) SetSeries(v []TimeseriesResponseSeries)`

SetSeries sets Series field to given value.

### HasSeries

`func (o *TimeseriesResponseAttributes) HasSeries() bool`

HasSeries returns a boolean if a field has been set.

### GetTimes

`func (o *TimeseriesResponseAttributes) GetTimes() []int64`

GetTimes returns the Times field if non-nil, zero value otherwise.

### GetTimesOk

`func (o *TimeseriesResponseAttributes) GetTimesOk() (*[]int64, bool)`

GetTimesOk returns a tuple with the Times field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimes

`func (o *TimeseriesResponseAttributes) SetTimes(v []int64)`

SetTimes sets Times field to given value.

### HasTimes

`func (o *TimeseriesResponseAttributes) HasTimes() bool`

HasTimes returns a boolean if a field has been set.

### GetValues

`func (o *TimeseriesResponseAttributes) GetValues() [][]*float64`

GetValues returns the Values field if non-nil, zero value otherwise.

### GetValuesOk

`func (o *TimeseriesResponseAttributes) GetValuesOk() (*[][]*float64, bool)`

GetValuesOk returns a tuple with the Values field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValues

`func (o *TimeseriesResponseAttributes) SetValues(v [][]*float64)`

SetValues sets Values field to given value.

### HasValues

`func (o *TimeseriesResponseAttributes) HasValues() bool`

HasValues returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


