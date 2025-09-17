# HourlyUsageResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | Pointer to [**[]HourlyUsage**](HourlyUsage.md) | Response containing hourly usage. | [optional] 
**Meta** | Pointer to [**HourlyUsageMetadata**](HourlyUsageMetadata.md) |  | [optional] 

## Methods

### NewHourlyUsageResponse

`func NewHourlyUsageResponse() *HourlyUsageResponse`

NewHourlyUsageResponse instantiates a new HourlyUsageResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHourlyUsageResponseWithDefaults

`func NewHourlyUsageResponseWithDefaults() *HourlyUsageResponse`

NewHourlyUsageResponseWithDefaults instantiates a new HourlyUsageResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *HourlyUsageResponse) GetData() []HourlyUsage`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *HourlyUsageResponse) GetDataOk() (*[]HourlyUsage, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *HourlyUsageResponse) SetData(v []HourlyUsage)`

SetData sets Data field to given value.

### HasData

`func (o *HourlyUsageResponse) HasData() bool`

HasData returns a boolean if a field has been set.

### GetMeta

`func (o *HourlyUsageResponse) GetMeta() HourlyUsageMetadata`

GetMeta returns the Meta field if non-nil, zero value otherwise.

### GetMetaOk

`func (o *HourlyUsageResponse) GetMetaOk() (*HourlyUsageMetadata, bool)`

GetMetaOk returns a tuple with the Meta field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMeta

`func (o *HourlyUsageResponse) SetMeta(v HourlyUsageMetadata)`

SetMeta sets Meta field to given value.

### HasMeta

`func (o *HourlyUsageResponse) HasMeta() bool`

HasMeta returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


