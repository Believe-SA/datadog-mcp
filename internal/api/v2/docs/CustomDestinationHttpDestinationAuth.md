# CustomDestinationHttpDestinationAuth

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Password** | **string** | The password of the authentication. This field is not returned by the API. | 
**Type** | [**CustomDestinationHttpDestinationAuthCustomHeaderType**](CustomDestinationHttpDestinationAuthCustomHeaderType.md) |  | [default to CUSTOM_HEADER]
**Username** | **string** | The username of the authentication. This field is not returned by the API. | 
**HeaderName** | **string** | The header name of the authentication. | 
**HeaderValue** | **string** | The header value of the authentication. This field is not returned by the API. | 

## Methods

### NewCustomDestinationHttpDestinationAuth

`func NewCustomDestinationHttpDestinationAuth(password string, type_ CustomDestinationHttpDestinationAuthCustomHeaderType, username string, headerName string, headerValue string, ) *CustomDestinationHttpDestinationAuth`

NewCustomDestinationHttpDestinationAuth instantiates a new CustomDestinationHttpDestinationAuth object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCustomDestinationHttpDestinationAuthWithDefaults

`func NewCustomDestinationHttpDestinationAuthWithDefaults() *CustomDestinationHttpDestinationAuth`

NewCustomDestinationHttpDestinationAuthWithDefaults instantiates a new CustomDestinationHttpDestinationAuth object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetPassword

`func (o *CustomDestinationHttpDestinationAuth) GetPassword() string`

GetPassword returns the Password field if non-nil, zero value otherwise.

### GetPasswordOk

`func (o *CustomDestinationHttpDestinationAuth) GetPasswordOk() (*string, bool)`

GetPasswordOk returns a tuple with the Password field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPassword

`func (o *CustomDestinationHttpDestinationAuth) SetPassword(v string)`

SetPassword sets Password field to given value.


### GetType

`func (o *CustomDestinationHttpDestinationAuth) GetType() CustomDestinationHttpDestinationAuthCustomHeaderType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *CustomDestinationHttpDestinationAuth) GetTypeOk() (*CustomDestinationHttpDestinationAuthCustomHeaderType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *CustomDestinationHttpDestinationAuth) SetType(v CustomDestinationHttpDestinationAuthCustomHeaderType)`

SetType sets Type field to given value.


### GetUsername

`func (o *CustomDestinationHttpDestinationAuth) GetUsername() string`

GetUsername returns the Username field if non-nil, zero value otherwise.

### GetUsernameOk

`func (o *CustomDestinationHttpDestinationAuth) GetUsernameOk() (*string, bool)`

GetUsernameOk returns a tuple with the Username field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsername

`func (o *CustomDestinationHttpDestinationAuth) SetUsername(v string)`

SetUsername sets Username field to given value.


### GetHeaderName

`func (o *CustomDestinationHttpDestinationAuth) GetHeaderName() string`

GetHeaderName returns the HeaderName field if non-nil, zero value otherwise.

### GetHeaderNameOk

`func (o *CustomDestinationHttpDestinationAuth) GetHeaderNameOk() (*string, bool)`

GetHeaderNameOk returns a tuple with the HeaderName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHeaderName

`func (o *CustomDestinationHttpDestinationAuth) SetHeaderName(v string)`

SetHeaderName sets HeaderName field to given value.


### GetHeaderValue

`func (o *CustomDestinationHttpDestinationAuth) GetHeaderValue() string`

GetHeaderValue returns the HeaderValue field if non-nil, zero value otherwise.

### GetHeaderValueOk

`func (o *CustomDestinationHttpDestinationAuth) GetHeaderValueOk() (*string, bool)`

GetHeaderValueOk returns a tuple with the HeaderValue field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHeaderValue

`func (o *CustomDestinationHttpDestinationAuth) SetHeaderValue(v string)`

SetHeaderValue sets HeaderValue field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


