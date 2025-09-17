# IncidentAttachmentData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | [**IncidentAttachmentAttributes**](IncidentAttachmentAttributes.md) |  | 
**Id** | **string** | A unique identifier that represents the incident attachment. | 
**Relationships** | [**IncidentAttachmentRelationships**](IncidentAttachmentRelationships.md) |  | 
**Type** | [**IncidentAttachmentType**](IncidentAttachmentType.md) |  | [default to INCIDENT_ATTACHMENTS]

## Methods

### NewIncidentAttachmentData

`func NewIncidentAttachmentData(attributes IncidentAttachmentAttributes, id string, relationships IncidentAttachmentRelationships, type_ IncidentAttachmentType, ) *IncidentAttachmentData`

NewIncidentAttachmentData instantiates a new IncidentAttachmentData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewIncidentAttachmentDataWithDefaults

`func NewIncidentAttachmentDataWithDefaults() *IncidentAttachmentData`

NewIncidentAttachmentDataWithDefaults instantiates a new IncidentAttachmentData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *IncidentAttachmentData) GetAttributes() IncidentAttachmentAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *IncidentAttachmentData) GetAttributesOk() (*IncidentAttachmentAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *IncidentAttachmentData) SetAttributes(v IncidentAttachmentAttributes)`

SetAttributes sets Attributes field to given value.


### GetId

`func (o *IncidentAttachmentData) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *IncidentAttachmentData) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *IncidentAttachmentData) SetId(v string)`

SetId sets Id field to given value.


### GetRelationships

`func (o *IncidentAttachmentData) GetRelationships() IncidentAttachmentRelationships`

GetRelationships returns the Relationships field if non-nil, zero value otherwise.

### GetRelationshipsOk

`func (o *IncidentAttachmentData) GetRelationshipsOk() (*IncidentAttachmentRelationships, bool)`

GetRelationshipsOk returns a tuple with the Relationships field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRelationships

`func (o *IncidentAttachmentData) SetRelationships(v IncidentAttachmentRelationships)`

SetRelationships sets Relationships field to given value.


### GetType

`func (o *IncidentAttachmentData) GetType() IncidentAttachmentType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *IncidentAttachmentData) GetTypeOk() (*IncidentAttachmentType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *IncidentAttachmentData) SetType(v IncidentAttachmentType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


