# CustomDestinationForwardDestinationHttp

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Auth** | [**CustomDestinationHttpDestinationAuth**](CustomDestinationHttpDestinationAuth.md) |  | 
**Endpoint** | **string** | The destination for which logs will be forwarded to. Must have HTTPS scheme and forwarding back to Datadog is not allowed. | 
**Type** | [**CustomDestinationForwardDestinationHttpType**](CustomDestinationForwardDestinationHttpType.md) |  | [default to HTTP]

## Methods

### NewCustomDestinationForwardDestinationHttp

`func NewCustomDestinationForwardDestinationHttp(auth CustomDestinationHttpDestinationAuth, endpoint string, type_ CustomDestinationForwardDestinationHttpType, ) *CustomDestinationForwardDestinationHttp`

NewCustomDestinationForwardDestinationHttp instantiates a new CustomDestinationForwardDestinationHttp object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCustomDestinationForwardDestinationHttpWithDefaults

`func NewCustomDestinationForwardDestinationHttpWithDefaults() *CustomDestinationForwardDestinationHttp`

NewCustomDestinationForwardDestinationHttpWithDefaults instantiates a new CustomDestinationForwardDestinationHttp object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAuth

`func (o *CustomDestinationForwardDestinationHttp) GetAuth() CustomDestinationHttpDestinationAuth`

GetAuth returns the Auth field if non-nil, zero value otherwise.

### GetAuthOk

`func (o *CustomDestinationForwardDestinationHttp) GetAuthOk() (*CustomDestinationHttpDestinationAuth, bool)`

GetAuthOk returns a tuple with the Auth field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuth

`func (o *CustomDestinationForwardDestinationHttp) SetAuth(v CustomDestinationHttpDestinationAuth)`

SetAuth sets Auth field to given value.


### GetEndpoint

`func (o *CustomDestinationForwardDestinationHttp) GetEndpoint() string`

GetEndpoint returns the Endpoint field if non-nil, zero value otherwise.

### GetEndpointOk

`func (o *CustomDestinationForwardDestinationHttp) GetEndpointOk() (*string, bool)`

GetEndpointOk returns a tuple with the Endpoint field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndpoint

`func (o *CustomDestinationForwardDestinationHttp) SetEndpoint(v string)`

SetEndpoint sets Endpoint field to given value.


### GetType

`func (o *CustomDestinationForwardDestinationHttp) GetType() CustomDestinationForwardDestinationHttpType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *CustomDestinationForwardDestinationHttp) GetTypeOk() (*CustomDestinationForwardDestinationHttpType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *CustomDestinationForwardDestinationHttp) SetType(v CustomDestinationForwardDestinationHttpType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


