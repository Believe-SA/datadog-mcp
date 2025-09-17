# RetryStrategy

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Kind** | [**RetryStrategyKind**](RetryStrategyKind.md) |  | 
**Linear** | Pointer to [**RetryStrategyLinear**](RetryStrategyLinear.md) |  | [optional] 

## Methods

### NewRetryStrategy

`func NewRetryStrategy(kind RetryStrategyKind, ) *RetryStrategy`

NewRetryStrategy instantiates a new RetryStrategy object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRetryStrategyWithDefaults

`func NewRetryStrategyWithDefaults() *RetryStrategy`

NewRetryStrategyWithDefaults instantiates a new RetryStrategy object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetKind

`func (o *RetryStrategy) GetKind() RetryStrategyKind`

GetKind returns the Kind field if non-nil, zero value otherwise.

### GetKindOk

`func (o *RetryStrategy) GetKindOk() (*RetryStrategyKind, bool)`

GetKindOk returns a tuple with the Kind field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKind

`func (o *RetryStrategy) SetKind(v RetryStrategyKind)`

SetKind sets Kind field to given value.


### GetLinear

`func (o *RetryStrategy) GetLinear() RetryStrategyLinear`

GetLinear returns the Linear field if non-nil, zero value otherwise.

### GetLinearOk

`func (o *RetryStrategy) GetLinearOk() (*RetryStrategyLinear, bool)`

GetLinearOk returns a tuple with the Linear field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinear

`func (o *RetryStrategy) SetLinear(v RetryStrategyLinear)`

SetLinear sets Linear field to given value.

### HasLinear

`func (o *RetryStrategy) HasLinear() bool`

HasLinear returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


