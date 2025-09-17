# HourlyUsage

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**HourlyUsageAttributes**](HourlyUsageAttributes.md) |  | [optional] 
**Id** | Pointer to **string** | Unique ID of the response. | [optional] 
**Type** | Pointer to [**UsageTimeSeriesType**](UsageTimeSeriesType.md) |  | [optional] [default to USAGE_TIMESERIES]

## Methods

### NewHourlyUsage

`func NewHourlyUsage() *HourlyUsage`

NewHourlyUsage instantiates a new HourlyUsage object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHourlyUsageWithDefaults

`func NewHourlyUsageWithDefaults() *HourlyUsage`

NewHourlyUsageWithDefaults instantiates a new HourlyUsage object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *HourlyUsage) GetAttributes() HourlyUsageAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *HourlyUsage) GetAttributesOk() (*HourlyUsageAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *HourlyUsage) SetAttributes(v HourlyUsageAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *HourlyUsage) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *HourlyUsage) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *HourlyUsage) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *HourlyUsage) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *HourlyUsage) HasId() bool`

HasId returns a boolean if a field has been set.

### GetType

`func (o *HourlyUsage) GetType() UsageTimeSeriesType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *HourlyUsage) GetTypeOk() (*UsageTimeSeriesType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *HourlyUsage) SetType(v UsageTimeSeriesType)`

SetType sets Type field to given value.

### HasType

`func (o *HourlyUsage) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


