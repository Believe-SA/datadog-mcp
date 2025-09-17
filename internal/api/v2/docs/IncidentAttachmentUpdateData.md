# IncidentAttachmentUpdateData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**IncidentAttachmentUpdateAttributes**](IncidentAttachmentUpdateAttributes.md) |  | [optional] 
**Id** | Pointer to **string** | A unique identifier that represents the incident attachment. | [optional] 
**Type** | [**IncidentAttachmentType**](IncidentAttachmentType.md) |  | [default to INCIDENT_ATTACHMENTS]

## Methods

### NewIncidentAttachmentUpdateData

`func NewIncidentAttachmentUpdateData(type_ IncidentAttachmentType, ) *IncidentAttachmentUpdateData`

NewIncidentAttachmentUpdateData instantiates a new IncidentAttachmentUpdateData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewIncidentAttachmentUpdateDataWithDefaults

`func NewIncidentAttachmentUpdateDataWithDefaults() *IncidentAttachmentUpdateData`

NewIncidentAttachmentUpdateDataWithDefaults instantiates a new IncidentAttachmentUpdateData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *IncidentAttachmentUpdateData) GetAttributes() IncidentAttachmentUpdateAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *IncidentAttachmentUpdateData) GetAttributesOk() (*IncidentAttachmentUpdateAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *IncidentAttachmentUpdateData) SetAttributes(v IncidentAttachmentUpdateAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *IncidentAttachmentUpdateData) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *IncidentAttachmentUpdateData) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *IncidentAttachmentUpdateData) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *IncidentAttachmentUpdateData) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *IncidentAttachmentUpdateData) HasId() bool`

HasId returns a boolean if a field has been set.

### GetType

`func (o *IncidentAttachmentUpdateData) GetType() IncidentAttachmentType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *IncidentAttachmentUpdateData) GetTypeOk() (*IncidentAttachmentType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *IncidentAttachmentUpdateData) SetType(v IncidentAttachmentType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


