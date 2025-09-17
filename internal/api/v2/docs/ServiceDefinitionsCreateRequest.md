# ServiceDefinitionsCreateRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Application** | Pointer to **string** | Identifier for a group of related services serving a product feature, which the service is a part of. | [optional] 
**CiPipelineFingerprints** | Pointer to **[]string** | A set of CI fingerprints. | [optional] 
**Contacts** | Pointer to [**[]ServiceDefinitionV2Contact**](ServiceDefinitionV2Contact.md) | A list of contacts related to the services. | [optional] 
**DdService** | **string** | Unique identifier of the service. Must be unique across all services and is used to match with a service in Datadog. | 
**Description** | Pointer to **string** | A short description of the service. | [optional] 
**Extensions** | Pointer to **map[string]map[string]interface{}** | Extensions to V2 schema. | [optional] 
**Integrations** | Pointer to [**ServiceDefinitionV2Integrations**](ServiceDefinitionV2Integrations.md) |  | [optional] 
**Languages** | Pointer to **[]string** | The service&#39;s programming language. Datadog recognizes the following languages: &#x60;dotnet&#x60;, &#x60;go&#x60;, &#x60;java&#x60;, &#x60;js&#x60;, &#x60;php&#x60;, &#x60;python&#x60;, &#x60;ruby&#x60;, and &#x60;c++&#x60;. | [optional] 
**Lifecycle** | Pointer to **string** | The current life cycle phase of the service. | [optional] 
**Links** | Pointer to [**[]ServiceDefinitionV2Link**](ServiceDefinitionV2Link.md) | A list of links related to the services. | [optional] 
**SchemaVersion** | [**ServiceDefinitionV2Version**](ServiceDefinitionV2Version.md) |  | [default to V2]
**Tags** | Pointer to **[]string** | A set of custom tags. | [optional] 
**Team** | Pointer to **string** | Team that owns the service. | [optional] 
**Tier** | Pointer to **string** | Importance of the service. | [optional] 
**Type** | Pointer to **string** | The type of service. | [optional] 
**DdTeam** | Pointer to **string** | Experimental feature. A Team handle that matches a Team in the Datadog Teams product. | [optional] 
**Docs** | Pointer to [**[]ServiceDefinitionV2Doc**](ServiceDefinitionV2Doc.md) | A list of documentation related to the services. | [optional] 
**Repos** | Pointer to [**[]ServiceDefinitionV2Repo**](ServiceDefinitionV2Repo.md) | A list of code repositories related to the services. | [optional] 

## Methods

### NewServiceDefinitionsCreateRequest

`func NewServiceDefinitionsCreateRequest(ddService string, schemaVersion ServiceDefinitionV2Version, ) *ServiceDefinitionsCreateRequest`

NewServiceDefinitionsCreateRequest instantiates a new ServiceDefinitionsCreateRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewServiceDefinitionsCreateRequestWithDefaults

`func NewServiceDefinitionsCreateRequestWithDefaults() *ServiceDefinitionsCreateRequest`

NewServiceDefinitionsCreateRequestWithDefaults instantiates a new ServiceDefinitionsCreateRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetApplication

`func (o *ServiceDefinitionsCreateRequest) GetApplication() string`

GetApplication returns the Application field if non-nil, zero value otherwise.

### GetApplicationOk

`func (o *ServiceDefinitionsCreateRequest) GetApplicationOk() (*string, bool)`

GetApplicationOk returns a tuple with the Application field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApplication

`func (o *ServiceDefinitionsCreateRequest) SetApplication(v string)`

SetApplication sets Application field to given value.

### HasApplication

`func (o *ServiceDefinitionsCreateRequest) HasApplication() bool`

HasApplication returns a boolean if a field has been set.

### GetCiPipelineFingerprints

`func (o *ServiceDefinitionsCreateRequest) GetCiPipelineFingerprints() []string`

GetCiPipelineFingerprints returns the CiPipelineFingerprints field if non-nil, zero value otherwise.

### GetCiPipelineFingerprintsOk

`func (o *ServiceDefinitionsCreateRequest) GetCiPipelineFingerprintsOk() (*[]string, bool)`

GetCiPipelineFingerprintsOk returns a tuple with the CiPipelineFingerprints field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCiPipelineFingerprints

`func (o *ServiceDefinitionsCreateRequest) SetCiPipelineFingerprints(v []string)`

SetCiPipelineFingerprints sets CiPipelineFingerprints field to given value.

### HasCiPipelineFingerprints

`func (o *ServiceDefinitionsCreateRequest) HasCiPipelineFingerprints() bool`

HasCiPipelineFingerprints returns a boolean if a field has been set.

### GetContacts

`func (o *ServiceDefinitionsCreateRequest) GetContacts() []ServiceDefinitionV2Contact`

