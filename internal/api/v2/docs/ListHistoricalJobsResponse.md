# ListHistoricalJobsResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | Pointer to [**[]HistoricalJobResponseData**](HistoricalJobResponseData.md) | Array containing the list of historical jobs. | [optional] 
**Meta** | Pointer to [**HistoricalJobListMeta**](HistoricalJobListMeta.md) |  | [optional] 

## Methods

### NewListHistoricalJobsResponse

`func NewListHistoricalJobsResponse() *ListHistoricalJobsResponse`

NewListHistoricalJobsResponse instantiates a new ListHistoricalJobsResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewListHistoricalJobsResponseWithDefaults

`func NewListHistoricalJobsResponseWithDefaults() *ListHistoricalJobsResponse`

NewListHistoricalJobsResponseWithDefaults instantiates a new ListHistoricalJobsResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *ListHistoricalJobsResponse) GetData() []HistoricalJobResponseData`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *ListHistoricalJobsResponse) GetDataOk() (*[]HistoricalJobResponseData, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *ListHistoricalJobsResponse) SetData(v []HistoricalJobResponseData)`

SetData sets Data field to given value.

### HasData

`func (o *ListHistoricalJobsResponse) HasData() bool`

HasData returns a boolean if a field has been set.

### GetMeta

`func (o *ListHistoricalJobsResponse) GetMeta() HistoricalJobListMeta`

GetMeta returns the Meta field if non-nil, zero value otherwise.

### GetMetaOk

`func (o *ListHistoricalJobsResponse) GetMetaOk() (*HistoricalJobListMeta, bool)`

GetMetaOk returns a tuple with the Meta field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMeta

`func (o *ListHistoricalJobsResponse) SetMeta(v HistoricalJobListMeta)`

SetMeta sets Meta field to given value.

### HasMeta

`func (o *ListHistoricalJobsResponse) HasMeta() bool`

HasMeta returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


