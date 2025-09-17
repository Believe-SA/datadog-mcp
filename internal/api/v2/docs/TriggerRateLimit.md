# TriggerRateLimit

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Count** | Pointer to **int64** | The &#x60;TriggerRateLimit&#x60; &#x60;count&#x60;. | [optional] 
**Interval** | Pointer to **string** | The &#x60;TriggerRateLimit&#x60; &#x60;interval&#x60;. The expected format is the number of seconds ending with an s. For example, 1 day is 86400s | [optional] 

## Methods

### NewTriggerRateLimit

`func NewTriggerRateLimit() *TriggerRateLimit`

NewTriggerRateLimit instantiates a new TriggerRateLimit object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTriggerRateLimitWithDefaults

`func NewTriggerRateLimitWithDefaults() *TriggerRateLimit`

NewTriggerRateLimitWithDefaults instantiates a new TriggerRateLimit object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCount

`func (o *TriggerRateLimit) GetCount() int64`

GetCount returns the Count field if non-nil, zero value otherwise.

### GetCountOk

`func (o *TriggerRateLimit) GetCountOk() (*int64, bool)`

GetCountOk returns a tuple with the Count field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCount

`func (o *TriggerRateLimit) SetCount(v int64)`

SetCount sets Count field to given value.

### HasCount

`func (o *TriggerRateLimit) HasCount() bool`

HasCount returns a boolean if a field has been set.

### GetInterval

`func (o *TriggerRateLimit) GetInterval() string`

GetInterval returns the Interval field if non-nil, zero value otherwise.

### GetIntervalOk

`func (o *TriggerRateLimit) GetIntervalOk() (*string, bool)`

GetIntervalOk returns a tuple with the Interval field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInterval

`func (o *TriggerRateLimit) SetInterval(v string)`

SetInterval sets Interval field to given value.

### HasInterval

`func (o *TriggerRateLimit) HasInterval() bool`

HasInterval returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


