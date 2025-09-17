# ServiceDefinitionV2Dot1Link

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Name** | **string** | Link name. | 
**Provider** | Pointer to **string** | Link provider. | [optional] 
**Type** | [**ServiceDefinitionV2Dot1LinkType**](ServiceDefinitionV2Dot1LinkType.md) |  | 
**Url** | **string** | Link URL. | 

## Methods

### NewServiceDefinitionV2Dot1Link

`func NewServiceDefinitionV2Dot1Link(name string, type_ ServiceDefinitionV2Dot1LinkType, url string, ) *ServiceDefinitionV2Dot1Link`

NewServiceDefinitionV2Dot1Link instantiates a new ServiceDefinitionV2Dot1Link object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewServiceDefinitionV2Dot1LinkWithDefaults

`func NewServiceDefinitionV2Dot1LinkWithDefaults() *ServiceDefinitionV2Dot1Link`

NewServiceDefinitionV2Dot1LinkWithDefaults instantiates a new ServiceDefinitionV2Dot1Link object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetName

`func (o *ServiceDefinitionV2Dot1Link) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *ServiceDefinitionV2Dot1Link) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *ServiceDefinitionV2Dot1Link) SetName(v string)`

SetName sets Name field to given value.


### GetProvider

`func (o *ServiceDefinitionV2Dot1Link) GetProvider() string`

GetProvider returns the Provider field if non-nil, zero value otherwise.

### GetProviderOk

`func (o *ServiceDefinitionV2Dot1Link) GetProviderOk() (*string, bool)`

GetProviderOk returns a tuple with the Provider field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProvider

`func (o *ServiceDefinitionV2Dot1Link) SetProvider(v string)`

SetProvider sets Provider field to given value.

### HasProvider

`func (o *ServiceDefinitionV2Dot1Link) HasProvider() bool`

HasProvider returns a boolean if a field has been set.

### GetType

`func (o *ServiceDefinitionV2Dot1Link) GetType() ServiceDefinitionV2Dot1LinkType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ServiceDefinitionV2Dot1Link) GetTypeOk() (*ServiceDefinitionV2Dot1LinkType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ServiceDefinitionV2Dot1Link) SetType(v ServiceDefinitionV2Dot1LinkType)`

SetType sets Type field to given value.


### GetUrl

`func (o *ServiceDefinitionV2Dot1Link) GetUrl() string`

GetUrl returns the Url field if non-nil, zero value otherwise.

### GetUrlOk

`func (o *ServiceDefinitionV2Dot1Link) GetUrlOk() (*string, bool)`

GetUrlOk returns a tuple with the Url field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrl

`func (o *ServiceDefinitionV2Dot1Link) SetUrl(v string)`

SetUrl sets Url field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


