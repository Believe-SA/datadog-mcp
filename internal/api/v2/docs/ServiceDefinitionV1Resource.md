# ServiceDefinitionV1Resource

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Name** | **string** | Link name. | 
**Type** | [**ServiceDefinitionV1ResourceType**](ServiceDefinitionV1ResourceType.md) |  | 
**Url** | **string** | Link URL. | 

## Methods

### NewServiceDefinitionV1Resource

`func NewServiceDefinitionV1Resource(name string, type_ ServiceDefinitionV1ResourceType, url string, ) *ServiceDefinitionV1Resource`

NewServiceDefinitionV1Resource instantiates a new ServiceDefinitionV1Resource object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewServiceDefinitionV1ResourceWithDefaults

`func NewServiceDefinitionV1ResourceWithDefaults() *ServiceDefinitionV1Resource`

NewServiceDefinitionV1ResourceWithDefaults instantiates a new ServiceDefinitionV1Resource object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetName

`func (o *ServiceDefinitionV1Resource) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *ServiceDefinitionV1Resource) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *ServiceDefinitionV1Resource) SetName(v string)`

SetName sets Name field to given value.


### GetType

`func (o *ServiceDefinitionV1Resource) GetType() ServiceDefinitionV1ResourceType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ServiceDefinitionV1Resource) GetTypeOk() (*ServiceDefinitionV1ResourceType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ServiceDefinitionV1Resource) SetType(v ServiceDefinitionV1ResourceType)`

SetType sets Type field to given value.


### GetUrl

`func (o *ServiceDefinitionV1Resource) GetUrl() string`

GetUrl returns the Url field if non-nil, zero value otherwise.

### GetUrlOk

`func (o *ServiceDefinitionV1Resource) GetUrlOk() (*string, bool)`

GetUrlOk returns a tuple with the Url field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrl

`func (o *ServiceDefinitionV1Resource) SetUrl(v string)`

SetUrl sets Url field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


