# CustomDestinationResponseForwardDestinationHttp

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Auth** | [**CustomDestinationResponseHttpDestinationAuth**](CustomDestinationResponseHttpDestinationAuth.md) |  | 
**Endpoint** | **string** | The destination for which logs will be forwarded to. Must have HTTPS scheme and forwarding back to Datadog is not allowed. | 
**Type** | [**CustomDestinationResponseForwardDestinationHttpType**](CustomDestinationResponseForwardDestinationHttpType.md) |  | [default to HTTP]

## Methods

### NewCustomDestinationResponseForwardDestinationHttp

`func NewCustomDestinationResponseForwardDestinationHttp(auth CustomDestinationResponseHttpDestinationAuth, endpoint string, type_ CustomDestinationResponseForwardDestinationHttpType, ) *CustomDestinationResponseForwardDestinationHttp`

NewCustomDestinationResponseForwardDestinationHttp instantiates a new CustomDestinationResponseForwardDestinationHttp object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCustomDestinationResponseForwardDestinationHttpWithDefaults

`func NewCustomDestinationResponseForwardDestinationHttpWithDefaults() *CustomDestinationResponseForwardDestinationHttp`

NewCustomDestinationResponseForwardDestinationHttpWithDefaults instantiates a new CustomDestinationResponseForwardDestinationHttp object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAuth

`func (o *CustomDestinationResponseForwardDestinationHttp) GetAuth() CustomDestinationResponseHttpDestinationAuth`

GetAuth returns the Auth field if non-nil, zero value otherwise.

### GetAuthOk

`func (o *CustomDestinationResponseForwardDestinationHttp) GetAuthOk() (*CustomDestinationResponseHttpDestinationAuth, bool)`

GetAuthOk returns a tuple with the Auth field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuth

`func (o *CustomDestinationResponseForwardDestinationHttp) SetAuth(v CustomDestinationResponseHttpDestinationAuth)`

SetAuth sets Auth field to given value.


### GetEndpoint

`func (o *CustomDestinationResponseForwardDestinationHttp) GetEndpoint() string`

GetEndpoint returns the Endpoint field if non-nil, zero value otherwise.

### GetEndpointOk

`func (o *CustomDestinationResponseForwardDestinationHttp) GetEndpointOk() (*string, bool)`

GetEndpointOk returns a tuple with the Endpoint field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndpoint

`func (o *CustomDestinationResponseForwardDestinationHttp) SetEndpoint(v string)`

SetEndpoint sets Endpoint field to given value.


### GetType

`func (o *CustomDestinationResponseForwardDestinationHttp) GetType() CustomDestinationResponseForwardDestinationHttpType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *CustomDestinationResponseForwardDestinationHttp) GetTypeOk() (*CustomDestinationResponseForwardDestinationHttpType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *CustomDestinationResponseForwardDestinationHttp) SetType(v CustomDestinationResponseForwardDestinationHttpType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


