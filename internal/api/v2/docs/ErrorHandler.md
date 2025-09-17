# ErrorHandler

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**FallbackStepName** | **string** | The &#x60;ErrorHandler&#x60; &#x60;fallbackStepName&#x60;. | 
**RetryStrategy** | [**RetryStrategy**](RetryStrategy.md) |  | 

## Methods

### NewErrorHandler

`func NewErrorHandler(fallbackStepName string, retryStrategy RetryStrategy, ) *ErrorHandler`

NewErrorHandler instantiates a new ErrorHandler object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewErrorHandlerWithDefaults

`func NewErrorHandlerWithDefaults() *ErrorHandler`

NewErrorHandlerWithDefaults instantiates a new ErrorHandler object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetFallbackStepName

`func (o *ErrorHandler) GetFallbackStepName() string`

GetFallbackStepName returns the FallbackStepName field if non-nil, zero value otherwise.

### GetFallbackStepNameOk

`func (o *ErrorHandler) GetFallbackStepNameOk() (*string, bool)`

GetFallbackStepNameOk returns a tuple with the FallbackStepName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFallbackStepName

`func (o *ErrorHandler) SetFallbackStepName(v string)`

SetFallbackStepName sets FallbackStepName field to given value.


### GetRetryStrategy

`func (o *ErrorHandler) GetRetryStrategy() RetryStrategy`

GetRetryStrategy returns the RetryStrategy field if non-nil, zero value otherwise.

### GetRetryStrategyOk

`func (o *ErrorHandler) GetRetryStrategyOk() (*RetryStrategy, bool)`

GetRetryStrategyOk returns a tuple with the RetryStrategy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRetryStrategy

`func (o *ErrorHandler) SetRetryStrategy(v RetryStrategy)`

SetRetryStrategy sets RetryStrategy field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


