# IncidentAttachmentLinkAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attachment** | [**IncidentAttachmentLinkAttributesAttachmentObject**](IncidentAttachmentLinkAttributesAttachmentObject.md) |  | 
**AttachmentType** | [**IncidentAttachmentLinkAttachmentType**](IncidentAttachmentLinkAttachmentType.md) |  | [default to LINK]
**Modified** | Pointer to **time.Time** | Timestamp when the incident attachment link was last modified. | [optional] [readonly] 

## Methods

### NewIncidentAttachmentLinkAttributes

`func NewIncidentAttachmentLinkAttributes(attachment IncidentAttachmentLinkAttributesAttachmentObject, attachmentType IncidentAttachmentLinkAttachmentType, ) *IncidentAttachmentLinkAttributes`

NewIncidentAttachmentLinkAttributes instantiates a new IncidentAttachmentLinkAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewIncidentAttachmentLinkAttributesWithDefaults

`func NewIncidentAttachmentLinkAttributesWithDefaults() *IncidentAttachmentLinkAttributes`

NewIncidentAttachmentLinkAttributesWithDefaults instantiates a new IncidentAttachmentLinkAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttachment

`func (o *IncidentAttachmentLinkAttributes) GetAttachment() IncidentAttachmentLinkAttributesAttachmentObject`

GetAttachment returns the Attachment field if non-nil, zero value otherwise.

### GetAttachmentOk

`func (o *IncidentAttachmentLinkAttributes) GetAttachmentOk() (*IncidentAttachmentLinkAttributesAttachmentObject, bool)`

GetAttachmentOk returns a tuple with the Attachment field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttachment

`func (o *IncidentAttachmentLinkAttributes) SetAttachment(v IncidentAttachmentLinkAttributesAttachmentObject)`

SetAttachment sets Attachment field to given value.


### GetAttachmentType

`func (o *IncidentAttachmentLinkAttributes) GetAttachmentType() IncidentAttachmentLinkAttachmentType`

GetAttachmentType returns the AttachmentType field if non-nil, zero value otherwise.

### GetAttachmentTypeOk

`func (o *IncidentAttachmentLinkAttributes) GetAttachmentTypeOk() (*IncidentAttachmentLinkAttachmentType, bool)`

GetAttachmentTypeOk returns a tuple with the AttachmentType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttachmentType

`func (o *IncidentAttachmentLinkAttributes) SetAttachmentType(v IncidentAttachmentLinkAttachmentType)`

SetAttachmentType sets AttachmentType field to given value.


### GetModified

`func (o *IncidentAttachmentLinkAttributes) GetModified() time.Time`

GetModified returns the Modified field if non-nil, zero value otherwise.

### GetModifiedOk

`func (o *IncidentAttachmentLinkAttributes) GetModifiedOk() (*time.Time, bool)`

GetModifiedOk returns a tuple with the Modified field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModified

`func (o *IncidentAttachmentLinkAttributes) SetModified(v time.Time)`

SetModified sets Modified field to given value.

### HasModified

`func (o *IncidentAttachmentLinkAttributes) HasModified() bool`

HasModified returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


