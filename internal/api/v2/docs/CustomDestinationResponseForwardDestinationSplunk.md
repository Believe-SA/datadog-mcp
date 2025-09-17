# CustomDestinationResponseForwardDestinationSplunk

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Endpoint** | **string** | The destination for which logs will be forwarded to. Must have HTTPS scheme and forwarding back to Datadog is not allowed. | 
**Type** | [**CustomDestinationResponseForwardDestinationSplunkType**](CustomDestinationResponseForwardDestinationSplunkType.md) |  | [default to SPLUNK_HEC]

## Methods

### NewCustomDestinationResponseForwardDestinationSplunk

`func NewCustomDestinationResponseForwardDestinationSplunk(endpoint string, type_ CustomDestinationResponseForwardDestinationSplunkType, ) *CustomDestinationResponseForwardDestinationSplunk`

NewCustomDestinationResponseForwardDestinationSplunk instantiates a new CustomDestinationResponseForwardDestinationSplunk object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCustomDestinationResponseForwardDestinationSplunkWithDefaults

`func NewCustomDestinationResponseForwardDestinationSplunkWithDefaults() *CustomDestinationResponseForwardDestinationSplunk`

NewCustomDestinationResponseForwardDestinationSplunkWithDefaults instantiates a new CustomDestinationResponseForwardDestinationSplunk object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEndpoint

`func (o *CustomDestinationResponseForwardDestinationSplunk) GetEndpoint() string`

GetEndpoint returns the Endpoint field if non-nil, zero value otherwise.

### GetEndpointOk

`func (o *CustomDestinationResponseForwardDestinationSplunk) GetEndpointOk() (*string, bool)`

GetEndpointOk returns a tuple with the Endpoint field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndpoint

`func (o *CustomDestinationResponseForwardDestinationSplunk) SetEndpoint(v string)`

SetEndpoint sets Endpoint field to given value.


### GetType

`func (o *CustomDestinationResponseForwardDestinationSplunk) GetType() CustomDestinationResponseForwardDestinationSplunkType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *CustomDestinationResponseForwardDestinationSplunk) GetTypeOk() (*CustomDestinationResponseForwardDestinationSplunkType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *CustomDestinationResponseForwardDestinationSplunk) SetType(v CustomDestinationResponseForwardDestinationSplunkType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


