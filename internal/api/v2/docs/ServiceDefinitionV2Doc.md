# ServiceDefinitionV2Doc

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Name** | **string** | Document name. | 
**Provider** | Pointer to **string** | Document provider. | [optional] 
**Url** | **string** | Document URL. | 

## Methods

### NewServiceDefinitionV2Doc

`func NewServiceDefinitionV2Doc(name string, url string, ) *ServiceDefinitionV2Doc`

NewServiceDefinitionV2Doc instantiates a new ServiceDefinitionV2Doc object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewServiceDefinitionV2DocWithDefaults

`func NewServiceDefinitionV2DocWithDefaults() *ServiceDefinitionV2Doc`

NewServiceDefinitionV2DocWithDefaults instantiates a new ServiceDefinitionV2Doc object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetName

`func (o *ServiceDefinitionV2Doc) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *ServiceDefinitionV2Doc) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *ServiceDefinitionV2Doc) SetName(v string)`

SetName sets Name field to given value.


### GetProvider

`func (o *ServiceDefinitionV2Doc) GetProvider() string`

GetProvider returns the Provider field if non-nil, zero value otherwise.

### GetProviderOk

`func (o *ServiceDefinitionV2Doc) GetProviderOk() (*string, bool)`

GetProviderOk returns a tuple with the Provider field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProvider

`func (o *ServiceDefinitionV2Doc) SetProvider(v string)`

SetProvider sets Provider field to given value.

### HasProvider

`func (o *ServiceDefinitionV2Doc) HasProvider() bool`

HasProvider returns a boolean if a field has been set.

### GetUrl

`func (o *ServiceDefinitionV2Doc) GetUrl() string`

GetUrl returns the Url field if non-nil, zero value otherwise.

### GetUrlOk

`func (o *ServiceDefinitionV2Doc) GetUrlOk() (*string, bool)`

GetUrlOk returns a tuple with the Url field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrl

`func (o *ServiceDefinitionV2Doc) SetUrl(v string)`

SetUrl sets Url field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


