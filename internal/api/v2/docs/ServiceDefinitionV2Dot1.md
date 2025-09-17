# ServiceDefinitionV2Dot1

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Application** | Pointer to **string** | Identifier for a group of related services serving a product feature, which the service is a part of. | [optional] 
**Contacts** | Pointer to [**[]ServiceDefinitionV2Dot1Contact**](ServiceDefinitionV2Dot1Contact.md) | A list of contacts related to the services. | [optional] 
**DdService** | **string** | Unique identifier of the service. Must be unique across all services and is used to match with a service in Datadog. | 
**Description** | Pointer to **string** | A short description of the service. | [optional] 
**Extensions** | Pointer to **map[string]interface{}** | Extensions to v2.1 schema. | [optional] 
**Integrations** | Pointer to [**ServiceDefinitionV2Dot1Integrations**](ServiceDefinitionV2Dot1Integrations.md) |  | [optional] 
**Lifecycle** | Pointer to **string** | The current life cycle phase of the service. | [optional] 
**Links** | Pointer to [**[]ServiceDefinitionV2Dot1Link**](ServiceDefinitionV2Dot1Link.md) | A list of links related to the services. | [optional] 
**SchemaVersion** | [**ServiceDefinitionV2Dot1Version**](ServiceDefinitionV2Dot1Version.md) |  | [default to V2_1]
**Tags** | Pointer to **[]string** | A set of custom tags. | [optional] 
**Team** | Pointer to **string** | Team that owns the service. It is used to locate a team defined in Datadog Teams if it exists. | [optional] 
**Tier** | Pointer to **string** | Importance of the service. | [optional] 

## Methods

### NewServiceDefinitionV2Dot1

`func NewServiceDefinitionV2Dot1(ddService string, schemaVersion ServiceDefinitionV2Dot1Version, ) *ServiceDefinitionV2Dot1`

NewServiceDefinitionV2Dot1 instantiates a new ServiceDefinitionV2Dot1 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewServiceDefinitionV2Dot1WithDefaults

`func NewServiceDefinitionV2Dot1WithDefaults() *ServiceDefinitionV2Dot1`

NewServiceDefinitionV2Dot1WithDefaults instantiates a new ServiceDefinitionV2Dot1 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetApplication

`func (o *ServiceDefinitionV2Dot1) GetApplication() string`

GetApplication returns the Application field if non-nil, zero value otherwise.

### GetApplicationOk

`func (o *ServiceDefinitionV2Dot1) GetApplicationOk() (*string, bool)`

GetApplicationOk returns a tuple with the Application field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApplication

`func (o *ServiceDefinitionV2Dot1) SetApplication(v string)`

SetApplication sets Application field to given value.

### HasApplication

`func (o *ServiceDefinitionV2Dot1) HasApplication() bool`

HasApplication returns a boolean if a field has been set.

### GetContacts

`func (o *ServiceDefinitionV2Dot1) GetContacts() []ServiceDefinitionV2Dot1Contact`

GetContacts returns the Contacts field if non-nil, zero value otherwise.

### GetContactsOk

`func (o *ServiceDefinitionV2Dot1) GetContactsOk() (*[]ServiceDefinitionV2Dot1Contact, bool)`

GetContactsOk returns a tuple with the Contacts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContacts

`func (o *ServiceDefinitionV2Dot1) SetContacts(v []ServiceDefinitionV2Dot1Contact)`

SetContacts sets Contacts field to given value.

### HasContacts

`func (o *ServiceDefinitionV2Dot1) HasContacts() bool`

HasContacts returns a boolean if a field has been set.

### GetDdService

`func (o *ServiceDefinitionV2Dot1) GetDdService() string`

GetDdService returns the DdService field if non-nil, zero value otherwise.

### GetDdServiceOk

`func (o *ServiceDefinitionV2Dot1) GetDdServiceOk() (*string, bool)`

GetDdServiceOk returns a tuple with the DdService field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDdService

`func (o *ServiceDefinitionV2Dot1) SetDdService(v string)`

SetDdService sets DdService field to given value.


### GetDescription

