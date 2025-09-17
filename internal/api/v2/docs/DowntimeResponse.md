# DowntimeResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | Pointer to [**DowntimeResponseData**](DowntimeResponseData.md) |  | [optional] 
**Included** | Pointer to [**[]DowntimeResponseIncludedItem**](DowntimeResponseIncludedItem.md) | Array of objects related to the downtime that the user requested. | [optional] 

## Methods

### NewDowntimeResponse

`func NewDowntimeResponse() *DowntimeResponse`

NewDowntimeResponse instantiates a new DowntimeResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDowntimeResponseWithDefaults

`func NewDowntimeResponseWithDefaults() *DowntimeResponse`

NewDowntimeResponseWithDefaults instantiates a new DowntimeResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *DowntimeResponse) GetData() DowntimeResponseData`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *DowntimeResponse) GetDataOk() (*DowntimeResponseData, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *DowntimeResponse) SetData(v DowntimeResponseData)`

SetData sets Data field to given value.

### HasData

`func (o *DowntimeResponse) HasData() bool`

HasData returns a boolean if a field has been set.

### GetIncluded

`func (o *DowntimeResponse) GetIncluded() []DowntimeResponseIncludedItem`

GetIncluded returns the Included field if non-nil, zero value otherwise.

### GetIncludedOk

`func (o *DowntimeResponse) GetIncludedOk() (*[]DowntimeResponseIncludedItem, bool)`

GetIncludedOk returns a tuple with the Included field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIncluded

`func (o *DowntimeResponse) SetIncluded(v []DowntimeResponseIncludedItem)`

SetIncluded sets Included field to given value.

### HasIncluded

`func (o *DowntimeResponse) HasIncluded() bool`

HasIncluded returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


