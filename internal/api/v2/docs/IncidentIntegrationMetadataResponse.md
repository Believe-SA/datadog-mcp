# IncidentIntegrationMetadataResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | [**IncidentIntegrationMetadataResponseData**](IncidentIntegrationMetadataResponseData.md) |  | 
**Included** | Pointer to [**[]User**](User.md) | Included related resources that the user requested. | [optional] [readonly] 

## Methods

### NewIncidentIntegrationMetadataResponse

`func NewIncidentIntegrationMetadataResponse(data IncidentIntegrationMetadataResponseData, ) *IncidentIntegrationMetadataResponse`

NewIncidentIntegrationMetadataResponse instantiates a new IncidentIntegrationMetadataResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewIncidentIntegrationMetadataResponseWithDefaults

`func NewIncidentIntegrationMetadataResponseWithDefaults() *IncidentIntegrationMetadataResponse`

NewIncidentIntegrationMetadataResponseWithDefaults instantiates a new IncidentIntegrationMetadataResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *IncidentIntegrationMetadataResponse) GetData() IncidentIntegrationMetadataResponseData`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *IncidentIntegrationMetadataResponse) GetDataOk() (*IncidentIntegrationMetadataResponseData, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *IncidentIntegrationMetadataResponse) SetData(v IncidentIntegrationMetadataResponseData)`

SetData sets Data field to given value.


### GetIncluded

`func (o *IncidentIntegrationMetadataResponse) GetIncluded() []User`

GetIncluded returns the Included field if non-nil, zero value otherwise.

### GetIncludedOk

`func (o *IncidentIntegrationMetadataResponse) GetIncludedOk() (*[]User, bool)`

GetIncludedOk returns a tuple with the Included field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIncluded

`func (o *IncidentIntegrationMetadataResponse) SetIncluded(v []User)`

SetIncluded sets Included field to given value.

### HasIncluded

`func (o *IncidentIntegrationMetadataResponse) HasIncluded() bool`

HasIncluded returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


