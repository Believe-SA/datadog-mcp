# HTTPCIAppErrors

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Errors** | Pointer to [**[]HTTPCIAppError**](HTTPCIAppError.md) | Structured errors. | [optional] 

## Methods

### NewHTTPCIAppErrors

`func NewHTTPCIAppErrors() *HTTPCIAppErrors`

NewHTTPCIAppErrors instantiates a new HTTPCIAppErrors object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHTTPCIAppErrorsWithDefaults

`func NewHTTPCIAppErrorsWithDefaults() *HTTPCIAppErrors`

NewHTTPCIAppErrorsWithDefaults instantiates a new HTTPCIAppErrors object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetErrors

`func (o *HTTPCIAppErrors) GetErrors() []HTTPCIAppError`

GetErrors returns the Errors field if non-nil, zero value otherwise.

### GetErrorsOk

`func (o *HTTPCIAppErrors) GetErrorsOk() (*[]HTTPCIAppError, bool)`

GetErrorsOk returns a tuple with the Errors field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetErrors

`func (o *HTTPCIAppErrors) SetErrors(v []HTTPCIAppError)`

SetErrors sets Errors field to given value.

### HasErrors

`func (o *HTTPCIAppErrors) HasErrors() bool`

HasErrors returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


