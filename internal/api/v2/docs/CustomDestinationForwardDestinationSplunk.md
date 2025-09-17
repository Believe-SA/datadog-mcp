# CustomDestinationForwardDestinationSplunk

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AccessToken** | **string** | Access token of the Splunk HTTP Event Collector. This field is not returned by the API. | 
**Endpoint** | **string** | The destination for which logs will be forwarded to. Must have HTTPS scheme and forwarding back to Datadog is not allowed. | 
**Type** | [**CustomDestinationForwardDestinationSplunkType**](CustomDestinationForwardDestinationSplunkType.md) |  | [default to SPLUNK_HEC]

## Methods

### NewCustomDestinationForwardDestinationSplunk

`func NewCustomDestinationForwardDestinationSplunk(accessToken string, endpoint string, type_ CustomDestinationForwardDestinationSplunkType, ) *CustomDestinationForwardDestinationSplunk`

NewCustomDestinationForwardDestinationSplunk instantiates a new CustomDestinationForwardDestinationSplunk object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCustomDestinationForwardDestinationSplunkWithDefaults

`func NewCustomDestinationForwardDestinationSplunkWithDefaults() *CustomDestinationForwardDestinationSplunk`

NewCustomDestinationForwardDestinationSplunkWithDefaults instantiates a new CustomDestinationForwardDestinationSplunk object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAccessToken

`func (o *CustomDestinationForwardDestinationSplunk) GetAccessToken() string`

GetAccessToken returns the AccessToken field if non-nil, zero value otherwise.

### GetAccessTokenOk

`func (o *CustomDestinationForwardDestinationSplunk) GetAccessTokenOk() (*string, bool)`

GetAccessTokenOk returns a tuple with the AccessToken field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccessToken

`func (o *CustomDestinationForwardDestinationSplunk) SetAccessToken(v string)`

SetAccessToken sets AccessToken field to given value.


### GetEndpoint

`func (o *CustomDestinationForwardDestinationSplunk) GetEndpoint() string`

GetEndpoint returns the Endpoint field if non-nil, zero value otherwise.

### GetEndpointOk

`func (o *CustomDestinationForwardDestinationSplunk) GetEndpointOk() (*string, bool)`

GetEndpointOk returns a tuple with the Endpoint field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndpoint

`func (o *CustomDestinationForwardDestinationSplunk) SetEndpoint(v string)`

SetEndpoint sets Endpoint field to given value.


### GetType

`func (o *CustomDestinationForwardDestinationSplunk) GetType() CustomDestinationForwardDestinationSplunkType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *CustomDestinationForwardDestinationSplunk) GetTypeOk() (*CustomDestinationForwardDestinationSplunkType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *CustomDestinationForwardDestinationSplunk) SetType(v CustomDestinationForwardDestinationSplunkType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


