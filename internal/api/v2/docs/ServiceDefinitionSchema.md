# ServiceDefinitionSchema

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Contact** | Pointer to [**ServiceDefinitionV1Contact**](ServiceDefinitionV1Contact.md) |  | [optional] 
**Extensions** | Pointer to **map[string]map[string]interface{}** | Extensions to v2.2 schema. | [optional] 
**ExternalResources** | Pointer to [**[]ServiceDefinitionV1Resource**](ServiceDefinitionV1Resource.md) | A list of external links related to the services. | [optional] 
**Info** | [**ServiceDefinitionV1Info**](ServiceDefinitionV1Info.md) |  | 
**Integrations** | Pointer to [**ServiceDefinitionV2Dot2Integrations**](ServiceDefinitionV2Dot2Integrations.md) |  | [optional] 
**Org** | Pointer to [**ServiceDefinitionV1Org**](ServiceDefinitionV1Org.md) |  | [optional] 
**SchemaVersion** | [**ServiceDefinitionV2Dot2Version**](ServiceDefinitionV2Dot2Version.md) |  | [default to V2_2]
**Tags** | Pointer to **[]string** | A set of custom tags. | [optional] 
**Contacts** | Pointer to [**[]ServiceDefinitionV2Dot2Contact**](ServiceDefinitionV2Dot2Contact.md) | A list of contacts related to the services. | [optional] 
**DdService** | **string** | Unique identifier of the service. Must be unique across all services and is used to match with a service in Datadog. | 
**DdTeam** | Pointer to **string** | Experimental feature. A Team handle that matches a Team in the Datadog Teams product. | [optional] 
**Docs** | Pointer to [**[]ServiceDefinitionV2Doc**](ServiceDefinitionV2Doc.md) | A list of documentation related to the services. | [optional] 
**Links** | Pointer to [**[]ServiceDefinitionV2Dot2Link**](ServiceDefinitionV2Dot2Link.md) | A list of links related to the services. | [optional] 
**Repos** | Pointer to [**[]ServiceDefinitionV2Repo**](ServiceDefinitionV2Repo.md) | A list of code repositories related to the services. | [optional] 
**Team** | Pointer to **string** | Team that owns the service. It is used to locate a team defined in Datadog Teams if it exists. | [optional] 
**Application** | Pointer to **string** | Identifier for a group of related services serving a product feature, which the service is a part of. | [optional] 
**Description** | Pointer to **string** | A short description of the service. | [optional] 
**Lifecycle** | Pointer to **string** | The current life cycle phase of the service. | [optional] 
**Tier** | Pointer to **string** | Importance of the service. | [optional] 
**CiPipelineFingerprints** | Pointer to **[]string** | A set of CI fingerprints. | [optional] 
**Languages** | Pointer to **[]string** | The service&#39;s programming language. Datadog recognizes the following languages: &#x60;dotnet&#x60;, &#x60;go&#x60;, &#x60;java&#x60;, &#x60;js&#x60;, &#x60;php&#x60;, &#x60;python&#x60;, &#x60;ruby&#x60;, and &#x60;c++&#x60;. | [optional] 
**Type** | Pointer to **string** | The type of service. | [optional] 

## Methods

### NewServiceDefinitionSchema

`func NewServiceDefinitionSchema(info ServiceDefinitionV1Info, schemaVersion ServiceDefinitionV2Dot2Version, ddService string, ) *ServiceDefinitionSchema`

NewServiceDefinitionSchema instantiates a new ServiceDefinitionSchema object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewServiceDefinitionSchemaWithDefaults

`func NewServiceDefinitionSchemaWithDefaults() *ServiceDefinitionSchema`

NewServiceDefinitionSchemaWithDefaults instantiates a new ServiceDefinitionSchema object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetContact

`func (o *ServiceDefinitionSchema) GetContact() ServiceDefinitionV1Contact`

GetContact returns the Contact field if non-nil, zero value otherwise.

### GetContactOk

`func (o *ServiceDefinitionSchema) GetContactOk() (*ServiceDefinitionV1Contact, bool)`

GetContactOk returns a tuple with the Contact field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContact

`func (o *ServiceDefinitionSchema) SetContact(v ServiceDefinitionV1Contact)`

