# ServiceDefinitionV2Link

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Name** | **string** | Link name. | 
**Type** | [**ServiceDefinitionV2LinkType**](ServiceDefinitionV2LinkType.md) |  | 
**Url** | **string** | Link URL. | 

## Methods

### NewServiceDefinitionV2Link

`func NewServiceDefinitionV2Link(name string, type_ ServiceDefinitionV2LinkType, url string, ) *ServiceDefinitionV2Link`

NewServiceDefinitionV2Link instantiates a new ServiceDefinitionV2Link object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewServiceDefinitionV2LinkWithDefaults

`func NewServiceDefinitionV2LinkWithDefaults() *ServiceDefinitionV2Link`

NewServiceDefinitionV2LinkWithDefaults instantiates a new ServiceDefinitionV2Link object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetName

`func (o *ServiceDefinitionV2Link) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *ServiceDefinitionV2Link) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *ServiceDefinitionV2Link) SetName(v string)`

SetName sets Name field to given value.


### GetType

`func (o *ServiceDefinitionV2Link) GetType() ServiceDefinitionV2LinkType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ServiceDefinitionV2Link) GetTypeOk() (*ServiceDefinitionV2LinkType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ServiceDefinitionV2Link) SetType(v ServiceDefinitionV2LinkType)`

SetType sets Type field to given value.


### GetUrl

`func (o *ServiceDefinitionV2Link) GetUrl() string`

GetUrl returns the Url field if non-nil, zero value otherwise.

### GetUrlOk

`func (o *ServiceDefinitionV2Link) GetUrlOk() (*string, bool)`

GetUrlOk returns a tuple with the Url field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrl

`func (o *ServiceDefinitionV2Link) SetUrl(v string)`

SetUrl sets Url field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