GetContacts returns the Contacts field if non-nil, zero value otherwise.

### GetContactsOk

`func (o *ServiceDefinitionsCreateRequest) GetContactsOk() (*[]ServiceDefinitionV2Contact, bool)`

GetContactsOk returns a tuple with the Contacts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContacts

`func (o *ServiceDefinitionsCreateRequest) SetContacts(v []ServiceDefinitionV2Contact)`

SetContacts sets Contacts field to given value.

### HasContacts

`func (o *ServiceDefinitionsCreateRequest) HasContacts() bool`

HasContacts returns a boolean if a field has been set.

### GetDdService

`func (o *ServiceDefinitionsCreateRequest) GetDdService() string`

GetDdService returns the DdService field if non-nil, zero value otherwise.

### GetDdServiceOk

`func (o *ServiceDefinitionsCreateRequest) GetDdServiceOk() (*string, bool)`

GetDdServiceOk returns a tuple with the DdService field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDdService

`func (o *ServiceDefinitionsCreateRequest) SetDdService(v string)`

SetDdService sets DdService field to given value.


### GetDescription

`func (o *ServiceDefinitionsCreateRequest) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *ServiceDefinitionsCreateRequest) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *ServiceDefinitionsCreateRequest) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *ServiceDefinitionsCreateRequest) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetExtensions

`func (o *ServiceDefinitionsCreateRequest) GetExtensions() map[string]map[string]interface{}`

GetExtensions returns the Extensions field if non-nil, zero value otherwise.

### GetExtensionsOk

`func (o *ServiceDefinitionsCreateRequest) GetExtensionsOk() (*map[string]map[string]interface{}, bool)`

GetExtensionsOk returns a tuple with the Extensions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExtensions

`func (o *ServiceDefinitionsCreateRequest) SetExtensions(v map[string]map[string]interface{})`

SetExtensions sets Extensions field to given value.

### HasExtensions

`func (o *ServiceDefinitionsCreateRequest) HasExtensions() bool`

HasExtensions returns a boolean if a field has been set.

### GetIntegrations

`func (o *ServiceDefinitionsCreateRequest) GetIntegrations() ServiceDefinitionV2Integrations`

GetIntegrations returns the Integrations field if non-nil, zero value otherwise.

### GetIntegrationsOk

`func (o *ServiceDefinitionsCreateRequest) GetIntegrationsOk() (*ServiceDefinitionV2Integrations, bool)`

GetIntegrationsOk returns a tuple with the Integrations field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIntegrations

`func (o *ServiceDefinitionsCreateRequest) SetIntegrations(v ServiceDefinitionV2Integrations)`

SetIntegrations sets Integrations field to given value.

### HasIntegrations

`func (o *ServiceDefinitionsCreateRequest) HasIntegrations() bool`

HasIntegrations returns a boolean if a field has been set.

### GetLanguages

`func (o *ServiceDefinitionsCreateRequest) GetLanguages() []string`

GetLanguages returns the Languages field if non-nil, zero value otherwise.

### GetLanguagesOk

`func (o *ServiceDefinitionsCreateRequest) GetLanguagesOk() (*[]string, bool)`

GetLanguagesOk returns a tuple with the Languages field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLanguages

`func (o *ServiceDefinitionsCreateRequest) SetLanguages(v []string)`

SetLanguages sets Languages field to given value.

### HasLanguages

`func (o *ServiceDefinitionsCreateRequest) HasLanguages() bool`

HasLanguages returns a boolean if a field has been set.

### GetLifecycle

`func (o *ServiceDefinitionsCreateRequest) GetLifecycle() string`

GetLifecycle returns the Lifecycle field if non-nil, zero value otherwise.

### GetLifecycleOk

`func (o *ServiceDefinitionsCreateRequest) GetLifecycleOk() (*string, bool)`

GetLifecycleOk returns a tuple with the Lifecycle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLifecycle

`func (o *ServiceDefinitionsCreateRequest) SetLifecycle(v string)`

SetLifecycle sets Lifecycle field to given value.

### HasLifecycle

`func (o *ServiceDefinitionsCreateRequest) HasLifecycle() bool`

HasLifecycle returns a boolean if a field has been set.

### GetLinks

`func (o *ServiceDefinitionsCreateRequest) GetLinks() []ServiceDefinitionV2Link`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *ServiceDefinitionsCreateRequest) GetLinksOk() (*[]ServiceDefinitionV2Link, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *ServiceDefinitionsCreateRequest) SetLinks(v []ServiceDefinitionV2Link)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *ServiceDefinitionsCreateRequest) HasLinks() bool`

HasLinks returns a boolean if a field has been set.

### GetSchemaVersion

