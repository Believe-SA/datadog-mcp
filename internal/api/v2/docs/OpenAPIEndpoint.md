# OpenAPIEndpoint

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Method** | Pointer to **string** | The endpoint method. | [optional] 
**Path** | Pointer to **string** | The endpoint path. | [optional] 

## Methods

### NewOpenAPIEndpoint

`func NewOpenAPIEndpoint() *OpenAPIEndpoint`

NewOpenAPIEndpoint instantiates a new OpenAPIEndpoint object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOpenAPIEndpointWithDefaults

`func NewOpenAPIEndpointWithDefaults() *OpenAPIEndpoint`

NewOpenAPIEndpointWithDefaults instantiates a new OpenAPIEndpoint object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetMethod

`func (o *OpenAPIEndpoint) GetMethod() string`

GetMethod returns the Method field if non-nil, zero value otherwise.

### GetMethodOk

`func (o *OpenAPIEndpoint) GetMethodOk() (*string, bool)`

GetMethodOk returns a tuple with the Method field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMethod

`func (o *OpenAPIEndpoint) SetMethod(v string)`

SetMethod sets Method field to given value.

### HasMethod

`func (o *OpenAPIEndpoint) HasMethod() bool`

HasMethod returns a boolean if a field has been set.

### GetPath

`func (o *OpenAPIEndpoint) GetPath() string`

GetPath returns the Path field if non-nil, zero value otherwise.

### GetPathOk

`func (o *OpenAPIEndpoint) GetPathOk() (*string, bool)`

GetPathOk returns a tuple with the Path field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPath

`func (o *OpenAPIEndpoint) SetPath(v string)`

SetPath sets Path field to given value.

### HasPath

`func (o *OpenAPIEndpoint) HasPath() bool`

HasPath returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


