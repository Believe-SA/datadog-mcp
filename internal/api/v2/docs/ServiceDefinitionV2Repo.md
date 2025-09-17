# ServiceDefinitionV2Repo

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Name** | **string** | Repository name. | 
**Provider** | Pointer to **string** | Repository provider. | [optional] 
**Url** | **string** | Repository URL. | 

## Methods

### NewServiceDefinitionV2Repo

`func NewServiceDefinitionV2Repo(name string, url string, ) *ServiceDefinitionV2Repo`

NewServiceDefinitionV2Repo instantiates a new ServiceDefinitionV2Repo object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewServiceDefinitionV2RepoWithDefaults

`func NewServiceDefinitionV2RepoWithDefaults() *ServiceDefinitionV2Repo`

NewServiceDefinitionV2RepoWithDefaults instantiates a new ServiceDefinitionV2Repo object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetName

`func (o *ServiceDefinitionV2Repo) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *ServiceDefinitionV2Repo) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *ServiceDefinitionV2Repo) SetName(v string)`

SetName sets Name field to given value.


### GetProvider

`func (o *ServiceDefinitionV2Repo) GetProvider() string`

GetProvider returns the Provider field if non-nil, zero value otherwise.

### GetProviderOk

`func (o *ServiceDefinitionV2Repo) GetProviderOk() (*string, bool)`

GetProviderOk returns a tuple with the Provider field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProvider

`func (o *ServiceDefinitionV2Repo) SetProvider(v string)`

SetProvider sets Provider field to given value.

### HasProvider

`func (o *ServiceDefinitionV2Repo) HasProvider() bool`

HasProvider returns a boolean if a field has been set.

### GetUrl

`func (o *ServiceDefinitionV2Repo) GetUrl() string`

GetUrl returns the Url field if non-nil, zero value otherwise.

### GetUrlOk

`func (o *ServiceDefinitionV2Repo) GetUrlOk() (*string, bool)`

GetUrlOk returns a tuple with the Url field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrl

`func (o *ServiceDefinitionV2Repo) SetUrl(v string)`

SetUrl sets Url field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


