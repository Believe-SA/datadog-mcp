# MonitorDowntimeMatchResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | Pointer to [**[]MonitorDowntimeMatchResponseData**](MonitorDowntimeMatchResponseData.md) | An array of downtime matches. | [optional] 
**Meta** | Pointer to [**DowntimeMeta**](DowntimeMeta.md) |  | [optional] 

## Methods

### NewMonitorDowntimeMatchResponse

`func NewMonitorDowntimeMatchResponse() *MonitorDowntimeMatchResponse`

NewMonitorDowntimeMatchResponse instantiates a new MonitorDowntimeMatchResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMonitorDowntimeMatchResponseWithDefaults

`func NewMonitorDowntimeMatchResponseWithDefaults() *MonitorDowntimeMatchResponse`

NewMonitorDowntimeMatchResponseWithDefaults instantiates a new MonitorDowntimeMatchResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *MonitorDowntimeMatchResponse) GetData() []MonitorDowntimeMatchResponseData`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *MonitorDowntimeMatchResponse) GetDataOk() (*[]MonitorDowntimeMatchResponseData, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *MonitorDowntimeMatchResponse) SetData(v []MonitorDowntimeMatchResponseData)`

SetData sets Data field to given value.

### HasData

`func (o *MonitorDowntimeMatchResponse) HasData() bool`

HasData returns a boolean if a field has been set.

### GetMeta

`func (o *MonitorDowntimeMatchResponse) GetMeta() DowntimeMeta`

GetMeta returns the Meta field if non-nil, zero value otherwise.

### GetMetaOk

`func (o *MonitorDowntimeMatchResponse) GetMetaOk() (*DowntimeMeta, bool)`

GetMetaOk returns a tuple with the Meta field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMeta

`func (o *MonitorDowntimeMatchResponse) SetMeta(v DowntimeMeta)`

SetMeta sets Meta field to given value.

### HasMeta

`func (o *MonitorDowntimeMatchResponse) HasMeta() bool`

HasMeta returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


