# IncidentIntegrationMetadataAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Created** | Pointer to **time.Time** | Timestamp when the incident todo was created. | [optional] [readonly] 
**IncidentId** | Pointer to **string** | UUID of the incident this integration metadata is connected to. | [optional] 
**IntegrationType** | **int32** | A number indicating the type of integration this metadata is for. 1 indicates Slack; 8 indicates Jira. | 
**Metadata** | [**IncidentIntegrationMetadataMetadata**](IncidentIntegrationMetadataMetadata.md) |  | 
**Modified** | Pointer to **time.Time** | Timestamp when the incident todo was last modified. | [optional] [readonly] 
**Status** | Pointer to **int32** | A number indicating the status of this integration metadata. 0 indicates unknown; 1 indicates pending; 2 indicates complete; 3 indicates manually created; 4 indicates manually updated; 5 indicates failed. | [optional] 

## Methods

### NewIncidentIntegrationMetadataAttributes

`func NewIncidentIntegrationMetadataAttributes(integrationType int32, metadata IncidentIntegrationMetadataMetadata, ) *IncidentIntegrationMetadataAttributes`

NewIncidentIntegrationMetadataAttributes instantiates a new IncidentIntegrationMetadataAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewIncidentIntegrationMetadataAttributesWithDefaults

`func NewIncidentIntegrationMetadataAttributesWithDefaults() *IncidentIntegrationMetadataAttributes`

NewIncidentIntegrationMetadataAttributesWithDefaults instantiates a new IncidentIntegrationMetadataAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCreated

`func (o *IncidentIntegrationMetadataAttributes) GetCreated() time.Time`

GetCreated returns the Created field if non-nil, zero value otherwise.

### GetCreatedOk

`func (o *IncidentIntegrationMetadataAttributes) GetCreatedOk() (*time.Time, bool)`

GetCreatedOk returns a tuple with the Created field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreated

`func (o *IncidentIntegrationMetadataAttributes) SetCreated(v time.Time)`

SetCreated sets Created field to given value.

### HasCreated

`func (o *IncidentIntegrationMetadataAttributes) HasCreated() bool`

HasCreated returns a boolean if a field has been set.

### GetIncidentId

`func (o *IncidentIntegrationMetadataAttributes) GetIncidentId() string`

GetIncidentId returns the IncidentId field if non-nil, zero value otherwise.

### GetIncidentIdOk

`func (o *IncidentIntegrationMetadataAttributes) GetIncidentIdOk() (*string, bool)`

GetIncidentIdOk returns a tuple with the IncidentId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIncidentId

`func (o *IncidentIntegrationMetadataAttributes) SetIncidentId(v string)`

SetIncidentId sets IncidentId field to given value.

### HasIncidentId

`func (o *IncidentIntegrationMetadataAttributes) HasIncidentId() bool`

HasIncidentId returns a boolean if a field has been set.

### GetIntegrationType

`func (o *IncidentIntegrationMetadataAttributes) GetIntegrationType() int32`

GetIntegrationType returns the IntegrationType field if non-nil, zero value otherwise.

### GetIntegrationTypeOk

`func (o *IncidentIntegrationMetadataAttributes) GetIntegrationTypeOk() (*int32, bool)`

GetIntegrationTypeOk returns a tuple with the IntegrationType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIntegrationType

`func (o *IncidentIntegrationMetadataAttributes) SetIntegrationType(v int32)`

SetIntegrationType sets IntegrationType field to given value.


### GetMetadata

`func (o *IncidentIntegrationMetadataAttributes) GetMetadata() IncidentIntegrationMetadataMetadata`

GetMetadata returns the Metadata field if non-nil, zero value otherwise.

### GetMetadataOk

`func (o *IncidentIntegrationMetadataAttributes) GetMetadataOk() (*IncidentIntegrationMetadataMetadata, bool)`

GetMetadataOk returns a tuple with the Metadata field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetadata

`func (o *IncidentIntegrationMetadataAttributes) SetMetadata(v IncidentIntegrationMetadataMetadata)`

SetMetadata sets Metadata field to given value.


### GetModified

`func (o *IncidentIntegrationMetadataAttributes) GetModified() time.Time`

GetModified returns the Modified field if non-nil, zero value otherwise.

### GetModifiedOk

`func (o *IncidentIntegrationMetadataAttributes) GetModifiedOk() (*time.Time, bool)`

GetModifiedOk returns a tuple with the Modified field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModified

`func (o *IncidentIntegrationMetadataAttributes) SetModified(v time.Time)`

SetModified sets Modified field to given value.

### HasModified

`func (o *IncidentIntegrationMetadataAttributes) HasModified() bool`

HasModified returns a boolean if a field has been set.

### GetStatus

`func (o *IncidentIntegrationMetadataAttributes) GetStatus() int32`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *IncidentIntegrationMetadataAttributes) GetStatusOk() (*int32, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *IncidentIntegrationMetadataAttributes) SetStatus(v int32)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *IncidentIntegrationMetadataAttributes) HasStatus() bool`

HasStatus returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


