# IncidentAttachmentsResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | [**[]IncidentAttachmentData**](IncidentAttachmentData.md) | An array of incident attachments. | 
**Included** | Pointer to [**[]User**](User.md) | Included related resources that the user requested. | [optional] 

## Methods

### NewIncidentAttachmentsResponse

`func NewIncidentAttachmentsResponse(data []IncidentAttachmentData, ) *IncidentAttachmentsResponse`

NewIncidentAttachmentsResponse instantiates a new IncidentAttachmentsResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewIncidentAttachmentsResponseWithDefaults

`func NewIncidentAttachmentsResponseWithDefaults() *IncidentAttachmentsResponse`

NewIncidentAttachmentsResponseWithDefaults instantiates a new IncidentAttachmentsResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *IncidentAttachmentsResponse) GetData() []IncidentAttachmentData`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *IncidentAttachmentsResponse) GetDataOk() (*[]IncidentAttachmentData, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *IncidentAttachmentsResponse) SetData(v []IncidentAttachmentData)`

SetData sets Data field to given value.


### GetIncluded

`func (o *IncidentAttachmentsResponse) GetIncluded() []User`

GetIncluded returns the Included field if non-nil, zero value otherwise.

### GetIncludedOk

`func (o *IncidentAttachmentsResponse) GetIncludedOk() (*[]User, bool)`

GetIncludedOk returns a tuple with the Included field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIncluded

`func (o *IncidentAttachmentsResponse) SetIncluded(v []User)`

SetIncluded sets Included field to given value.

### HasIncluded

`func (o *IncidentAttachmentsResponse) HasIncluded() bool`

HasIncluded returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


