# CustomDestinationHttpDestinationAuthCustomHeader

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**HeaderName** | **string** | The header name of the authentication. | 
**HeaderValue** | **string** | The header value of the authentication. This field is not returned by the API. | 
**Type** | [**CustomDestinationHttpDestinationAuthCustomHeaderType**](CustomDestinationHttpDestinationAuthCustomHeaderType.md) |  | [default to CUSTOM_HEADER]

## Methods

### NewCustomDestinationHttpDestinationAuthCustomHeader

`func NewCustomDestinationHttpDestinationAuthCustomHeader(headerName string, headerValue string, type_ CustomDestinationHttpDestinationAuthCustomHeaderType, ) *CustomDestinationHttpDestinationAuthCustomHeader`

NewCustomDestinationHttpDestinationAuthCustomHeader instantiates a new CustomDestinationHttpDestinationAuthCustomHeader object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCustomDestinationHttpDestinationAuthCustomHeaderWithDefaults

`func NewCustomDestinationHttpDestinationAuthCustomHeaderWithDefaults() *CustomDestinationHttpDestinationAuthCustomHeader`

NewCustomDestinationHttpDestinationAuthCustomHeaderWithDefaults instantiates a new CustomDestinationHttpDestinationAuthCustomHeader object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetHeaderName

`func (o *CustomDestinationHttpDestinationAuthCustomHeader) GetHeaderName() string`

GetHeaderName returns the HeaderName field if non-nil, zero value otherwise.

### GetHeaderNameOk

`func (o *CustomDestinationHttpDestinationAuthCustomHeader) GetHeaderNameOk() (*string, bool)`

GetHeaderNameOk returns a tuple with the HeaderName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHeaderName

`func (o *CustomDestinationHttpDestinationAuthCustomHeader) SetHeaderName(v string)`

SetHeaderName sets HeaderName field to given value.


### GetHeaderValue

`func (o *CustomDestinationHttpDestinationAuthCustomHeader) GetHeaderValue() string`

GetHeaderValue returns the HeaderValue field if non-nil, zero value otherwise.

### GetHeaderValueOk

`func (o *CustomDestinationHttpDestinationAuthCustomHeader) GetHeaderValueOk() (*string, bool)`

GetHeaderValueOk returns a tuple with the HeaderValue field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHeaderValue

`func (o *CustomDestinationHttpDestinationAuthCustomHeader) SetHeaderValue(v string)`

SetHeaderValue sets HeaderValue field to given value.


### GetType

`func (o *CustomDestinationHttpDestinationAuthCustomHeader) GetType() CustomDestinationHttpDestinationAuthCustomHeaderType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *CustomDestinationHttpDestinationAuthCustomHeader) GetTypeOk() (*CustomDestinationHttpDestinationAuthCustomHeaderType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *CustomDestinationHttpDestinationAuthCustomHeader) SetType(v CustomDestinationHttpDestinationAuthCustomHeaderType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


