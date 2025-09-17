# IncidentIntegrationMetadataListResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | [**[]IncidentIntegrationMetadataResponseData**](IncidentIntegrationMetadataResponseData.md) | An array of incident integration metadata. | 
**Included** | Pointer to [**[]User**](User.md) | Included related resources that the user requested. | [optional] [readonly] 
**Meta** | Pointer to [**IncidentResponseMeta**](IncidentResponseMeta.md) |  | [optional] 

## Methods

### NewIncidentIntegrationMetadataListResponse

`func NewIncidentIntegrationMetadataListResponse(data []IncidentIntegrationMetadataResponseData, ) *IncidentIntegrationMetadataListResponse`

NewIncidentIntegrationMetadataListResponse instantiates a new IncidentIntegrationMetadataListResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewIncidentIntegrationMetadataListResponseWithDefaults

`func NewIncidentIntegrationMetadataListResponseWithDefaults() *IncidentIntegrationMetadataListResponse`

NewIncidentIntegrationMetadataListResponseWithDefaults instantiates a new IncidentIntegrationMetadataListResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *IncidentIntegrationMetadataListResponse) GetData() []IncidentIntegrationMetadataResponseData`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *IncidentIntegrationMetadataListResponse) GetDataOk() (*[]IncidentIntegrationMetadataResponseData, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *IncidentIntegrationMetadataListResponse) SetData(v []IncidentIntegrationMetadataResponseData)`

SetData sets Data field to given value.


### GetIncluded

`func (o *IncidentIntegrationMetadataListResponse) GetIncluded() []User`

GetIncluded returns the Included field if non-nil, zero value otherwise.

### GetIncludedOk

`func (o *IncidentIntegrationMetadataListResponse) GetIncludedOk() (*[]User, bool)`

GetIncludedOk returns a tuple with the Included field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIncluded

`func (o *IncidentIntegrationMetadataListResponse) SetIncluded(v []User)`

SetIncluded sets Included field to given value.

### HasIncluded

`func (o *IncidentIntegrationMetadataListResponse) HasIncluded() bool`

HasIncluded returns a boolean if a field has been set.

### GetMeta

`func (o *IncidentIntegrationMetadataListResponse) GetMeta() IncidentResponseMeta`

GetMeta returns the Meta field if non-nil, zero value otherwise.

### GetMetaOk

`func (o *IncidentIntegrationMetadataListResponse) GetMetaOk() (*IncidentResponseMeta, bool)`

GetMetaOk returns a tuple with the Meta field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMeta

`func (o *IncidentIntegrationMetadataListResponse) SetMeta(v IncidentResponseMeta)`

SetMeta sets Meta field to given value.

### HasMeta

`func (o *IncidentIntegrationMetadataListResponse) HasMeta() bool`

HasMeta returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