`func (o *ServiceDefinitionsCreateRequest) GetSchemaVersion() ServiceDefinitionV2Version`

GetSchemaVersion returns the SchemaVersion field if non-nil, zero value otherwise.

### GetSchemaVersionOk

`func (o *ServiceDefinitionsCreateRequest) GetSchemaVersionOk() (*ServiceDefinitionV2Version, bool)`

GetSchemaVersionOk returns a tuple with the SchemaVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSchemaVersion

`func (o *ServiceDefinitionsCreateRequest) SetSchemaVersion(v ServiceDefinitionV2Version)`

SetSchemaVersion sets SchemaVersion field to given value.


### GetTags

`func (o *ServiceDefinitionsCreateRequest) GetTags() []string`

GetTags returns the Tags field if non-nil, zero value otherwise.

### GetTagsOk

`func (o *ServiceDefinitionsCreateRequest) GetTagsOk() (*[]string, bool)`

GetTagsOk returns a tuple with the Tags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTags

`func (o *ServiceDefinitionsCreateRequest) SetTags(v []string)`

SetTags sets Tags field to given value.

### HasTags

`func (o *ServiceDefinitionsCreateRequest) HasTags() bool`

HasTags returns a boolean if a field has been set.

### GetTeam

`func (o *ServiceDefinitionsCreateRequest) GetTeam() string`

GetTeam returns the Team field if non-nil, zero value otherwise.

### GetTeamOk

`func (o *ServiceDefinitionsCreateRequest) GetTeamOk() (*string, bool)`

GetTeamOk returns a tuple with the Team field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTeam

`func (o *ServiceDefinitionsCreateRequest) SetTeam(v string)`

SetTeam sets Team field to given value.

### HasTeam

`func (o *ServiceDefinitionsCreateRequest) HasTeam() bool`

HasTeam returns a boolean if a field has been set.

### GetTier

`func (o *ServiceDefinitionsCreateRequest) GetTier() string`

GetTier returns the Tier field if non-nil, zero value otherwise.

### GetTierOk

`func (o *ServiceDefinitionsCreateRequest) GetTierOk() (*string, bool)`

GetTierOk returns a tuple with the Tier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTier

`func (o *ServiceDefinitionsCreateRequest) SetTier(v string)`

SetTier sets Tier field to given value.

### HasTier

`func (o *ServiceDefinitionsCreateRequest) HasTier() bool`

HasTier returns a boolean if a field has been set.

### GetType

`func (o *ServiceDefinitionsCreateRequest) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ServiceDefinitionsCreateRequest) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ServiceDefinitionsCreateRequest) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *ServiceDefinitionsCreateRequest) HasType() bool`

HasType returns a boolean if a field has been set.

### GetDdTeam

`func (o *ServiceDefinitionsCreateRequest) GetDdTeam() string`

GetDdTeam returns the DdTeam field if non-nil, zero value otherwise.

### GetDdTeamOk

`func (o *ServiceDefinitionsCreateRequest) GetDdTeamOk() (*string, bool)`

GetDdTeamOk returns a tuple with the DdTeam field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDdTeam

`func (o *ServiceDefinitionsCreateRequest) SetDdTeam(v string)`

SetDdTeam sets DdTeam field to given value.

### HasDdTeam

`func (o *ServiceDefinitionsCreateRequest) HasDdTeam() bool`

HasDdTeam returns a boolean if a field has been set.

### GetDocs

`func (o *ServiceDefinitionsCreateRequest) GetDocs() []ServiceDefinitionV2Doc`

GetDocs returns the Docs field if non-nil, zero value otherwise.

### GetDocsOk

`func (o *ServiceDefinitionsCreateRequest) GetDocsOk() (*[]ServiceDefinitionV2Doc, bool)`

GetDocsOk returns a tuple with the Docs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDocs

`func (o *ServiceDefinitionsCreateRequest) SetDocs(v []ServiceDefinitionV2Doc)`

SetDocs sets Docs field to given value.

### HasDocs

`func (o *ServiceDefinitionsCreateRequest) HasDocs() bool`

HasDocs returns a boolean if a field has been set.

### GetRepos

`func (o *ServiceDefinitionsCreateRequest) GetRepos() []ServiceDefinitionV2Repo`

GetRepos returns the Repos field if non-nil, zero value otherwise.

### GetReposOk

`func (o *ServiceDefinitionsCreateRequest) GetReposOk() (*[]ServiceDefinitionV2Repo, bool)`

GetReposOk returns a tuple with the Repos field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRepos

`func (o *ServiceDefinitionsCreateRequest) SetRepos(v []ServiceDefinitionV2Repo)`

SetRepos sets Repos field to given value.

### HasRepos

`func (o *ServiceDefinitionsCreateRequest) HasRepos() bool`

HasRepos returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


