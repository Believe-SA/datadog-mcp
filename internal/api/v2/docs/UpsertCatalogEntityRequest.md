# UpsertCatalogEntityRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ApiVersion** | [**EntityV3APIVersion**](EntityV3APIVersion.md) |  | 
**Datadog** | Pointer to [**EntityV3APIDatadog**](EntityV3APIDatadog.md) |  | [optional] 
**Extensions** | Pointer to **map[string]map[string]interface{}** | Custom extensions. This is the free-formed field to send client-side metadata. No Datadog features are affected by this field. | [optional] 
**Integrations** | Pointer to [**EntityV3Integrations**](EntityV3Integrations.md) |  | [optional] 
**Kind** | [**EntityV3APIKind**](EntityV3APIKind.md) |  | 
**Metadata** | [**EntityV3Metadata**](EntityV3Metadata.md) |  | 
**Spec** | Pointer to [**EntityV3APISpec**](EntityV3APISpec.md) |  | [optional] 

## Methods

### NewUpsertCatalogEntityRequest

`func NewUpsertCatalogEntityRequest(apiVersion EntityV3APIVersion, kind EntityV3APIKind, metadata EntityV3Metadata, ) *UpsertCatalogEntityRequest`

NewUpsertCatalogEntityRequest instantiates a new UpsertCatalogEntityRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUpsertCatalogEntityRequestWithDefaults

`func NewUpsertCatalogEntityRequestWithDefaults() *UpsertCatalogEntityRequest`

NewUpsertCatalogEntityRequestWithDefaults instantiates a new UpsertCatalogEntityRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetApiVersion

`func (o *UpsertCatalogEntityRequest) GetApiVersion() EntityV3APIVersion`

GetApiVersion returns the ApiVersion field if non-nil, zero value otherwise.

### GetApiVersionOk

`func (o *UpsertCatalogEntityRequest) GetApiVersionOk() (*EntityV3APIVersion, bool)`

GetApiVersionOk returns a tuple with the ApiVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApiVersion

`func (o *UpsertCatalogEntityRequest) SetApiVersion(v EntityV3APIVersion)`

SetApiVersion sets ApiVersion field to given value.


### GetDatadog

`func (o *UpsertCatalogEntityRequest) GetDatadog() EntityV3APIDatadog`

GetDatadog returns the Datadog field if non-nil, zero value otherwise.

### GetDatadogOk

`func (o *UpsertCatalogEntityRequest) GetDatadogOk() (*EntityV3APIDatadog, bool)`

GetDatadogOk returns a tuple with the Datadog field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDatadog

`func (o *UpsertCatalogEntityRequest) SetDatadog(v EntityV3APIDatadog)`

SetDatadog sets Datadog field to given value.

### HasDatadog

`func (o *UpsertCatalogEntityRequest) HasDatadog() bool`

HasDatadog returns a boolean if a field has been set.

### GetExtensions

`func (o *UpsertCatalogEntityRequest) GetExtensions() map[string]map[string]interface{}`

GetExtensions returns the Extensions field if non-nil, zero value otherwise.

### GetExtensionsOk

`func (o *UpsertCatalogEntityRequest) GetExtensionsOk() (*map[string]map[string]interface{}, bool)`

GetExtensionsOk returns a tuple with the Extensions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExtensions

`func (o *UpsertCatalogEntityRequest) SetExtensions(v map[string]map[string]interface{})`

SetExtensions sets Extensions field to given value.

### HasExtensions

`func (o *UpsertCatalogEntityRequest) HasExtensions() bool`

HasExtensions returns a boolean if a field has been set.

### GetIntegrations

`func (o *UpsertCatalogEntityRequest) GetIntegrations() EntityV3Integrations`

GetIntegrations returns the Integrations field if non-nil, zero value otherwise.

### GetIntegrationsOk

`func (o *UpsertCatalogEntityRequest) GetIntegrationsOk() (*EntityV3Integrations, bool)`

GetIntegrationsOk returns a tuple with the Integrations field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIntegrations

`func (o *UpsertCatalogEntityRequest) SetIntegrations(v EntityV3Integrations)`

SetIntegrations sets Integrations field to given value.

### HasIntegrations

`func (o *UpsertCatalogEntityRequest) HasIntegrations() bool`

HasIntegrations returns a boolean if a field has been set.

### GetKind

`func (o *UpsertCatalogEntityRequest) GetKind() EntityV3APIKind`

GetKind returns the Kind field if non-nil, zero value otherwise.

### GetKindOk

`func (o *UpsertCatalogEntityRequest) GetKindOk() (*EntityV3APIKind, bool)`

GetKindOk returns a tuple with the Kind field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKind

`func (o *UpsertCatalogEntityRequest) SetKind(v EntityV3APIKind)`

SetKind sets Kind field to given value.


### GetMetadata

`func (o *UpsertCatalogEntityRequest) GetMetadata() EntityV3Metadata`

GetMetadata returns the Metadata field if non-nil, zero value otherwise.

### GetMetadataOk

`func (o *UpsertCatalogEntityRequest) GetMetadataOk() (*EntityV3Metadata, bool)`

GetMetadataOk returns a tuple with the Metadata field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetadata

`func (o *UpsertCatalogEntityRequest) SetMetadata(v EntityV3Metadata)`

SetMetadata sets Metadata field to given value.


### GetSpec

`func (o *UpsertCatalogEntityRequest) GetSpec() EntityV3APISpec`

GetSpec returns the Spec field if non-nil, zero value otherwise.

### GetSpecOk

`func (o *UpsertCatalogEntityRequest) GetSpecOk() (*EntityV3APISpec, bool)`

GetSpecOk returns a tuple with the Spec field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSpec

`func (o *UpsertCatalogEntityRequest) SetSpec(v EntityV3APISpec)`

SetSpec sets Spec field to given value.

### HasSpec

`func (o *UpsertCatalogEntityRequest) HasSpec() bool`

HasSpec returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


