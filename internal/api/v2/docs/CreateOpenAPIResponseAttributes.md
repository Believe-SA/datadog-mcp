# CreateOpenAPIResponseAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**FailedEndpoints** | Pointer to [**[]OpenAPIEndpoint**](OpenAPIEndpoint.md) | List of endpoints which couldn&#39;t be parsed. | [optional] 

## Methods

### NewCreateOpenAPIResponseAttributes

`func NewCreateOpenAPIResponseAttributes() *CreateOpenAPIResponseAttributes`

NewCreateOpenAPIResponseAttributes instantiates a new CreateOpenAPIResponseAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCreateOpenAPIResponseAttributesWithDefaults

`func NewCreateOpenAPIResponseAttributesWithDefaults() *CreateOpenAPIResponseAttributes`

NewCreateOpenAPIResponseAttributesWithDefaults instantiates a new CreateOpenAPIResponseAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetFailedEndpoints

`func (o *CreateOpenAPIResponseAttributes) GetFailedEndpoints() []OpenAPIEndpoint`

GetFailedEndpoints returns the FailedEndpoints field if non-nil, zero value otherwise.

### GetFailedEndpointsOk

`func (o *CreateOpenAPIResponseAttributes) GetFailedEndpointsOk() (*[]OpenAPIEndpoint, bool)`

GetFailedEndpointsOk returns a tuple with the FailedEndpoints field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFailedEndpoints

`func (o *CreateOpenAPIResponseAttributes) SetFailedEndpoints(v []OpenAPIEndpoint)`

SetFailedEndpoints sets FailedEndpoints field to given value.

### HasFailedEndpoints

`func (o *CreateOpenAPIResponseAttributes) HasFailedEndpoints() bool`

HasFailedEndpoints returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


