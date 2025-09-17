# EntityV3Service

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ApiVersion** | [**EntityV3APIVersion**](EntityV3APIVersion.md) |  | 
**Datadog** | Pointer to [**EntityV3ServiceDatadog**](EntityV3ServiceDatadog.md) |  | [optional] 
**Extensions** | Pointer to **map[string]interface{}** | Custom extensions. This is the free-formed field to send client-side metadata. No Datadog features are affected by this field. | [optional] 
**Integrations** | Pointer to [**EntityV3Integrations**](EntityV3Integrations.md) |  | [optional] 
**Kind** | [**EntityV3ServiceKind**](EntityV3ServiceKind.md) |  | 
**Metadata** | [**EntityV3Metadata**](EntityV3Metadata.md) |  | 
**Spec** | Pointer to [**EntityV3ServiceSpec**](EntityV3ServiceSpec.md) |  | [optional] 

## Methods

### NewEntityV3Service

`func NewEntityV3Service(apiVersion EntityV3APIVersion, kind EntityV3ServiceKind, metadata EntityV3Metadata, ) *EntityV3Service`

NewEntityV3Service instantiates a new EntityV3Service object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEntityV3ServiceWithDefaults

`func NewEntityV3ServiceWithDefaults() *EntityV3Service`

NewEntityV3ServiceWithDefaults instantiates a new EntityV3Service object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetApiVersion

`func (o *EntityV3Service) GetApiVersion() EntityV3APIVersion`

GetApiVersion returns the ApiVersion field if non-nil, zero value otherwise.

### GetApiVersionOk

`func (o *EntityV3Service) GetApiVersionOk() (*EntityV3APIVersion, bool)`

GetApiVersionOk returns a tuple with the ApiVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApiVersion

`func (o *EntityV3Service) SetApiVersion(v EntityV3APIVersion)`

SetApiVersion sets ApiVersion field to given value.


### GetDatadog

`func (o *EntityV3Service) GetDatadog() EntityV3ServiceDatadog`

GetDatadog returns the Datadog field if non-nil, zero value otherwise.

### GetDatadogOk

`func (o *EntityV3Service) GetDatadogOk() (*EntityV3ServiceDatadog, bool)`

GetDatadogOk returns a tuple with the Datadog field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDatadog

`func (o *EntityV3Service) SetDatadog(v EntityV3ServiceDatadog)`

SetDatadog sets Datadog field to given value.

### HasDatadog

`func (o *EntityV3Service) HasDatadog() bool`

HasDatadog returns a boolean if a field has been set.

### GetExtensions

`func (o *EntityV3Service) GetExtensions() map[string]interface{}`

GetExtensions returns the Extensions field if non-nil, zero value otherwise.

### GetExtensionsOk

`func (o *EntityV3Service) GetExtensionsOk() (*map[string]interface{}, bool)`

GetExtensionsOk returns a tuple with the Extensions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExtensions

`func (o *EntityV3Service) SetExtensions(v map[string]interface{})`

SetExtensions sets Extensions field to given value.

### HasExtensions

`func (o *EntityV3Service) HasExtensions() bool`

HasExtensions returns a boolean if a field has been set.

### GetIntegrations

`func (o *EntityV3Service) GetIntegrations() EntityV3Integrations`

GetIntegrations returns the Integrations field if non-nil, zero value otherwise.

### GetIntegrationsOk

`func (o *EntityV3Service) GetIntegrationsOk() (*EntityV3Integrations, bool)`

GetIntegrationsOk returns a tuple with the Integrations field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIntegrations

`func (o *EntityV3Service) SetIntegrations(v EntityV3Integrations)`

SetIntegrations sets Integrations field to given value.

### HasIntegrations

`func (o *EntityV3Service) HasIntegrations() bool`

HasIntegrations returns a boolean if a field has been set.

### GetKind

`func (o *EntityV3Service) GetKind() EntityV3ServiceKind`

GetKind returns the Kind field if non-nil, zero value otherwise.

### GetKindOk

`func (o *EntityV3Service) GetKindOk() (*EntityV3ServiceKind, bool)`

GetKindOk returns a tuple with the Kind field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKind

`func (o *EntityV3Service) SetKind(v EntityV3ServiceKind)`

SetKind sets Kind field to given value.


### GetMetadata

`func (o *EntityV3Service) GetMetadata() EntityV3Metadata`

GetMetadata returns the Metadata field if non-nil, zero value otherwise.

### GetMetadataOk

`func (o *EntityV3Service) GetMetadataOk() (*EntityV3Metadata, bool)`

GetMetadataOk returns a tuple with the Metadata field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetadata

`func (o *EntityV3Service) SetMetadata(v EntityV3Metadata)`

SetMetadata sets Metadata field to given value.


### GetSpec

`func (o *EntityV3Service) GetSpec() EntityV3ServiceSpec`

GetSpec returns the Spec field if non-nil, zero value otherwise.

### GetSpecOk

`func (o *EntityV3Service) GetSpecOk() (*EntityV3ServiceSpec, bool)`

GetSpecOk returns a tuple with the Spec field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSpec

`func (o *EntityV3Service) SetSpec(v EntityV3ServiceSpec)`

SetSpec sets Spec field to given value.

### HasSpec

`func (o *EntityV3Service) HasSpec() bool`

HasSpec returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


