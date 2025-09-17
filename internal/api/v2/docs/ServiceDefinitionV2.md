# ServiceDefinitionV2

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Contacts** | Pointer to [**[]ServiceDefinitionV2Contact**](ServiceDefinitionV2Contact.md) | A list of contacts related to the services. | [optional] 
**DdService** | **string** | Unique identifier of the service. Must be unique across all services and is used to match with a service in Datadog. | 
**DdTeam** | Pointer to **string** | Experimental feature. A Team handle that matches a Team in the Datadog Teams product. | [optional] 
**Docs** | Pointer to [**[]ServiceDefinitionV2Doc**](ServiceDefinitionV2Doc.md) | A list of documentation related to the services. | [optional] 
**Extensions** | Pointer to **map[string]interface{}** | Extensions to V2 schema. | [optional] 
**Integrations** | Pointer to [**ServiceDefinitionV2Integrations**](ServiceDefinitionV2Integrations.md) |  | [optional] 
**Links** | Pointer to [**[]ServiceDefinitionV2Link**](ServiceDefinitionV2Link.md) | A list of links related to the services. | [optional] 
**Repos** | Pointer to [**[]ServiceDefinitionV2Repo**](ServiceDefinitionV2Repo.md) | A list of code repositories related to the services. | [optional] 
**SchemaVersion** | [**ServiceDefinitionV2Version**](ServiceDefinitionV2Version.md) |  | [default to V2]
**Tags** | Pointer to **[]string** | A set of custom tags. | [optional] 
**Team** | Pointer to **string** | Team that owns the service. | [optional] 

## Methods

### NewServiceDefinitionV2

`func NewServiceDefinitionV2(ddService string, schemaVersion ServiceDefinitionV2Version, ) *ServiceDefinitionV2`

NewServiceDefinitionV2 instantiates a new ServiceDefinitionV2 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewServiceDefinitionV2WithDefaults

`func NewServiceDefinitionV2WithDefaults() *ServiceDefinitionV2`

NewServiceDefinitionV2WithDefaults instantiates a new ServiceDefinitionV2 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetContacts

`func (o *ServiceDefinitionV2) GetContacts() []ServiceDefinitionV2Contact`

GetContacts returns the Contacts field if non-nil, zero value otherwise.

### GetContactsOk

`func (o *ServiceDefinitionV2) GetContactsOk() (*[]ServiceDefinitionV2Contact, bool)`

GetContactsOk returns a tuple with the Contacts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContacts

`func (o *ServiceDefinitionV2) SetContacts(v []ServiceDefinitionV2Contact)`

SetContacts sets Contacts field to given value.

### HasContacts

`func (o *ServiceDefinitionV2) HasContacts() bool`

HasContacts returns a boolean if a field has been set.

### GetDdService

`func (o *ServiceDefinitionV2) GetDdService() string`

GetDdService returns the DdService field if non-nil, zero value otherwise.

### GetDdServiceOk

`func (o *ServiceDefinitionV2) GetDdServiceOk() (*string, bool)`

GetDdServiceOk returns a tuple with the DdService field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDdService

`func (o *ServiceDefinitionV2) SetDdService(v string)`

SetDdService sets DdService field to given value.


### GetDdTeam

`func (o *ServiceDefinitionV2) GetDdTeam() string`

GetDdTeam returns the DdTeam field if non-nil, zero value otherwise.

### GetDdTeamOk

`func (o *ServiceDefinitionV2) GetDdTeamOk() (*string, bool)`

GetDdTeamOk returns a tuple with the DdTeam field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDdTeam

`func (o *ServiceDefinitionV2) SetDdTeam(v string)`

SetDdTeam sets DdTeam field to given value.

### HasDdTeam

`func (o *ServiceDefinitionV2) HasDdTeam() bool`

HasDdTeam returns a boolean if a field has been set.

### GetDocs

`func (o *ServiceDefinitionV2) GetDocs() []ServiceDefinitionV2Doc`

GetDocs returns the Docs field if non-nil, zero value otherwise.

### GetDocsOk

`func (o *ServiceDefinitionV2) GetDocsOk() (*[]ServiceDefinitionV2Doc, bool)`

GetDocsOk returns a tuple with the Docs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDocs

`func (o *ServiceDefinitionV2) SetDocs(v []ServiceDefinitionV2Doc)`

