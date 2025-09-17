# IncidentAttachmentAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attachment** | [**IncidentAttachmentLinkAttributesAttachmentObject**](IncidentAttachmentLinkAttributesAttachmentObject.md) |  | 
**AttachmentType** | [**IncidentAttachmentLinkAttachmentType**](IncidentAttachmentLinkAttachmentType.md) |  | [default to LINK]
**Modified** | Pointer to **time.Time** | Timestamp when the incident attachment link was last modified. | [optional] [readonly] 

## Methods

### NewIncidentAttachmentAttributes

`func NewIncidentAttachmentAttributes(attachment IncidentAttachmentLinkAttributesAttachmentObject, attachmentType IncidentAttachmentLinkAttachmentType, ) *IncidentAttachmentAttributes`

NewIncidentAttachmentAttributes instantiates a new IncidentAttachmentAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewIncidentAttachmentAttributesWithDefaults

`func NewIncidentAttachmentAttributesWithDefaults() *IncidentAttachmentAttributes`

NewIncidentAttachmentAttributesWithDefaults instantiates a new IncidentAttachmentAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttachment

`func (o *IncidentAttachmentAttributes) GetAttachment() IncidentAttachmentLinkAttributesAttachmentObject`

GetAttachment returns the Attachment field if non-nil, zero value otherwise.

### GetAttachmentOk

`func (o *IncidentAttachmentAttributes) GetAttachmentOk() (*IncidentAttachmentLinkAttributesAttachmentObject, bool)`

GetAttachmentOk returns a tuple with the Attachment field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttachment

`func (o *IncidentAttachmentAttributes) SetAttachment(v IncidentAttachmentLinkAttributesAttachmentObject)`

SetAttachment sets Attachment field to given value.


### GetAttachmentType

`func (o *IncidentAttachmentAttributes) GetAttachmentType() IncidentAttachmentLinkAttachmentType`

GetAttachmentType returns the AttachmentType field if non-nil, zero value otherwise.

### GetAttachmentTypeOk

`func (o *IncidentAttachmentAttributes) GetAttachmentTypeOk() (*IncidentAttachmentLinkAttachmentType, bool)`

GetAttachmentTypeOk returns a tuple with the AttachmentType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttachmentType

`func (o *IncidentAttachmentAttributes) SetAttachmentType(v IncidentAttachmentLinkAttachmentType)`

SetAttachmentType sets AttachmentType field to given value.


### GetModified

`func (o *IncidentAttachmentAttributes) GetModified() time.Time`

GetModified returns the Modified field if non-nil, zero value otherwise.

### GetModifiedOk

`func (o *IncidentAttachmentAttributes) GetModifiedOk() (*time.Time, bool)`

GetModifiedOk returns a tuple with the Modified field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModified

`func (o *IncidentAttachmentAttributes) SetModified(v time.Time)`

SetModified sets Modified field to given value.

### HasModified

`func (o *IncidentAttachmentAttributes) HasModified() bool`

HasModified returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


