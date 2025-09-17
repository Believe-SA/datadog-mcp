# IncidentAttachmentUpdateRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | [**[]IncidentAttachmentUpdateData**](IncidentAttachmentUpdateData.md) | An array of incident attachments. An attachment object without an \&quot;id\&quot; key indicates that you want to create that attachment. An attachment object without an \&quot;attributes\&quot; key indicates that you want to delete that attachment. An attachment object with both the \&quot;id\&quot; key and a populated \&quot;attributes\&quot; object indicates that you want to update that attachment. | 

## Methods

### NewIncidentAttachmentUpdateRequest

`func NewIncidentAttachmentUpdateRequest(data []IncidentAttachmentUpdateData, ) *IncidentAttachmentUpdateRequest`

NewIncidentAttachmentUpdateRequest instantiates a new IncidentAttachmentUpdateRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewIncidentAttachmentUpdateRequestWithDefaults

`func NewIncidentAttachmentUpdateRequestWithDefaults() *IncidentAttachmentUpdateRequest`

NewIncidentAttachmentUpdateRequestWithDefaults instantiates a new IncidentAttachmentUpdateRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *IncidentAttachmentUpdateRequest) GetData() []IncidentAttachmentUpdateData`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *IncidentAttachmentUpdateRequest) GetDataOk() (*[]IncidentAttachmentUpdateData, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *IncidentAttachmentUpdateRequest) SetData(v []IncidentAttachmentUpdateData)`

SetData sets Data field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