SetDocs sets Docs field to given value.

### HasDocs

`func (o *ServiceDefinitionV2) HasDocs() bool`

HasDocs returns a boolean if a field has been set.

### GetExtensions

`func (o *ServiceDefinitionV2) GetExtensions() map[string]interface{}`

GetExtensions returns the Extensions field if non-nil, zero value otherwise.

### GetExtensionsOk

`func (o *ServiceDefinitionV2) GetExtensionsOk() (*map[string]interface{}, bool)`

GetExtensionsOk returns a tuple with the Extensions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExtensions

`func (o *ServiceDefinitionV2) SetExtensions(v map[string]interface{})`

SetExtensions sets Extensions field to given value.

### HasExtensions

`func (o *ServiceDefinitionV2) HasExtensions() bool`

HasExtensions returns a boolean if a field has been set.

### GetIntegrations

`func (o *ServiceDefinitionV2) GetIntegrations() ServiceDefinitionV2Integrations`

GetIntegrations returns the Integrations field if non-nil, zero value otherwise.

### GetIntegrationsOk

`func (o *ServiceDefinitionV2) GetIntegrationsOk() (*ServiceDefinitionV2Integrations, bool)`

GetIntegrationsOk returns a tuple with the Integrations field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIntegrations

`func (o *ServiceDefinitionV2) SetIntegrations(v ServiceDefinitionV2Integrations)`

SetIntegrations sets Integrations field to given value.

### HasIntegrations

`func (o *ServiceDefinitionV2) HasIntegrations() bool`

HasIntegrations returns a boolean if a field has been set.

### GetLinks

`func (o *ServiceDefinitionV2) GetLinks() []ServiceDefinitionV2Link`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *ServiceDefinitionV2) GetLinksOk() (*[]ServiceDefinitionV2Link, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *ServiceDefinitionV2) SetLinks(v []ServiceDefinitionV2Link)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *ServiceDefinitionV2) HasLinks() bool`

HasLinks returns a boolean if a field has been set.

### GetRepos

`func (o *ServiceDefinitionV2) GetRepos() []ServiceDefinitionV2Repo`

GetRepos returns the Repos field if non-nil, zero value otherwise.

### GetReposOk

`func (o *ServiceDefinitionV2) GetReposOk() (*[]ServiceDefinitionV2Repo, bool)`

GetReposOk returns a tuple with the Repos field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRepos

`func (o *ServiceDefinitionV2) SetRepos(v []ServiceDefinitionV2Repo)`

SetRepos sets Repos field to given value.

### HasRepos

`func (o *ServiceDefinitionV2) HasRepos() bool`

HasRepos returns a boolean if a field has been set.

### GetSchemaVersion

`func (o *ServiceDefinitionV2) GetSchemaVersion() ServiceDefinitionV2Version`

GetSchemaVersion returns the SchemaVersion field if non-nil, zero value otherwise.

### GetSchemaVersionOk

`func (o *ServiceDefinitionV2) GetSchemaVersionOk() (*ServiceDefinitionV2Version, bool)`

GetSchemaVersionOk returns a tuple with the SchemaVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSchemaVersion

`func (o *ServiceDefinitionV2) SetSchemaVersion(v ServiceDefinitionV2Version)`

SetSchemaVersion sets SchemaVersion field to given value.


### GetTags

`func (o *ServiceDefinitionV2) GetTags() []string`

GetTags returns the Tags field if non-nil, zero value otherwise.

### GetTagsOk

`func (o *ServiceDefinitionV2) GetTagsOk() (*[]string, bool)`

GetTagsOk returns a tuple with the Tags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTags

`func (o *ServiceDefinitionV2) SetTags(v []string)`

SetTags sets Tags field to given value.

### HasTags

`func (o *ServiceDefinitionV2) HasTags() bool`

HasTags returns a boolean if a field has been set.

### GetTeam

`func (o *ServiceDefinitionV2) GetTeam() string`

GetTeam returns the Team field if non-nil, zero value otherwise.

### GetTeamOk

`func (o *ServiceDefinitionV2) GetTeamOk() (*string, bool)`

GetTeamOk returns a tuple with the Team field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTeam

`func (o *ServiceDefinitionV2) SetTeam(v string)`

SetTeam sets Team field to given value.

### HasTeam

`func (o *ServiceDefinitionV2) HasTeam() bool`

HasTeam returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


