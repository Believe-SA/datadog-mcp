# RelationshipToIncidentAttachmentData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** | A unique identifier that represents the attachment. | 
**Type** | [**IncidentAttachmentType**](IncidentAttachmentType.md) |  | [default to INCIDENT_ATTACHMENTS]

## Methods

### NewRelationshipToIncidentAttachmentData

`func NewRelationshipToIncidentAttachmentData(id string, type_ IncidentAttachmentType, ) *RelationshipToIncidentAttachmentData`

NewRelationshipToIncidentAttachmentData instantiates a new RelationshipToIncidentAttachmentData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRelationshipToIncidentAttachmentDataWithDefaults

`func NewRelationshipToIncidentAttachmentDataWithDefaults() *RelationshipToIncidentAttachmentData`

NewRelationshipToIncidentAttachmentDataWithDefaults instantiates a new RelationshipToIncidentAttachmentData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *RelationshipToIncidentAttachmentData) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *RelationshipToIncidentAttachmentData) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *RelationshipToIncidentAttachmentData) SetId(v string)`

SetId sets Id field to given value.


### GetType

`func (o *RelationshipToIncidentAttachmentData) GetType() IncidentAttachmentType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *RelationshipToIncidentAttachmentData) GetTypeOk() (*IncidentAttachmentType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *RelationshipToIncidentAttachmentData) SetType(v IncidentAttachmentType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