SetContact sets Contact field to given value.

### HasContact

`func (o *ServiceDefinitionSchema) HasContact() bool`

HasContact returns a boolean if a field has been set.

### GetExtensions

`func (o *ServiceDefinitionSchema) GetExtensions() map[string]map[string]interface{}`

GetExtensions returns the Extensions field if non-nil, zero value otherwise.

### GetExtensionsOk

`func (o *ServiceDefinitionSchema) GetExtensionsOk() (*map[string]map[string]interface{}, bool)`

GetExtensionsOk returns a tuple with the Extensions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExtensions

`func (o *ServiceDefinitionSchema) SetExtensions(v map[string]map[string]interface{})`

SetExtensions sets Extensions field to given value.

### HasExtensions

`func (o *ServiceDefinitionSchema) HasExtensions() bool`

HasExtensions returns a boolean if a field has been set.

### GetExternalResources

`func (o *ServiceDefinitionSchema) GetExternalResources() []ServiceDefinitionV1Resource`

GetExternalResources returns the ExternalResources field if non-nil, zero value otherwise.

### GetExternalResourcesOk

`func (o *ServiceDefinitionSchema) GetExternalResourcesOk() (*[]ServiceDefinitionV1Resource, bool)`

GetExternalResourcesOk returns a tuple with the ExternalResources field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExternalResources

`func (o *ServiceDefinitionSchema) SetExternalResources(v []ServiceDefinitionV1Resource)`

SetExternalResources sets ExternalResources field to given value.

### HasExternalResources

`func (o *ServiceDefinitionSchema) HasExternalResources() bool`

HasExternalResources returns a boolean if a field has been set.

### GetInfo

`func (o *ServiceDefinitionSchema) GetInfo() ServiceDefinitionV1Info`

GetInfo returns the Info field if non-nil, zero value otherwise.

### GetInfoOk

`func (o *ServiceDefinitionSchema) GetInfoOk() (*ServiceDefinitionV1Info, bool)`

GetInfoOk returns a tuple with the Info field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInfo

`func (o *ServiceDefinitionSchema) SetInfo(v ServiceDefinitionV1Info)`

SetInfo sets Info field to given value.


### GetIntegrations

`func (o *ServiceDefinitionSchema) GetIntegrations() ServiceDefinitionV2Dot2Integrations`

GetIntegrations returns the Integrations field if non-nil, zero value otherwise.

### GetIntegrationsOk

`func (o *ServiceDefinitionSchema) GetIntegrationsOk() (*ServiceDefinitionV2Dot2Integrations, bool)`

GetIntegrationsOk returns a tuple with the Integrations field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIntegrations

`func (o *ServiceDefinitionSchema) SetIntegrations(v ServiceDefinitionV2Dot2Integrations)`

SetIntegrations sets Integrations field to given value.

### HasIntegrations

`func (o *ServiceDefinitionSchema) HasIntegrations() bool`

HasIntegrations returns a boolean if a field has been set.

### GetOrg

`func (o *ServiceDefinitionSchema) GetOrg() ServiceDefinitionV1Org`

GetOrg returns the Org field if non-nil, zero value otherwise.

### GetOrgOk

`func (o *ServiceDefinitionSchema) GetOrgOk() (*ServiceDefinitionV1Org, bool)`

GetOrgOk returns a tuple with the Org field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrg

`func (o *ServiceDefinitionSchema) SetOrg(v ServiceDefinitionV1Org)`

SetOrg sets Org field to given value.

### HasOrg

`func (o *ServiceDefinitionSchema) HasOrg() bool`

HasOrg returns a boolean if a field has been set.

### GetSchemaVersion

`func (o *ServiceDefinitionSchema) GetSchemaVersion() ServiceDefinitionV2Dot2Version`

GetSchemaVersion returns the SchemaVersion field if non-nil, zero value otherwise.

### GetSchemaVersionOk

`func (o *ServiceDefinitionSchema) GetSchemaVersionOk() (*ServiceDefinitionV2Dot2Version, bool)`

GetSchemaVersionOk returns a tuple with the SchemaVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSchemaVersion

`func (o *ServiceDefinitionSchema) SetSchemaVersion(v ServiceDefinitionV2Dot2Version)`

