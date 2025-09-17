# DowntimeScheduleRecurrenceResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Duration** | Pointer to **string** | The length of the downtime. Must begin with an integer and end with one of &#39;m&#39;, &#39;h&#39;, d&#39;, or &#39;w&#39;. | [optional] 
**Rrule** | Pointer to **string** | The &#x60;RRULE&#x60; standard for defining recurring events. For example, to have a recurring event on the first day of each month, set the type to &#x60;rrule&#x60; and set the &#x60;FREQ&#x60; to &#x60;MONTHLY&#x60; and &#x60;BYMONTHDAY&#x60; to &#x60;1&#x60;. Most common &#x60;rrule&#x60; options from the [iCalendar Spec](https://tools.ietf.org/html/rfc5545) are supported.  **Note**: Attributes specifying the duration in &#x60;RRULE&#x60; are not supported (for example, &#x60;DTSTART&#x60;, &#x60;DTEND&#x60;, &#x60;DURATION&#x60;). More examples available in this [downtime guide](https://docs.datadoghq.com/monitors/guide/suppress-alert-with-downtimes/?tab&#x3D;api). | [optional] 
**Start** | Pointer to **string** | ISO-8601 Datetime to start the downtime. Must not include a UTC offset. If not provided, the downtime starts the moment it is created. | [optional] 

## Methods

### NewDowntimeScheduleRecurrenceResponse

`func NewDowntimeScheduleRecurrenceResponse() *DowntimeScheduleRecurrenceResponse`

NewDowntimeScheduleRecurrenceResponse instantiates a new DowntimeScheduleRecurrenceResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDowntimeScheduleRecurrenceResponseWithDefaults

`func NewDowntimeScheduleRecurrenceResponseWithDefaults() *DowntimeScheduleRecurrenceResponse`

NewDowntimeScheduleRecurrenceResponseWithDefaults instantiates a new DowntimeScheduleRecurrenceResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDuration

`func (o *DowntimeScheduleRecurrenceResponse) GetDuration() string`

GetDuration returns the Duration field if non-nil, zero value otherwise.

### GetDurationOk

`func (o *DowntimeScheduleRecurrenceResponse) GetDurationOk() (*string, bool)`

GetDurationOk returns a tuple with the Duration field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDuration

`func (o *DowntimeScheduleRecurrenceResponse) SetDuration(v string)`

SetDuration sets Duration field to given value.

### HasDuration

`func (o *DowntimeScheduleRecurrenceResponse) HasDuration() bool`

HasDuration returns a boolean if a field has been set.

### GetRrule

`func (o *DowntimeScheduleRecurrenceResponse) GetRrule() string`

GetRrule returns the Rrule field if non-nil, zero value otherwise.

### GetRruleOk

`func (o *DowntimeScheduleRecurrenceResponse) GetRruleOk() (*string, bool)`

GetRruleOk returns a tuple with the Rrule field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRrule

`func (o *DowntimeScheduleRecurrenceResponse) SetRrule(v string)`

SetRrule sets Rrule field to given value.

### HasRrule

`func (o *DowntimeScheduleRecurrenceResponse) HasRrule() bool`

HasRrule returns a boolean if a field has been set.

### GetStart

`func (o *DowntimeScheduleRecurrenceResponse) GetStart() string`

GetStart returns the Start field if non-nil, zero value otherwise.

### GetStartOk

`func (o *DowntimeScheduleRecurrenceResponse) GetStartOk() (*string, bool)`

GetStartOk returns a tuple with the Start field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStart

`func (o *DowntimeScheduleRecurrenceResponse) SetStart(v string)`

SetStart sets Start field to given value.

### HasStart

`func (o *DowntimeScheduleRecurrenceResponse) HasStart() bool`

HasStart returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


