# IncidentIntegrationMetadataResponseData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**IncidentIntegrationMetadataAttributes**](IncidentIntegrationMetadataAttributes.md) |  | [optional] 
**Id** | **string** | The incident integration metadata&#39;s ID. | 
**Relationships** | Pointer to [**IncidentIntegrationRelationships**](IncidentIntegrationRelationships.md) |  | [optional] 
**Type** | [**IncidentIntegrationMetadataType**](IncidentIntegrationMetadataType.md) |  | [default to INCIDENT_INTEGRATIONS]

## Methods

### NewIncidentIntegrationMetadataResponseData

`func NewIncidentIntegrationMetadataResponseData(id string, type_ IncidentIntegrationMetadataType, ) *IncidentIntegrationMetadataResponseData`

NewIncidentIntegrationMetadataResponseData instantiates a new IncidentIntegrationMetadataResponseData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewIncidentIntegrationMetadataResponseDataWithDefaults

`func NewIncidentIntegrationMetadataResponseDataWithDefaults() *IncidentIntegrationMetadataResponseData`

NewIncidentIntegrationMetadataResponseDataWithDefaults instantiates a new IncidentIntegrationMetadataResponseData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *IncidentIntegrationMetadataResponseData) GetAttributes() IncidentIntegrationMetadataAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *IncidentIntegrationMetadataResponseData) GetAttributesOk() (*IncidentIntegrationMetadataAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *IncidentIntegrationMetadataResponseData) SetAttributes(v IncidentIntegrationMetadataAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *IncidentIntegrationMetadataResponseData) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *IncidentIntegrationMetadataResponseData) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *IncidentIntegrationMetadataResponseData) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *IncidentIntegrationMetadataResponseData) SetId(v string)`

SetId sets Id field to given value.


### GetRelationships

`func (o *IncidentIntegrationMetadataResponseData) GetRelationships() IncidentIntegrationRelationships`

GetRelationships returns the Relationships field if non-nil, zero value otherwise.

### GetRelationshipsOk

`func (o *IncidentIntegrationMetadataResponseData) GetRelationshipsOk() (*IncidentIntegrationRelationships, bool)`

GetRelationshipsOk returns a tuple with the Relationships field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRelationships

`func (o *IncidentIntegrationMetadataResponseData) SetRelationships(v IncidentIntegrationRelationships)`

SetRelationships sets Relationships field to given value.

### HasRelationships

`func (o *IncidentIntegrationMetadataResponseData) HasRelationships() bool`

HasRelationships returns a boolean if a field has been set.

### GetType

`func (o *IncidentIntegrationMetadataResponseData) GetType() IncidentIntegrationMetadataType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *IncidentIntegrationMetadataResponseData) GetTypeOk() (*IncidentIntegrationMetadataType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *IncidentIntegrationMetadataResponseData) SetType(v IncidentIntegrationMetadataType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


