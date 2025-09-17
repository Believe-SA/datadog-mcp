# IncidentAttachmentUpdateResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | [**[]IncidentAttachmentData**](IncidentAttachmentData.md) | An array of incident attachments. Only the attachments that were created or updated by the request are returned. | 
**Included** | Pointer to [**[]User**](User.md) | Included related resources that the user requested. | [optional] 

## Methods

### NewIncidentAttachmentUpdateResponse

`func NewIncidentAttachmentUpdateResponse(data []IncidentAttachmentData, ) *IncidentAttachmentUpdateResponse`

NewIncidentAttachmentUpdateResponse instantiates a new IncidentAttachmentUpdateResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewIncidentAttachmentUpdateResponseWithDefaults

`func NewIncidentAttachmentUpdateResponseWithDefaults() *IncidentAttachmentUpdateResponse`

NewIncidentAttachmentUpdateResponseWithDefaults instantiates a new IncidentAttachmentUpdateResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *IncidentAttachmentUpdateResponse) GetData() []IncidentAttachmentData`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *IncidentAttachmentUpdateResponse) GetDataOk() (*[]IncidentAttachmentData, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *IncidentAttachmentUpdateResponse) SetData(v []IncidentAttachmentData)`

SetData sets Data field to given value.


### GetIncluded

`func (o *IncidentAttachmentUpdateResponse) GetIncluded() []User`

GetIncluded returns the Included field if non-nil, zero value otherwise.

### GetIncludedOk

`func (o *IncidentAttachmentUpdateResponse) GetIncludedOk() (*[]User, bool)`

GetIncludedOk returns a tuple with the Included field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIncluded

`func (o *IncidentAttachmentUpdateResponse) SetIncluded(v []User)`

SetIncluded sets Included field to given value.

### HasIncluded

`func (o *IncidentAttachmentUpdateResponse) HasIncluded() bool`

HasIncluded returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


