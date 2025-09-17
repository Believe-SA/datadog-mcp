# CompletionGate

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CompletionCondition** | [**CompletionCondition**](CompletionCondition.md) |  | 
**RetryStrategy** | [**RetryStrategy**](RetryStrategy.md) |  | 

## Methods

### NewCompletionGate

`func NewCompletionGate(completionCondition CompletionCondition, retryStrategy RetryStrategy, ) *CompletionGate`

NewCompletionGate instantiates a new CompletionGate object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCompletionGateWithDefaults

`func NewCompletionGateWithDefaults() *CompletionGate`

NewCompletionGateWithDefaults instantiates a new CompletionGate object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCompletionCondition

`func (o *CompletionGate) GetCompletionCondition() CompletionCondition`

GetCompletionCondition returns the CompletionCondition field if non-nil, zero value otherwise.

### GetCompletionConditionOk

`func (o *CompletionGate) GetCompletionConditionOk() (*CompletionCondition, bool)`

GetCompletionConditionOk returns a tuple with the CompletionCondition field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCompletionCondition

`func (o *CompletionGate) SetCompletionCondition(v CompletionCondition)`

SetCompletionCondition sets CompletionCondition field to given value.


### GetRetryStrategy

`func (o *CompletionGate) GetRetryStrategy() RetryStrategy`

GetRetryStrategy returns the RetryStrategy field if non-nil, zero value otherwise.

### GetRetryStrategyOk

`func (o *CompletionGate) GetRetryStrategyOk() (*RetryStrategy, bool)`

GetRetryStrategyOk returns a tuple with the RetryStrategy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRetryStrategy

`func (o *CompletionGate) SetRetryStrategy(v RetryStrategy)`

SetRetryStrategy sets RetryStrategy field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


