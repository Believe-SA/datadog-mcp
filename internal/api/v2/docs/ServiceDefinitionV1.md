# ServiceDefinitionV1

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Contact** | Pointer to [**ServiceDefinitionV1Contact**](ServiceDefinitionV1Contact.md) |  | [optional] 
**Extensions** | Pointer to **map[string]interface{}** | Extensions to V1 schema. | [optional] 
**ExternalResources** | Pointer to [**[]ServiceDefinitionV1Resource**](ServiceDefinitionV1Resource.md) | A list of external links related to the services. | [optional] 
**Info** | [**ServiceDefinitionV1Info**](ServiceDefinitionV1Info.md) |  | 
**Integrations** | Pointer to [**ServiceDefinitionV1Integrations**](ServiceDefinitionV1Integrations.md) |  | [optional] 
**Org** | Pointer to [**ServiceDefinitionV1Org**](ServiceDefinitionV1Org.md) |  | [optional] 
**SchemaVersion** | [**ServiceDefinitionV1Version**](ServiceDefinitionV1Version.md) |  | [default to V1]
**Tags** | Pointer to **[]string** | A set of custom tags. | [optional] 

## Methods

### NewServiceDefinitionV1

`func NewServiceDefinitionV1(info ServiceDefinitionV1Info, schemaVersion ServiceDefinitionV1Version, ) *ServiceDefinitionV1`

NewServiceDefinitionV1 instantiates a new ServiceDefinitionV1 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewServiceDefinitionV1WithDefaults

`func NewServiceDefinitionV1WithDefaults() *ServiceDefinitionV1`

NewServiceDefinitionV1WithDefaults instantiates a new ServiceDefinitionV1 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetContact

`func (o *ServiceDefinitionV1) GetContact() ServiceDefinitionV1Contact`

GetContact returns the Contact field if non-nil, zero value otherwise.

### GetContactOk

`func (o *ServiceDefinitionV1) GetContactOk() (*ServiceDefinitionV1Contact, bool)`

GetContactOk returns a tuple with the Contact field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContact

`func (o *ServiceDefinitionV1) SetContact(v ServiceDefinitionV1Contact)`

SetContact sets Contact field to given value.

### HasContact

`func (o *ServiceDefinitionV1) HasContact() bool`

HasContact returns a boolean if a field has been set.

### GetExtensions

`func (o *ServiceDefinitionV1) GetExtensions() map[string]interface{}`

GetExtensions returns the Extensions field if non-nil, zero value otherwise.

### GetExtensionsOk

`func (o *ServiceDefinitionV1) GetExtensionsOk() (*map[string]interface{}, bool)`

GetExtensionsOk returns a tuple with the Extensions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExtensions

`func (o *ServiceDefinitionV1) SetExtensions(v map[string]interface{})`

SetExtensions sets Extensions field to given value.

### HasExtensions

`func (o *ServiceDefinitionV1) HasExtensions() bool`

HasExtensions returns a boolean if a field has been set.

### GetExternalResources

`func (o *ServiceDefinitionV1) GetExternalResources() []ServiceDefinitionV1Resource`

GetExternalResources returns the ExternalResources field if non-nil, zero value otherwise.

### GetExternalResourcesOk

`func (o *ServiceDefinitionV1) GetExternalResourcesOk() (*[]ServiceDefinitionV1Resource, bool)`

GetExternalResourcesOk returns a tuple with the ExternalResources field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExternalResources

`func (o *ServiceDefinitionV1) SetExternalResources(v []ServiceDefinitionV1Resource)`

SetExternalResources sets ExternalResources field to given value.

### HasExternalResources

`func (o *ServiceDefinitionV1) HasExternalResources() bool`

HasExternalResources returns a boolean if a field has been set.

### GetInfo

`func (o *ServiceDefinitionV1) GetInfo() ServiceDefinitionV1Info`

GetInfo returns the Info field if non-nil, zero value otherwise.

### GetInfoOk

`func (o *ServiceDefinitionV1) GetInfoOk() (*ServiceDefinitionV1Info, bool)`

GetInfoOk returns a tuple with the Info field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInfo

`func (o *ServiceDefinitionV1) SetInfo(v ServiceDefinitionV1Info)`

SetInfo sets Info field to given value.


### GetIntegrations

`func (o *ServiceDefinitionV1) GetIntegrations() ServiceDefinitionV1Integrations`

GetIntegrations returns the Integrations field if non-nil, zero value otherwise.

### GetIntegrationsOk

`func (o *ServiceDefinitionV1) GetIntegrationsOk() (*ServiceDefinitionV1Integrations, bool)`

GetIntegrationsOk returns a tuple with the Integrations field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIntegrations

`func (o *ServiceDefinitionV1) SetIntegrations(v ServiceDefinitionV1Integrations)`

SetIntegrations sets Integrations field to given value.

### HasIntegrations

`func (o *ServiceDefinitionV1) HasIntegrations() bool`

HasIntegrations returns a boolean if a field has been set.

### GetOrg

`func (o *ServiceDefinitionV1) GetOrg() ServiceDefinitionV1Org`

GetOrg returns the Org field if non-nil, zero value otherwise.

### GetOrgOk

`func (o *ServiceDefinitionV1) GetOrgOk() (*ServiceDefinitionV1Org, bool)`

GetOrgOk returns a tuple with the Org field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrg

`func (o *ServiceDefinitionV1) SetOrg(v ServiceDefinitionV1Org)`

SetOrg sets Org field to given value.

### HasOrg

`func (o *ServiceDefinitionV1) HasOrg() bool`

HasOrg returns a boolean if a field has been set.

### GetSchemaVersion

`func (o *ServiceDefinitionV1) GetSchemaVersion() ServiceDefinitionV1Version`

GetSchemaVersion returns the SchemaVersion field if non-nil, zero value otherwise.

### GetSchemaVersionOk

`func (o *ServiceDefinitionV1) GetSchemaVersionOk() (*ServiceDefinitionV1Version, bool)`

GetSchemaVersionOk returns a tuple with the SchemaVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSchemaVersion

`func (o *ServiceDefinitionV1) SetSchemaVersion(v ServiceDefinitionV1Version)`

SetSchemaVersion sets SchemaVersion field to given value.


### GetTags

`func (o *ServiceDefinitionV1) GetTags() []string`

GetTags returns the Tags field if non-nil, zero value otherwise.

### GetTagsOk

`func (o *ServiceDefinitionV1) GetTagsOk() (*[]string, bool)`

GetTagsOk returns a tuple with the Tags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTags

`func (o *ServiceDefinitionV1) SetTags(v []string)`

SetTags sets Tags field to given value.

### HasTags

`func (o *ServiceDefinitionV1) HasTags() bool`

HasTags returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


