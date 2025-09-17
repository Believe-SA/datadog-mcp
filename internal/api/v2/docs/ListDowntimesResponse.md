# ListDowntimesResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | Pointer to [**[]DowntimeResponseData**](DowntimeResponseData.md) | An array of downtimes. | [optional] 
**Included** | Pointer to [**[]DowntimeResponseIncludedItem**](DowntimeResponseIncludedItem.md) | Array of objects related to the downtimes. | [optional] 
**Meta** | Pointer to [**DowntimeMeta**](DowntimeMeta.md) |  | [optional] 

## Methods

### NewListDowntimesResponse

`func NewListDowntimesResponse() *ListDowntimesResponse`

NewListDowntimesResponse instantiates a new ListDowntimesResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewListDowntimesResponseWithDefaults

`func NewListDowntimesResponseWithDefaults() *ListDowntimesResponse`

NewListDowntimesResponseWithDefaults instantiates a new ListDowntimesResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *ListDowntimesResponse) GetData() []DowntimeResponseData`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *ListDowntimesResponse) GetDataOk() (*[]DowntimeResponseData, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *ListDowntimesResponse) SetData(v []DowntimeResponseData)`

SetData sets Data field to given value.

### HasData

`func (o *ListDowntimesResponse) HasData() bool`

HasData returns a boolean if a field has been set.

### GetIncluded

`func (o *ListDowntimesResponse) GetIncluded() []DowntimeResponseIncludedItem`

GetIncluded returns the Included field if non-nil, zero value otherwise.

### GetIncludedOk

`func (o *ListDowntimesResponse) GetIncludedOk() (*[]DowntimeResponseIncludedItem, bool)`

GetIncludedOk returns a tuple with the Included field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIncluded

`func (o *ListDowntimesResponse) SetIncluded(v []DowntimeResponseIncludedItem)`

SetIncluded sets Included field to given value.

### HasIncluded

`func (o *ListDowntimesResponse) HasIncluded() bool`

HasIncluded returns a boolean if a field has been set.

### GetMeta

`func (o *ListDowntimesResponse) GetMeta() DowntimeMeta`

GetMeta returns the Meta field if non-nil, zero value otherwise.

### GetMetaOk

`func (o *ListDowntimesResponse) GetMetaOk() (*DowntimeMeta, bool)`

GetMetaOk returns a tuple with the Meta field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMeta

`func (o *ListDowntimesResponse) SetMeta(v DowntimeMeta)`

SetMeta sets Meta field to given value.

### HasMeta

`func (o *ListDowntimesResponse) HasMeta() bool`

HasMeta returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


