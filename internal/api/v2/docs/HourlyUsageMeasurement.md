# HourlyUsageMeasurement

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**UsageType** | Pointer to **string** | Type of usage. | [optional] 
**Value** | Pointer to **NullableInt64** | Contains the number measured for the given usage_type during the hour. | [optional] 

## Methods

### NewHourlyUsageMeasurement

`func NewHourlyUsageMeasurement() *HourlyUsageMeasurement`

NewHourlyUsageMeasurement instantiates a new HourlyUsageMeasurement object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHourlyUsageMeasurementWithDefaults

`func NewHourlyUsageMeasurementWithDefaults() *HourlyUsageMeasurement`

NewHourlyUsageMeasurementWithDefaults instantiates a new HourlyUsageMeasurement object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetUsageType

`func (o *HourlyUsageMeasurement) GetUsageType() string`

GetUsageType returns the UsageType field if non-nil, zero value otherwise.

### GetUsageTypeOk

`func (o *HourlyUsageMeasurement) GetUsageTypeOk() (*string, bool)`

GetUsageTypeOk returns a tuple with the UsageType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsageType

`func (o *HourlyUsageMeasurement) SetUsageType(v string)`

SetUsageType sets UsageType field to given value.

### HasUsageType

`func (o *HourlyUsageMeasurement) HasUsageType() bool`

HasUsageType returns a boolean if a field has been set.

### GetValue

`func (o *HourlyUsageMeasurement) GetValue() int64`

GetValue returns the Value field if non-nil, zero value otherwise.

### GetValueOk

`func (o *HourlyUsageMeasurement) GetValueOk() (*int64, bool)`

GetValueOk returns a tuple with the Value field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValue

`func (o *HourlyUsageMeasurement) SetValue(v int64)`

SetValue sets Value field to given value.

### HasValue

`func (o *HourlyUsageMeasurement) HasValue() bool`

HasValue returns a boolean if a field has been set.

### SetValueNil

`func (o *HourlyUsageMeasurement) SetValueNil(b bool)`

 SetValueNil sets the value for Value to be an explicit nil

### UnsetValue
`func (o *HourlyUsageMeasurement) UnsetValue()`

UnsetValue ensures that no value is present for Value, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


