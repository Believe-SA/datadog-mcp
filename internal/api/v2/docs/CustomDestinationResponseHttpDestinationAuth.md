# CustomDestinationResponseHttpDestinationAuth

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Type** | [**CustomDestinationResponseHttpDestinationAuthCustomHeaderType**](CustomDestinationResponseHttpDestinationAuthCustomHeaderType.md) |  | [default to CUSTOM_HEADER]
**HeaderName** | **string** | The header name of the authentication. | 

## Methods

### NewCustomDestinationResponseHttpDestinationAuth

`func NewCustomDestinationResponseHttpDestinationAuth(type_ CustomDestinationResponseHttpDestinationAuthCustomHeaderType, headerName string, ) *CustomDestinationResponseHttpDestinationAuth`

NewCustomDestinationResponseHttpDestinationAuth instantiates a new CustomDestinationResponseHttpDestinationAuth object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCustomDestinationResponseHttpDestinationAuthWithDefaults

`func NewCustomDestinationResponseHttpDestinationAuthWithDefaults() *CustomDestinationResponseHttpDestinationAuth`

NewCustomDestinationResponseHttpDestinationAuthWithDefaults instantiates a new CustomDestinationResponseHttpDestinationAuth object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetType

`func (o *CustomDestinationResponseHttpDestinationAuth) GetType() CustomDestinationResponseHttpDestinationAuthCustomHeaderType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *CustomDestinationResponseHttpDestinationAuth) GetTypeOk() (*CustomDestinationResponseHttpDestinationAuthCustomHeaderType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *CustomDestinationResponseHttpDestinationAuth) SetType(v CustomDestinationResponseHttpDestinationAuthCustomHeaderType)`

SetType sets Type field to given value.


### GetHeaderName

`func (o *CustomDestinationResponseHttpDestinationAuth) GetHeaderName() string`

GetHeaderName returns the HeaderName field if non-nil, zero value otherwise.

### GetHeaderNameOk

`func (o *CustomDestinationResponseHttpDestinationAuth) GetHeaderNameOk() (*string, bool)`

GetHeaderNameOk returns a tuple with the HeaderName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHeaderName

`func (o *CustomDestinationResponseHttpDestinationAuth) SetHeaderName(v string)`

SetHeaderName sets HeaderName field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


