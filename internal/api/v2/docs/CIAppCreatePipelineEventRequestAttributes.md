# CIAppCreatePipelineEventRequestAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Env** | Pointer to **string** | The Datadog environment. | [optional] 
**ProviderName** | Pointer to **string** | The name of the CI provider. By default, this is \&quot;custom\&quot;. | [optional] 
**Resource** | [**CIAppCreatePipelineEventRequestAttributesResource**](CIAppCreatePipelineEventRequestAttributesResource.md) |  | 
**Service** | Pointer to **string** | If the CI provider is SaaS, use this to differentiate between instances. | [optional] 

## Methods

### NewCIAppCreatePipelineEventRequestAttributes

`func NewCIAppCreatePipelineEventRequestAttributes(resource CIAppCreatePipelineEventRequestAttributesResource, ) *CIAppCreatePipelineEventRequestAttributes`

NewCIAppCreatePipelineEventRequestAttributes instantiates a new CIAppCreatePipelineEventRequestAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCIAppCreatePipelineEventRequestAttributesWithDefaults

`func NewCIAppCreatePipelineEventRequestAttributesWithDefaults() *CIAppCreatePipelineEventRequestAttributes`

NewCIAppCreatePipelineEventRequestAttributesWithDefaults instantiates a new CIAppCreatePipelineEventRequestAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEnv

`func (o *CIAppCreatePipelineEventRequestAttributes) GetEnv() string`

GetEnv returns the Env field if non-nil, zero value otherwise.

### GetEnvOk

`func (o *CIAppCreatePipelineEventRequestAttributes) GetEnvOk() (*string, bool)`

GetEnvOk returns a tuple with the Env field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnv

`func (o *CIAppCreatePipelineEventRequestAttributes) SetEnv(v string)`

SetEnv sets Env field to given value.

### HasEnv

`func (o *CIAppCreatePipelineEventRequestAttributes) HasEnv() bool`

HasEnv returns a boolean if a field has been set.

### GetProviderName

`func (o *CIAppCreatePipelineEventRequestAttributes) GetProviderName() string`

GetProviderName returns the ProviderName field if non-nil, zero value otherwise.

### GetProviderNameOk

`func (o *CIAppCreatePipelineEventRequestAttributes) GetProviderNameOk() (*string, bool)`

GetProviderNameOk returns a tuple with the ProviderName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProviderName

`func (o *CIAppCreatePipelineEventRequestAttributes) SetProviderName(v string)`

SetProviderName sets ProviderName field to given value.

### HasProviderName

`func (o *CIAppCreatePipelineEventRequestAttributes) HasProviderName() bool`

HasProviderName returns a boolean if a field has been set.

### GetResource

`func (o *CIAppCreatePipelineEventRequestAttributes) GetResource() CIAppCreatePipelineEventRequestAttributesResource`

GetResource returns the Resource field if non-nil, zero value otherwise.

### GetResourceOk

`func (o *CIAppCreatePipelineEventRequestAttributes) GetResourceOk() (*CIAppCreatePipelineEventRequestAttributesResource, bool)`

GetResourceOk returns a tuple with the Resource field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResource

`func (o *CIAppCreatePipelineEventRequestAttributes) SetResource(v CIAppCreatePipelineEventRequestAttributesResource)`

SetResource sets Resource field to given value.


### GetService

`func (o *CIAppCreatePipelineEventRequestAttributes) GetService() string`

GetService returns the Service field if non-nil, zero value otherwise.

### GetServiceOk

`func (o *CIAppCreatePipelineEventRequestAttributes) GetServiceOk() (*string, bool)`

GetServiceOk returns a tuple with the Service field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetService

`func (o *CIAppCreatePipelineEventRequestAttributes) SetService(v string)`

SetService sets Service field to given value.

### HasService

`func (o *CIAppCreatePipelineEventRequestAttributes) HasService() bool`

HasService returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


