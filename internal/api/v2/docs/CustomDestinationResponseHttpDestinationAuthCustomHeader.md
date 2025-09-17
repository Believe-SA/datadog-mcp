# CustomDestinationResponseHttpDestinationAuthCustomHeader

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**HeaderName** | **string** | The header name of the authentication. | 
**Type** | [**CustomDestinationResponseHttpDestinationAuthCustomHeaderType**](CustomDestinationResponseHttpDestinationAuthCustomHeaderType.md) |  | [default to CUSTOM_HEADER]

## Methods

### NewCustomDestinationResponseHttpDestinationAuthCustomHeader

`func NewCustomDestinationResponseHttpDestinationAuthCustomHeader(headerName string, type_ CustomDestinationResponseHttpDestinationAuthCustomHeaderType, ) *CustomDestinationResponseHttpDestinationAuthCustomHeader`

NewCustomDestinationResponseHttpDestinationAuthCustomHeader instantiates a new CustomDestinationResponseHttpDestinationAuthCustomHeader object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCustomDestinationResponseHttpDestinationAuthCustomHeaderWithDefaults

`func NewCustomDestinationResponseHttpDestinationAuthCustomHeaderWithDefaults() *CustomDestinationResponseHttpDestinationAuthCustomHeader`

NewCustomDestinationResponseHttpDestinationAuthCustomHeaderWithDefaults instantiates a new CustomDestinationResponseHttpDestinationAuthCustomHeader object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetHeaderName

`func (o *CustomDestinationResponseHttpDestinationAuthCustomHeader) GetHeaderName() string`

GetHeaderName returns the HeaderName field if non-nil, zero value otherwise.

### GetHeaderNameOk

`func (o *CustomDestinationResponseHttpDestinationAuthCustomHeader) GetHeaderNameOk() (*string, bool)`

GetHeaderNameOk returns a tuple with the HeaderName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHeaderName

`func (o *CustomDestinationResponseHttpDestinationAuthCustomHeader) SetHeaderName(v string)`

SetHeaderName sets HeaderName field to given value.


### GetType

`func (o *CustomDestinationResponseHttpDestinationAuthCustomHeader) GetType() CustomDestinationResponseHttpDestinationAuthCustomHeaderType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *CustomDestinationResponseHttpDestinationAuthCustomHeader) GetTypeOk() (*CustomDestinationResponseHttpDestinationAuthCustomHeaderType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *CustomDestinationResponseHttpDestinationAuthCustomHeader) SetType(v CustomDestinationResponseHttpDestinationAuthCustomHeaderType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


