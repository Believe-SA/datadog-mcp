# SecurityMonitoringSchedulingOptions

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Rrule** | Pointer to **string** | Schedule for the rule queries, written in RRULE syntax. See [RFC](https://icalendar.org/iCalendar-RFC-5545/3-8-5-3-recurrence-rule.html) for syntax reference. | [optional] 
**Start** | Pointer to **string** | Start date for the schedule, in ISO 8601 format without timezone. | [optional] 
**Timezone** | Pointer to **string** | Time zone of the start date, in the [tz database](https://en.wikipedia.org/wiki/List_of_tz_database_time_zones) format. | [optional] 

## Methods

### NewSecurityMonitoringSchedulingOptions

`func NewSecurityMonitoringSchedulingOptions() *SecurityMonitoringSchedulingOptions`

NewSecurityMonitoringSchedulingOptions instantiates a new SecurityMonitoringSchedulingOptions object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSecurityMonitoringSchedulingOptionsWithDefaults

`func NewSecurityMonitoringSchedulingOptionsWithDefaults() *SecurityMonitoringSchedulingOptions`

NewSecurityMonitoringSchedulingOptionsWithDefaults instantiates a new SecurityMonitoringSchedulingOptions object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetRrule

`func (o *SecurityMonitoringSchedulingOptions) GetRrule() string`

GetRrule returns the Rrule field if non-nil, zero value otherwise.

### GetRruleOk

`func (o *SecurityMonitoringSchedulingOptions) GetRruleOk() (*string, bool)`

GetRruleOk returns a tuple with the Rrule field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRrule

`func (o *SecurityMonitoringSchedulingOptions) SetRrule(v string)`

SetRrule sets Rrule field to given value.

### HasRrule

`func (o *SecurityMonitoringSchedulingOptions) HasRrule() bool`

HasRrule returns a boolean if a field has been set.

### GetStart

`func (o *SecurityMonitoringSchedulingOptions) GetStart() string`

GetStart returns the Start field if non-nil, zero value otherwise.

### GetStartOk

`func (o *SecurityMonitoringSchedulingOptions) GetStartOk() (*string, bool)`

GetStartOk returns a tuple with the Start field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStart

`func (o *SecurityMonitoringSchedulingOptions) SetStart(v string)`

SetStart sets Start field to given value.

### HasStart

`func (o *SecurityMonitoringSchedulingOptions) HasStart() bool`

HasStart returns a boolean if a field has been set.

### GetTimezone

`func (o *SecurityMonitoringSchedulingOptions) GetTimezone() string`

GetTimezone returns the Timezone field if non-nil, zero value otherwise.

### GetTimezoneOk

`func (o *SecurityMonitoringSchedulingOptions) GetTimezoneOk() (*string, bool)`

GetTimezoneOk returns a tuple with the Timezone field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimezone

`func (o *SecurityMonitoringSchedulingOptions) SetTimezone(v string)`

SetTimezone sets Timezone field to given value.

### HasTimezone

`func (o *SecurityMonitoringSchedulingOptions) HasTimezone() bool`

HasTimezone returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


