# IncidentResponseIncludedItem

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | [**IncidentAttachmentAttributes**](IncidentAttachmentAttributes.md) |  | 
**Id** | **string** | A unique identifier that represents the incident attachment. | 
**Type** | [**IncidentAttachmentType**](IncidentAttachmentType.md) |  | [default to INCIDENT_ATTACHMENTS]
**Relationships** | [**IncidentAttachmentRelationships**](IncidentAttachmentRelationships.md) |  | 

## Methods

### NewIncidentResponseIncludedItem

`func NewIncidentResponseIncludedItem(attributes IncidentAttachmentAttributes, id string, type_ IncidentAttachmentType, relationships IncidentAttachmentRelationships, ) *IncidentResponseIncludedItem`

NewIncidentResponseIncludedItem instantiates a new IncidentResponseIncludedItem object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewIncidentResponseIncludedItemWithDefaults

`func NewIncidentResponseIncludedItemWithDefaults() *IncidentResponseIncludedItem`

NewIncidentResponseIncludedItemWithDefaults instantiates a new IncidentResponseIncludedItem object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *IncidentResponseIncludedItem) GetAttributes() IncidentAttachmentAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *IncidentResponseIncludedItem) GetAttributesOk() (*IncidentAttachmentAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *IncidentResponseIncludedItem) SetAttributes(v IncidentAttachmentAttributes)`

SetAttributes sets Attributes field to given value.


### GetId

`func (o *IncidentResponseIncludedItem) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *IncidentResponseIncludedItem) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *IncidentResponseIncludedItem) SetId(v string)`

SetId sets Id field to given value.


### GetType

`func (o *IncidentResponseIncludedItem) GetType() IncidentAttachmentType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *IncidentResponseIncludedItem) GetTypeOk() (*IncidentAttachmentType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *IncidentResponseIncludedItem) SetType(v IncidentAttachmentType)`

SetType sets Type field to given value.


### GetRelationships

`func (o *IncidentResponseIncludedItem) GetRelationships() IncidentAttachmentRelationships`

GetRelationships returns the Relationships field if non-nil, zero value otherwise.

### GetRelationshipsOk

`func (o *IncidentResponseIncludedItem) GetRelationshipsOk() (*IncidentAttachmentRelationships, bool)`

GetRelationshipsOk returns a tuple with the Relationships field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRelationships

`func (o *IncidentResponseIncludedItem) SetRelationships(v IncidentAttachmentRelationships)`

SetRelationships sets Relationships field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


