# IncidentSearchResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | [**IncidentSearchResponseData**](IncidentSearchResponseData.md) |  | 
**Included** | Pointer to [**[]IncidentResponseIncludedItem**](IncidentResponseIncludedItem.md) | Included related resources that the user requested. | [optional] [readonly] 
**Meta** | Pointer to [**IncidentSearchResponseMeta**](IncidentSearchResponseMeta.md) |  | [optional] 

## Methods

### NewIncidentSearchResponse

`func NewIncidentSearchResponse(data IncidentSearchResponseData, ) *IncidentSearchResponse`

NewIncidentSearchResponse instantiates a new IncidentSearchResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewIncidentSearchResponseWithDefaults

`func NewIncidentSearchResponseWithDefaults() *IncidentSearchResponse`

NewIncidentSearchResponseWithDefaults instantiates a new IncidentSearchResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *IncidentSearchResponse) GetData() IncidentSearchResponseData`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *IncidentSearchResponse) GetDataOk() (*IncidentSearchResponseData, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *IncidentSearchResponse) SetData(v IncidentSearchResponseData)`

SetData sets Data field to given value.


### GetIncluded

`func (o *IncidentSearchResponse) GetIncluded() []IncidentResponseIncludedItem`

GetIncluded returns the Included field if non-nil, zero value otherwise.

### GetIncludedOk

`func (o *IncidentSearchResponse) GetIncludedOk() (*[]IncidentResponseIncludedItem, bool)`

GetIncludedOk returns a tuple with the Included field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIncluded

`func (o *IncidentSearchResponse) SetIncluded(v []IncidentResponseIncludedItem)`

SetIncluded sets Included field to given value.

### HasIncluded

`func (o *IncidentSearchResponse) HasIncluded() bool`

HasIncluded returns a boolean if a field has been set.

### GetMeta

`func (o *IncidentSearchResponse) GetMeta() IncidentSearchResponseMeta`

GetMeta returns the Meta field if non-nil, zero value otherwise.

### GetMetaOk

`func (o *IncidentSearchResponse) GetMetaOk() (*IncidentSearchResponseMeta, bool)`

GetMetaOk returns a tuple with the Meta field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMeta

`func (o *IncidentSearchResponse) SetMeta(v IncidentSearchResponseMeta)`

SetMeta sets Meta field to given value.

### HasMeta

`func (o *IncidentSearchResponse) HasMeta() bool`

HasMeta returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


