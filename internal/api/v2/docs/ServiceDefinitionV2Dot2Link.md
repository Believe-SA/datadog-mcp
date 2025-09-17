# ServiceDefinitionV2Dot2Link

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Name** | **string** | Link name. | 
**Provider** | Pointer to **string** | Link provider. | [optional] 
**Type** | **string** | Link type. Datadog recognizes the following types: &#x60;runbook&#x60;, &#x60;doc&#x60;, &#x60;repo&#x60;, &#x60;dashboard&#x60;, and &#x60;other&#x60;. | 
**Url** | **string** | Link URL. | 

## Methods

### NewServiceDefinitionV2Dot2Link

`func NewServiceDefinitionV2Dot2Link(name string, type_ string, url string, ) *ServiceDefinitionV2Dot2Link`

NewServiceDefinitionV2Dot2Link instantiates a new ServiceDefinitionV2Dot2Link object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewServiceDefinitionV2Dot2LinkWithDefaults

`func NewServiceDefinitionV2Dot2LinkWithDefaults() *ServiceDefinitionV2Dot2Link`

NewServiceDefinitionV2Dot2LinkWithDefaults instantiates a new ServiceDefinitionV2Dot2Link object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetName

`func (o *ServiceDefinitionV2Dot2Link) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *ServiceDefinitionV2Dot2Link) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *ServiceDefinitionV2Dot2Link) SetName(v string)`

SetName sets Name field to given value.


### GetProvider

`func (o *ServiceDefinitionV2Dot2Link) GetProvider() string`

GetProvider returns the Provider field if non-nil, zero value otherwise.

### GetProviderOk

`func (o *ServiceDefinitionV2Dot2Link) GetProviderOk() (*string, bool)`

GetProviderOk returns a tuple with the Provider field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProvider

`func (o *ServiceDefinitionV2Dot2Link) SetProvider(v string)`

SetProvider sets Provider field to given value.

### HasProvider

`func (o *ServiceDefinitionV2Dot2Link) HasProvider() bool`

HasProvider returns a boolean if a field has been set.

### GetType

`func (o *ServiceDefinitionV2Dot2Link) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ServiceDefinitionV2Dot2Link) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ServiceDefinitionV2Dot2Link) SetType(v string)`

SetType sets Type field to given value.


### GetUrl

`func (o *ServiceDefinitionV2Dot2Link) GetUrl() string`

GetUrl returns the Url field if non-nil, zero value otherwise.

### GetUrlOk

`func (o *ServiceDefinitionV2Dot2Link) GetUrlOk() (*string, bool)`

GetUrlOk returns a tuple with the Url field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrl

`func (o *ServiceDefinitionV2Dot2Link) SetUrl(v string)`

SetUrl sets Url field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