SetSchemaVersion sets SchemaVersion field to given value.


### GetTags

`func (o *ServiceDefinitionSchema) GetTags() []string`

GetTags returns the Tags field if non-nil, zero value otherwise.

### GetTagsOk

`func (o *ServiceDefinitionSchema) GetTagsOk() (*[]string, bool)`

GetTagsOk returns a tuple with the Tags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTags

`func (o *ServiceDefinitionSchema) SetTags(v []string)`

SetTags sets Tags field to given value.

### HasTags

`func (o *ServiceDefinitionSchema) HasTags() bool`

HasTags returns a boolean if a field has been set.

### GetContacts

`func (o *ServiceDefinitionSchema) GetContacts() []ServiceDefinitionV2Dot2Contact`

GetContacts returns the Contacts field if non-nil, zero value otherwise.

### GetContactsOk

`func (o *ServiceDefinitionSchema) GetContactsOk() (*[]ServiceDefinitionV2Dot2Contact, bool)`

GetContactsOk returns a tuple with the Contacts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContacts

`func (o *ServiceDefinitionSchema) SetContacts(v []ServiceDefinitionV2Dot2Contact)`

SetContacts sets Contacts field to given value.

### HasContacts

`func (o *ServiceDefinitionSchema) HasContacts() bool`

HasContacts returns a boolean if a field has been set.

### GetDdService

`func (o *ServiceDefinitionSchema) GetDdService() string`

GetDdService returns the DdService field if non-nil, zero value otherwise.

### GetDdServiceOk

`func (o *ServiceDefinitionSchema) GetDdServiceOk() (*string, bool)`

GetDdServiceOk returns a tuple with the DdService field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDdService

`func (o *ServiceDefinitionSchema) SetDdService(v string)`

SetDdService sets DdService field to given value.


### GetDdTeam

`func (o *ServiceDefinitionSchema) GetDdTeam() string`

GetDdTeam returns the DdTeam field if non-nil, zero value otherwise.

### GetDdTeamOk

`func (o *ServiceDefinitionSchema) GetDdTeamOk() (*string, bool)`

GetDdTeamOk returns a tuple with the DdTeam field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDdTeam

`func (o *ServiceDefinitionSchema) SetDdTeam(v string)`

SetDdTeam sets DdTeam field to given value.

### HasDdTeam

`func (o *ServiceDefinitionSchema) HasDdTeam() bool`

HasDdTeam returns a boolean if a field has been set.

### GetDocs

`func (o *ServiceDefinitionSchema) GetDocs() []ServiceDefinitionV2Doc`

GetDocs returns the Docs field if non-nil, zero value otherwise.

### GetDocsOk

`func (o *ServiceDefinitionSchema) GetDocsOk() (*[]ServiceDefinitionV2Doc, bool)`

GetDocsOk returns a tuple with the Docs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDocs

`func (o *ServiceDefinitionSchema) SetDocs(v []ServiceDefinitionV2Doc)`

SetDocs sets Docs field to given value.

### HasDocs

`func (o *ServiceDefinitionSchema) HasDocs() bool`

HasDocs returns a boolean if a field has been set.

### GetLinks

