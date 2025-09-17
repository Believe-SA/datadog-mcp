# SloReportCreateRequestAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**FromTs** | **int64** | The &#x60;from&#x60; timestamp for the report in epoch seconds. | 
**Interval** | Pointer to [**SLOReportInterval**](SLOReportInterval.md) |  | [optional] 
**Query** | **string** | The query string used to filter SLO results. Some examples of queries include &#x60;service:&lt;service-name&gt;&#x60; and &#x60;slo-name&#x60;. | 
**Timezone** | Pointer to **string** | The timezone used to determine the start and end of each interval. For example, weekly intervals start at 12am on Sunday in the specified timezone. | [optional] 
**ToTs** | **int64** | The &#x60;to&#x60; timestamp for the report in epoch seconds. | 

## Methods

### NewSloReportCreateRequestAttributes

`func NewSloReportCreateRequestAttributes(fromTs int64, query string, toTs int64, ) *SloReportCreateRequestAttributes`

NewSloReportCreateRequestAttributes instantiates a new SloReportCreateRequestAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSloReportCreateRequestAttributesWithDefaults

`func NewSloReportCreateRequestAttributesWithDefaults() *SloReportCreateRequestAttributes`

NewSloReportCreateRequestAttributesWithDefaults instantiates a new SloReportCreateRequestAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetFromTs

`func (o *SloReportCreateRequestAttributes) GetFromTs() int64`

GetFromTs returns the FromTs field if non-nil, zero value otherwise.

### GetFromTsOk

`func (o *SloReportCreateRequestAttributes) GetFromTsOk() (*int64, bool)`

GetFromTsOk returns a tuple with the FromTs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFromTs

`func (o *SloReportCreateRequestAttributes) SetFromTs(v int64)`

SetFromTs sets FromTs field to given value.


### GetInterval

`func (o *SloReportCreateRequestAttributes) GetInterval() SLOReportInterval`

GetInterval returns the Interval field if non-nil, zero value otherwise.

### GetIntervalOk

`func (o *SloReportCreateRequestAttributes) GetIntervalOk() (*SLOReportInterval, bool)`

GetIntervalOk returns a tuple with the Interval field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInterval

`func (o *SloReportCreateRequestAttributes) SetInterval(v SLOReportInterval)`

SetInterval sets Interval field to given value.

### HasInterval

`func (o *SloReportCreateRequestAttributes) HasInterval() bool`

HasInterval returns a boolean if a field has been set.

### GetQuery

`func (o *SloReportCreateRequestAttributes) GetQuery() string`

GetQuery returns the Query field if non-nil, zero value otherwise.

### GetQueryOk

`func (o *SloReportCreateRequestAttributes) GetQueryOk() (*string, bool)`

GetQueryOk returns a tuple with the Query field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQuery

`func (o *SloReportCreateRequestAttributes) SetQuery(v string)`

SetQuery sets Query field to given value.


### GetTimezone

`func (o *SloReportCreateRequestAttributes) GetTimezone() string`

GetTimezone returns the Timezone field if non-nil, zero value otherwise.

### GetTimezoneOk

`func (o *SloReportCreateRequestAttributes) GetTimezoneOk() (*string, bool)`

GetTimezoneOk returns a tuple with the Timezone field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimezone

`func (o *SloReportCreateRequestAttributes) SetTimezone(v string)`

SetTimezone sets Timezone field to given value.

### HasTimezone

`func (o *SloReportCreateRequestAttributes) HasTimezone() bool`

HasTimezone returns a boolean if a field has been set.

### GetToTs

`func (o *SloReportCreateRequestAttributes) GetToTs() int64`

GetToTs returns the ToTs field if non-nil, zero value otherwise.

### GetToTsOk

`func (o *SloReportCreateRequestAttributes) GetToTsOk() (*int64, bool)`

GetToTsOk returns a tuple with the ToTs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetToTs

`func (o *SloReportCreateRequestAttributes) SetToTs(v int64)`

SetToTs sets ToTs field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


