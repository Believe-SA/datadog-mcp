# IncidentResponseRelationships

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attachments** | Pointer to [**RelationshipToIncidentAttachment**](RelationshipToIncidentAttachment.md) |  | [optional] 
**CommanderUser** | Pointer to [**NullableNullableRelationshipToUser**](NullableRelationshipToUser.md) |  | [optional] 
**CreatedByUser** | Pointer to [**RelationshipToUser**](RelationshipToUser.md) |  | [optional] 
**Impacts** | Pointer to [**RelationshipToIncidentImpacts**](RelationshipToIncidentImpacts.md) |  | [optional] 
**Integrations** | Pointer to [**RelationshipToIncidentIntegrationMetadatas**](RelationshipToIncidentIntegrationMetadatas.md) |  | [optional] 
**LastModifiedByUser** | Pointer to [**RelationshipToUser**](RelationshipToUser.md) |  | [optional] 
**Responders** | Pointer to [**RelationshipToIncidentResponders**](RelationshipToIncidentResponders.md) |  | [optional] 
**UserDefinedFields** | Pointer to [**RelationshipToIncidentUserDefinedFields**](RelationshipToIncidentUserDefinedFields.md) |  | [optional] 

## Methods

### NewIncidentResponseRelationships

`func NewIncidentResponseRelationships() *IncidentResponseRelationships`

NewIncidentResponseRelationships instantiates a new IncidentResponseRelationships object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewIncidentResponseRelationshipsWithDefaults

`func NewIncidentResponseRelationshipsWithDefaults() *IncidentResponseRelationships`

NewIncidentResponseRelationshipsWithDefaults instantiates a new IncidentResponseRelationships object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttachments

`func (o *IncidentResponseRelationships) GetAttachments() RelationshipToIncidentAttachment`

GetAttachments returns the Attachments field if non-nil, zero value otherwise.

### GetAttachmentsOk

`func (o *IncidentResponseRelationships) GetAttachmentsOk() (*RelationshipToIncidentAttachment, bool)`

GetAttachmentsOk returns a tuple with the Attachments field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttachments

`func (o *IncidentResponseRelationships) SetAttachments(v RelationshipToIncidentAttachment)`

SetAttachments sets Attachments field to given value.

### HasAttachments

`func (o *IncidentResponseRelationships) HasAttachments() bool`

HasAttachments returns a boolean if a field has been set.

### GetCommanderUser

`func (o *IncidentResponseRelationships) GetCommanderUser() NullableRelationshipToUser`

GetCommanderUser returns the CommanderUser field if non-nil, zero value otherwise.

### GetCommanderUserOk

`func (o *IncidentResponseRelationships) GetCommanderUserOk() (*NullableRelationshipToUser, bool)`

GetCommanderUserOk returns a tuple with the CommanderUser field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCommanderUser

`func (o *IncidentResponseRelationships) SetCommanderUser(v NullableRelationshipToUser)`

SetCommanderUser sets CommanderUser field to given value.

### HasCommanderUser

`func (o *IncidentResponseRelationships) HasCommanderUser() bool`

HasCommanderUser returns a boolean if a field has been set.

### SetCommanderUserNil

`func (o *IncidentResponseRelationships) SetCommanderUserNil(b bool)`

 SetCommanderUserNil sets the value for CommanderUser to be an explicit nil

### UnsetCommanderUser
`func (o *IncidentResponseRelationships) UnsetCommanderUser()`

UnsetCommanderUser ensures that no value is present for CommanderUser, not even an explicit nil
### GetCreatedByUser

`func (o *IncidentResponseRelationships) GetCreatedByUser() RelationshipToUser`

GetCreatedByUser returns the CreatedByUser field if non-nil, zero value otherwise.

### GetCreatedByUserOk

`func (o *IncidentResponseRelationships) GetCreatedByUserOk() (*RelationshipToUser, bool)`

GetCreatedByUserOk returns a tuple with the CreatedByUser field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedByUser

`func (o *IncidentResponseRelationships) SetCreatedByUser(v RelationshipToUser)`

