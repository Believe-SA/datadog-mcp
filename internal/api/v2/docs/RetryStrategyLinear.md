# RetryStrategyLinear

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Interval** | **string** | The &#x60;RetryStrategyLinear&#x60; &#x60;interval&#x60;. The expected format is the number of seconds ending with an s. For example, 1 day is 86400s | 
**MaxRetries** | **float64** | The &#x60;RetryStrategyLinear&#x60; &#x60;maxRetries&#x60;. | 

## Methods

### NewRetryStrategyLinear

`func NewRetryStrategyLinear(interval string, maxRetries float64, ) *RetryStrategyLinear`

NewRetryStrategyLinear instantiates a new RetryStrategyLinear object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRetryStrategyLinearWithDefaults

`func NewRetryStrategyLinearWithDefaults() *RetryStrategyLinear`

NewRetryStrategyLinearWithDefaults instantiates a new RetryStrategyLinear object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetInterval

`func (o *RetryStrategyLinear) GetInterval() string`

GetInterval returns the Interval field if non-nil, zero value otherwise.

### GetIntervalOk

`func (o *RetryStrategyLinear) GetIntervalOk() (*string, bool)`

GetIntervalOk returns a tuple with the Interval field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInterval

`func (o *RetryStrategyLinear) SetInterval(v string)`

SetInterval sets Interval field to given value.


### GetMaxRetries

`func (o *RetryStrategyLinear) GetMaxRetries() float64`

GetMaxRetries returns the MaxRetries field if non-nil, zero value otherwise.

### GetMaxRetriesOk

`func (o *RetryStrategyLinear) GetMaxRetriesOk() (*float64, bool)`

GetMaxRetriesOk returns a tuple with the MaxRetries field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxRetries

`func (o *RetryStrategyLinear) SetMaxRetries(v float64)`

SetMaxRetries sets MaxRetries field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