`func (o *ServiceDefinitionV2Dot1) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *ServiceDefinitionV2Dot1) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *ServiceDefinitionV2Dot1) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *ServiceDefinitionV2Dot1) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetExtensions

`func (o *ServiceDefinitionV2Dot1) GetExtensions() map[string]interface{}`

GetExtensions returns the Extensions field if non-nil, zero value otherwise.

### GetExtensionsOk

`func (o *ServiceDefinitionV2Dot1) GetExtensionsOk() (*map[string]interface{}, bool)`

GetExtensionsOk returns a tuple with the Extensions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExtensions

`func (o *ServiceDefinitionV2Dot1) SetExtensions(v map[string]interface{})`

SetExtensions sets Extensions field to given value.

### HasExtensions

`func (o *ServiceDefinitionV2Dot1) HasExtensions() bool`

HasExtensions returns a boolean if a field has been set.

### GetIntegrations

`func (o *ServiceDefinitionV2Dot1) GetIntegrations() ServiceDefinitionV2Dot1Integrations`

GetIntegrations returns the Integrations field if non-nil, zero value otherwise.

### GetIntegrationsOk

`func (o *ServiceDefinitionV2Dot1) GetIntegrationsOk() (*ServiceDefinitionV2Dot1Integrations, bool)`

GetIntegrationsOk returns a tuple with the Integrations field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIntegrations

`func (o *ServiceDefinitionV2Dot1) SetIntegrations(v ServiceDefinitionV2Dot1Integrations)`

SetIntegrations sets Integrations field to given value.

### HasIntegrations

`func (o *ServiceDefinitionV2Dot1) HasIntegrations() bool`

HasIntegrations returns a boolean if a field has been set.

### GetLifecycle

`func (o *ServiceDefinitionV2Dot1) GetLifecycle() string`

GetLifecycle returns the Lifecycle field if non-nil, zero value otherwise.

### GetLifecycleOk

`func (o *ServiceDefinitionV2Dot1) GetLifecycleOk() (*string, bool)`

GetLifecycleOk returns a tuple with the Lifecycle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLifecycle

`func (o *ServiceDefinitionV2Dot1) SetLifecycle(v string)`

SetLifecycle sets Lifecycle field to given value.

### HasLifecycle

`func (o *ServiceDefinitionV2Dot1) HasLifecycle() bool`

HasLifecycle returns a boolean if a field has been set.

### GetLinks

`func (o *ServiceDefinitionV2Dot1) GetLinks() []ServiceDefinitionV2Dot1Link`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *ServiceDefinitionV2Dot1) GetLinksOk() (*[]ServiceDefinitionV2Dot1Link, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *ServiceDefinitionV2Dot1) SetLinks(v []ServiceDefinitionV2Dot1Link)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *ServiceDefinitionV2Dot1) HasLinks() bool`

HasLinks returns a boolean if a field has been set.

### GetSchemaVersion

`func (o *ServiceDefinitionV2Dot1) GetSchemaVersion() ServiceDefinitionV2Dot1Version`

GetSchemaVersion returns the SchemaVersion field if non-nil, zero value otherwise.

### GetSchemaVersionOk

`func (o *ServiceDefinitionV2Dot1) GetSchemaVersionOk() (*ServiceDefinitionV2Dot1Version, bool)`

GetSchemaVersionOk returns a tuple with the SchemaVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSchemaVersion

`func (o *ServiceDefinitionV2Dot1) SetSchemaVersion(v ServiceDefinitionV2Dot1Version)`

SetSchemaVersion sets SchemaVersion field to given value.


### GetTags

`func (o *ServiceDefinitionV2Dot1) GetTags() []string`

GetTags returns the Tags field if non-nil, zero value otherwise.

### GetTagsOk

`func (o *ServiceDefinitionV2Dot1) GetTagsOk() (*[]string, bool)`

GetTagsOk returns a tuple with the Tags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTags

`func (o *ServiceDefinitionV2Dot1) SetTags(v []string)`

SetTags sets Tags field to given value.

### HasTags

`func (o *ServiceDefinitionV2Dot1) HasTags() bool`

HasTags returns a boolean if a field has been set.

### GetTeam

`func (o *ServiceDefinitionV2Dot1) GetTeam() string`

GetTeam returns the Team field if non-nil, zero value otherwise.

### GetTeamOk

`func (o *ServiceDefinitionV2Dot1) GetTeamOk() (*string, bool)`

GetTeamOk returns a tuple with the Team field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTeam

`func (o *ServiceDefinitionV2Dot1) SetTeam(v string)`

SetTeam sets Team field to given value.

### HasTeam

`func (o *ServiceDefinitionV2Dot1) HasTeam() bool`

HasTeam returns a boolean if a field has been set.

### GetTier

`func (o *ServiceDefinitionV2Dot1) GetTier() string`

GetTier returns the Tier field if non-nil, zero value otherwise.

### GetTierOk

`func (o *ServiceDefinitionV2Dot1) GetTierOk() (*string, bool)`

GetTierOk returns a tuple with the Tier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTier

`func (o *ServiceDefinitionV2Dot1) SetTier(v string)`

SetTier sets Tier field to given value.

### HasTier

`func (o *ServiceDefinitionV2Dot1) HasTier() bool`

HasTier returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


