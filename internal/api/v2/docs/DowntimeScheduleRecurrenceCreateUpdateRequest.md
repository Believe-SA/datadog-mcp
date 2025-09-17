# DowntimeScheduleRecurrenceCreateUpdateRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Duration** | **string** | The length of the downtime. Must begin with an integer and end with one of &#39;m&#39;, &#39;h&#39;, d&#39;, or &#39;w&#39;. | 
**Rrule** | **string** | The &#x60;RRULE&#x60; standard for defining recurring events. For example, to have a recurring event on the first day of each month, set the type to &#x60;rrule&#x60; and set the &#x60;FREQ&#x60; to &#x60;MONTHLY&#x60; and &#x60;BYMONTHDAY&#x60; to &#x60;1&#x60;. Most common &#x60;rrule&#x60; options from the [iCalendar Spec](https://tools.ietf.org/html/rfc5545) are supported.  **Note**: Attributes specifying the duration in &#x60;RRULE&#x60; are not supported (for example, &#x60;DTSTART&#x60;, &#x60;DTEND&#x60;, &#x60;DURATION&#x60;). More examples available in this [downtime guide](https://docs.datadoghq.com/monitors/guide/suppress-alert-with-downtimes/?tab&#x3D;api). | 
**Start** | Pointer to **NullableString** | ISO-8601 Datetime to start the downtime. Must not include a UTC offset. If not provided, the downtime starts the moment it is created. | [optional] 

## Methods

### NewDowntimeScheduleRecurrenceCreateUpdateRequest

`func NewDowntimeScheduleRecurrenceCreateUpdateRequest(duration string, rrule string, ) *DowntimeScheduleRecurrenceCreateUpdateRequest`

NewDowntimeScheduleRecurrenceCreateUpdateRequest instantiates a new DowntimeScheduleRecurrenceCreateUpdateRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDowntimeScheduleRecurrenceCreateUpdateRequestWithDefaults

`func NewDowntimeScheduleRecurrenceCreateUpdateRequestWithDefaults() *DowntimeScheduleRecurrenceCreateUpdateRequest`

NewDowntimeScheduleRecurrenceCreateUpdateRequestWithDefaults instantiates a new DowntimeScheduleRecurrenceCreateUpdateRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDuration

`func (o *DowntimeScheduleRecurrenceCreateUpdateRequest) GetDuration() string`

GetDuration returns the Duration field if non-nil, zero value otherwise.

### GetDurationOk

`func (o *DowntimeScheduleRecurrenceCreateUpdateRequest) GetDurationOk() (*string, bool)`

GetDurationOk returns a tuple with the Duration field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDuration

`func (o *DowntimeScheduleRecurrenceCreateUpdateRequest) SetDuration(v string)`

SetDuration sets Duration field to given value.


### GetRrule

`func (o *DowntimeScheduleRecurrenceCreateUpdateRequest) GetRrule() string`

GetRrule returns the Rrule field if non-nil, zero value otherwise.

### GetRruleOk

`func (o *DowntimeScheduleRecurrenceCreateUpdateRequest) GetRruleOk() (*string, bool)`

GetRruleOk returns a tuple with the Rrule field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRrule

`func (o *DowntimeScheduleRecurrenceCreateUpdateRequest) SetRrule(v string)`

SetRrule sets Rrule field to given value.


### GetStart

`func (o *DowntimeScheduleRecurrenceCreateUpdateRequest) GetStart() string`

GetStart returns the Start field if non-nil, zero value otherwise.

### GetStartOk

`func (o *DowntimeScheduleRecurrenceCreateUpdateRequest) GetStartOk() (*string, bool)`

GetStartOk returns a tuple with the Start field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStart

`func (o *DowntimeScheduleRecurrenceCreateUpdateRequest) SetStart(v string)`

SetStart sets Start field to given value.

### HasStart

`func (o *DowntimeScheduleRecurrenceCreateUpdateRequest) HasStart() bool`

HasStart returns a boolean if a field has been set.

### SetStartNil

`func (o *DowntimeScheduleRecurrenceCreateUpdateRequest) SetStartNil(b bool)`

 SetStartNil sets the value for Start to be an explicit nil

### UnsetStart
`func (o *DowntimeScheduleRecurrenceCreateUpdateRequest) UnsetStart()`

UnsetStart ensures that no value is present for Start, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


