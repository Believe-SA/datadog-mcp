# HTTPToken

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Name** | **string** | The &#x60;HTTPToken&#x60; &#x60;name&#x60;. | 
**Type** | [**TokenType**](TokenType.md) |  | 
**Value** | **string** | The &#x60;HTTPToken&#x60; &#x60;value&#x60;. | 

## Methods

### NewHTTPToken

`func NewHTTPToken(name string, type_ TokenType, value string, ) *HTTPToken`

NewHTTPToken instantiates a new HTTPToken object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHTTPTokenWithDefaults

`func NewHTTPTokenWithDefaults() *HTTPToken`

NewHTTPTokenWithDefaults instantiates a new HTTPToken object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetName

`func (o *HTTPToken) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *HTTPToken) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *HTTPToken) SetName(v string)`

SetName sets Name field to given value.


### GetType

`func (o *HTTPToken) GetType() TokenType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *HTTPToken) GetTypeOk() (*TokenType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *HTTPToken) SetType(v TokenType)`

SetType sets Type field to given value.


### GetValue

`func (o *HTTPToken) GetValue() string`

GetValue returns the Value field if non-nil, zero value otherwise.

### GetValueOk

`func (o *HTTPToken) GetValueOk() (*string, bool)`

GetValueOk returns a tuple with the Value field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValue

`func (o *HTTPToken) SetValue(v string)`

SetValue sets Value field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