`func (o *ServiceDefinitionSchema) GetLinks() []ServiceDefinitionV2Dot2Link`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *ServiceDefinitionSchema) GetLinksOk() (*[]ServiceDefinitionV2Dot2Link, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *ServiceDefinitionSchema) SetLinks(v []ServiceDefinitionV2Dot2Link)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *ServiceDefinitionSchema) HasLinks() bool`

HasLinks returns a boolean if a field has been set.

### GetRepos

`func (o *ServiceDefinitionSchema) GetRepos() []ServiceDefinitionV2Repo`

GetRepos returns the Repos field if non-nil, zero value otherwise.

### GetReposOk

`func (o *ServiceDefinitionSchema) GetReposOk() (*[]ServiceDefinitionV2Repo, bool)`

GetReposOk returns a tuple with the Repos field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRepos

`func (o *ServiceDefinitionSchema) SetRepos(v []ServiceDefinitionV2Repo)`

SetRepos sets Repos field to given value.

### HasRepos

`func (o *ServiceDefinitionSchema) HasRepos() bool`

HasRepos returns a boolean if a field has been set.

### GetTeam

`func (o *ServiceDefinitionSchema) GetTeam() string`

GetTeam returns the Team field if non-nil, zero value otherwise.

### GetTeamOk

`func (o *ServiceDefinitionSchema) GetTeamOk() (*string, bool)`

GetTeamOk returns a tuple with the Team field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTeam

`func (o *ServiceDefinitionSchema) SetTeam(v string)`

SetTeam sets Team field to given value.

### HasTeam

`func (o *ServiceDefinitionSchema) HasTeam() bool`

HasTeam returns a boolean if a field has been set.

### GetApplication

`func (o *ServiceDefinitionSchema) GetApplication() string`

GetApplication returns the Application field if non-nil, zero value otherwise.

### GetApplicationOk

`func (o *ServiceDefinitionSchema) GetApplicationOk() (*string, bool)`

GetApplicationOk returns a tuple with the Application field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApplication

`func (o *ServiceDefinitionSchema) SetApplication(v string)`

SetApplication sets Application field to given value.

### HasApplication

`func (o *ServiceDefinitionSchema) HasApplication() bool`

HasApplication returns a boolean if a field has been set.

### GetDescription

`func (o *ServiceDefinitionSchema) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *ServiceDefinitionSchema) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *ServiceDefinitionSchema) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *ServiceDefinitionSchema) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetLifecycle

`func (o *ServiceDefinitionSchema) GetLifecycle() string`

GetLifecycle returns the Lifecycle field if non-nil, zero value otherwise.

### GetLifecycleOk

`func (o *ServiceDefinitionSchema) GetLifecycleOk() (*string, bool)`

GetLifecycleOk returns a tuple with the Lifecycle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLifecycle

`func (o *ServiceDefinitionSchema) SetLifecycle(v string)`

SetLifecycle sets Lifecycle field to given value.

### HasLifecycle

`func (o *ServiceDefinitionSchema) HasLifecycle() bool`

HasLifecycle returns a boolean if a field has been set.

### GetTier

`func (o *ServiceDefinitionSchema) GetTier() string`

GetTier returns the Tier field if non-nil, zero value otherwise.

### GetTierOk

`func (o *ServiceDefinitionSchema) GetTierOk() (*string, bool)`

GetTierOk returns a tuple with the Tier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTier

`func (o *ServiceDefinitionSchema) SetTier(v string)`

SetTier sets Tier field to given value.

### HasTier

`func (o *ServiceDefinitionSchema) HasTier() bool`

HasTier returns a boolean if a field has been set.

### GetCiPipelineFingerprints

`func (o *ServiceDefinitionSchema) GetCiPipelineFingerprints() []string`

GetCiPipelineFingerprints returns the CiPipelineFingerprints field if non-nil, zero value otherwise.

### GetCiPipelineFingerprintsOk

`func (o *ServiceDefinitionSchema) GetCiPipelineFingerprintsOk() (*[]string, bool)`

GetCiPipelineFingerprintsOk returns a tuple with the CiPipelineFingerprints field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCiPipelineFingerprints

`func (o *ServiceDefinitionSchema) SetCiPipelineFingerprints(v []string)`

SetCiPipelineFingerprints sets CiPipelineFingerprints field to given value.

### HasCiPipelineFingerprints

`func (o *ServiceDefinitionSchema) HasCiPipelineFingerprints() bool`

HasCiPipelineFingerprints returns a boolean if a field has been set.

### GetLanguages

`func (o *ServiceDefinitionSchema) GetLanguages() []string`

GetLanguages returns the Languages field if non-nil, zero value otherwise.

### GetLanguagesOk

`func (o *ServiceDefinitionSchema) GetLanguagesOk() (*[]string, bool)`

GetLanguagesOk returns a tuple with the Languages field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLanguages

`func (o *ServiceDefinitionSchema) SetLanguages(v []string)`

SetLanguages sets Languages field to given value.

### HasLanguages

`func (o *ServiceDefinitionSchema) HasLanguages() bool`

HasLanguages returns a boolean if a field has been set.

### GetType

`func (o *ServiceDefinitionSchema) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ServiceDefinitionSchema) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ServiceDefinitionSchema) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *ServiceDefinitionSchema) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


