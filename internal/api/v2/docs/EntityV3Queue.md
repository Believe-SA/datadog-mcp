# EntityV3Queue

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ApiVersion** | [**EntityV3APIVersion**](EntityV3APIVersion.md) |  | 
**Datadog** | Pointer to [**EntityV3QueueDatadog**](EntityV3QueueDatadog.md) |  | [optional] 
**Extensions** | Pointer to **map[string]interface{}** | Custom extensions. This is the free-formed field to send client-side metadata. No Datadog features are affected by this field. | [optional] 
**Integrations** | Pointer to [**EntityV3Integrations**](EntityV3Integrations.md) |  | [optional] 
**Kind** | [**EntityV3QueueKind**](EntityV3QueueKind.md) |  | 
**Metadata** | [**EntityV3Metadata**](EntityV3Metadata.md) |  | 
**Spec** | Pointer to [**EntityV3QueueSpec**](EntityV3QueueSpec.md) |  | [optional] 

## Methods

### NewEntityV3Queue

`func NewEntityV3Queue(apiVersion EntityV3APIVersion, kind EntityV3QueueKind, metadata EntityV3Metadata, ) *EntityV3Queue`

NewEntityV3Queue instantiates a new EntityV3Queue object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEntityV3QueueWithDefaults

`func NewEntityV3QueueWithDefaults() *EntityV3Queue`

NewEntityV3QueueWithDefaults instantiates a new EntityV3Queue object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetApiVersion

`func (o *EntityV3Queue) GetApiVersion() EntityV3APIVersion`

GetApiVersion returns the ApiVersion field if non-nil, zero value otherwise.

### GetApiVersionOk

`func (o *EntityV3Queue) GetApiVersionOk() (*EntityV3APIVersion, bool)`

GetApiVersionOk returns a tuple with the ApiVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApiVersion

`func (o *EntityV3Queue) SetApiVersion(v EntityV3APIVersion)`

SetApiVersion sets ApiVersion field to given value.


### GetDatadog

`func (o *EntityV3Queue) GetDatadog() EntityV3QueueDatadog`

GetDatadog returns the Datadog field if non-nil, zero value otherwise.

### GetDatadogOk

`func (o *EntityV3Queue) GetDatadogOk() (*EntityV3QueueDatadog, bool)`

GetDatadogOk returns a tuple with the Datadog field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDatadog

`func (o *EntityV3Queue) SetDatadog(v EntityV3QueueDatadog)`

SetDatadog sets Datadog field to given value.

### HasDatadog

`func (o *EntityV3Queue) HasDatadog() bool`

HasDatadog returns a boolean if a field has been set.

### GetExtensions

`func (o *EntityV3Queue) GetExtensions() map[string]interface{}`

GetExtensions returns the Extensions field if non-nil, zero value otherwise.

### GetExtensionsOk

`func (o *EntityV3Queue) GetExtensionsOk() (*map[string]interface{}, bool)`

GetExtensionsOk returns a tuple with the Extensions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExtensions

`func (o *EntityV3Queue) SetExtensions(v map[string]interface{})`

SetExtensions sets Extensions field to given value.

### HasExtensions

`func (o *EntityV3Queue) HasExtensions() bool`

HasExtensions returns a boolean if a field has been set.

### GetIntegrations

`func (o *EntityV3Queue) GetIntegrations() EntityV3Integrations`

GetIntegrations returns the Integrations field if non-nil, zero value otherwise.

### GetIntegrationsOk

`func (o *EntityV3Queue) GetIntegrationsOk() (*EntityV3Integrations, bool)`

GetIntegrationsOk returns a tuple with the Integrations field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIntegrations

`func (o *EntityV3Queue) SetIntegrations(v EntityV3Integrations)`

SetIntegrations sets Integrations field to given value.

### HasIntegrations

`func (o *EntityV3Queue) HasIntegrations() bool`

HasIntegrations returns a boolean if a field has been set.

### GetKind

`func (o *EntityV3Queue) GetKind() EntityV3QueueKind`

GetKind returns the Kind field if non-nil, zero value otherwise.

### GetKindOk

`func (o *EntityV3Queue) GetKindOk() (*EntityV3QueueKind, bool)`

GetKindOk returns a tuple with the Kind field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKind

`func (o *EntityV3Queue) SetKind(v EntityV3QueueKind)`

SetKind sets Kind field to given value.


### GetMetadata

`func (o *EntityV3Queue) GetMetadata() EntityV3Metadata`

GetMetadata returns the Metadata field if non-nil, zero value otherwise.

### GetMetadataOk

`func (o *EntityV3Queue) GetMetadataOk() (*EntityV3Metadata, bool)`

GetMetadataOk returns a tuple with the Metadata field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetadata

`func (o *EntityV3Queue) SetMetadata(v EntityV3Metadata)`

SetMetadata sets Metadata field to given value.


### GetSpec

`func (o *EntityV3Queue) GetSpec() EntityV3QueueSpec`

GetSpec returns the Spec field if non-nil, zero value otherwise.

### GetSpecOk

`func (o *EntityV3Queue) GetSpecOk() (*EntityV3QueueSpec, bool)`

GetSpecOk returns a tuple with the Spec field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSpec

`func (o *EntityV3Queue) SetSpec(v EntityV3QueueSpec)`

SetSpec sets Spec field to given value.

### HasSpec

`func (o *EntityV3Queue) HasSpec() bool`

HasSpec returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