SetCreatedByUser sets CreatedByUser field to given value.

### HasCreatedByUser

`func (o *IncidentResponseRelationships) HasCreatedByUser() bool`

HasCreatedByUser returns a boolean if a field has been set.

### GetImpacts

`func (o *IncidentResponseRelationships) GetImpacts() RelationshipToIncidentImpacts`

GetImpacts returns the Impacts field if non-nil, zero value otherwise.

### GetImpactsOk

`func (o *IncidentResponseRelationships) GetImpactsOk() (*RelationshipToIncidentImpacts, bool)`

GetImpactsOk returns a tuple with the Impacts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetImpacts

`func (o *IncidentResponseRelationships) SetImpacts(v RelationshipToIncidentImpacts)`

SetImpacts sets Impacts field to given value.

### HasImpacts

`func (o *IncidentResponseRelationships) HasImpacts() bool`

HasImpacts returns a boolean if a field has been set.

### GetIntegrations

`func (o *IncidentResponseRelationships) GetIntegrations() RelationshipToIncidentIntegrationMetadatas`

GetIntegrations returns the Integrations field if non-nil, zero value otherwise.

### GetIntegrationsOk

`func (o *IncidentResponseRelationships) GetIntegrationsOk() (*RelationshipToIncidentIntegrationMetadatas, bool)`

GetIntegrationsOk returns a tuple with the Integrations field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIntegrations

`func (o *IncidentResponseRelationships) SetIntegrations(v RelationshipToIncidentIntegrationMetadatas)`

SetIntegrations sets Integrations field to given value.

### HasIntegrations

`func (o *IncidentResponseRelationships) HasIntegrations() bool`

HasIntegrations returns a boolean if a field has been set.

### GetLastModifiedByUser

`func (o *IncidentResponseRelationships) GetLastModifiedByUser() RelationshipToUser`

GetLastModifiedByUser returns the LastModifiedByUser field if non-nil, zero value otherwise.

### GetLastModifiedByUserOk

`func (o *IncidentResponseRelationships) GetLastModifiedByUserOk() (*RelationshipToUser, bool)`

GetLastModifiedByUserOk returns a tuple with the LastModifiedByUser field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastModifiedByUser

`func (o *IncidentResponseRelationships) SetLastModifiedByUser(v RelationshipToUser)`

SetLastModifiedByUser sets LastModifiedByUser field to given value.

### HasLastModifiedByUser

`func (o *IncidentResponseRelationships) HasLastModifiedByUser() bool`

HasLastModifiedByUser returns a boolean if a field has been set.

### GetResponders

`func (o *IncidentResponseRelationships) GetResponders() RelationshipToIncidentResponders`

GetResponders returns the Responders field if non-nil, zero value otherwise.

### GetRespondersOk

`func (o *IncidentResponseRelationships) GetRespondersOk() (*RelationshipToIncidentResponders, bool)`

GetRespondersOk returns a tuple with the Responders field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResponders

`func (o *IncidentResponseRelationships) SetResponders(v RelationshipToIncidentResponders)`

SetResponders sets Responders field to given value.

### HasResponders

`func (o *IncidentResponseRelationships) HasResponders() bool`

HasResponders returns a boolean if a field has been set.

### GetUserDefinedFields

`func (o *IncidentResponseRelationships) GetUserDefinedFields() RelationshipToIncidentUserDefinedFields`

GetUserDefinedFields returns the UserDefinedFields field if non-nil, zero value otherwise.

### GetUserDefinedFieldsOk

`func (o *IncidentResponseRelationships) GetUserDefinedFieldsOk() (*RelationshipToIncidentUserDefinedFields, bool)`

GetUserDefinedFieldsOk returns a tuple with the UserDefinedFields field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUserDefinedFields

`func (o *IncidentResponseRelationships) SetUserDefinedFields(v RelationshipToIncidentUserDefinedFields)`

SetUserDefinedFields sets UserDefinedFields field to given value.

### HasUserDefinedFields

`func (o *IncidentResponseRelationships) HasUserDefinedFields() bool`

HasUserDefinedFields returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


