# EventAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AggregationKey** | Pointer to **string** | Aggregation key of the event. | [optional] 
**DateHappened** | Pointer to **int64** | POSIX timestamp of the event. Must be sent as an integer (no quotation marks). Limited to events no older than 18 hours. | [optional] 
**DeviceName** | Pointer to **string** | A device name. | [optional] 
**Duration** | Pointer to **int64** | The duration between the triggering of the event and its recovery in nanoseconds. | [optional] 
**EventObject** | Pointer to **string** | The event title. | [optional] 
**Evt** | Pointer to [**Event**](Event.md) |  | [optional] 
**Hostname** | Pointer to **string** | Host name to associate with the event. Any tags associated with the host are also applied to this event. | [optional] 
**Monitor** | Pointer to [**NullableMonitorType**](MonitorType.md) |  | [optional] 
**MonitorGroups** | Pointer to **[]string** | List of groups referred to in the event. | [optional] 
**MonitorId** | Pointer to **NullableInt64** | ID of the monitor that triggered the event. When an event isn&#39;t related to a monitor, this field is empty. | [optional] 
**Priority** | Pointer to [**NullableEventPriority**](EventPriority.md) |  | [optional] 
**RelatedEventId** | Pointer to **int64** | Related event ID. | [optional] 
**Service** | Pointer to **string** | Service that triggered the event. | [optional] 
**SourceTypeName** | Pointer to **string** | The type of event being posted. For example, &#x60;nagios&#x60;, &#x60;hudson&#x60;, &#x60;jenkins&#x60;, &#x60;my_apps&#x60;, &#x60;chef&#x60;, &#x60;puppet&#x60;, &#x60;git&#x60; or &#x60;bitbucket&#x60;. The list of standard source attribute values is [available here](https://docs.datadoghq.com/integrations/faq/list-of-api-source-attribute-value). | [optional] 
**Sourcecategory** | Pointer to **string** | Identifier for the source of the event, such as a monitor alert, an externally-submitted event, or an integration. | [optional] 
**Status** | Pointer to [**EventStatusType**](EventStatusType.md) |  | [optional] 
**Tags** | Pointer to **[]string** | A list of tags to apply to the event. | [optional] 
**Timestamp** | Pointer to **int64** | POSIX timestamp of your event in milliseconds. | [optional] 
**Title** | Pointer to **string** | The event title. | [optional] 

## Methods

### NewEventAttributes

`func NewEventAttributes() *EventAttributes`

NewEventAttributes instantiates a new EventAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEventAttributesWithDefaults

`func NewEventAttributesWithDefaults() *EventAttributes`

NewEventAttributesWithDefaults instantiates a new EventAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAggregationKey

`func (o *EventAttributes) GetAggregationKey() string`

GetAggregationKey returns the AggregationKey field if non-nil, zero value otherwise.

### GetAggregationKeyOk

`func (o *EventAttributes) GetAggregationKeyOk() (*string, bool)`

GetAggregationKeyOk returns a tuple with the AggregationKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAggregationKey

`func (o *EventAttributes) SetAggregationKey(v string)`

SetAggregationKey sets AggregationKey field to given value.

### HasAggregationKey

`func (o *EventAttributes) HasAggregationKey() bool`

HasAggregationKey returns a boolean if a field has been set.

### GetDateHappened

`func (o *EventAttributes) GetDateHappened() int64`

GetDateHappened returns the DateHappened field if non-nil, zero value otherwise.

### GetDateHappenedOk

`func (o *EventAttributes) GetDateHappenedOk() (*int64, bool)`

GetDateHappenedOk returns a tuple with the DateHappened field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDateHappened

`func (o *EventAttributes) SetDateHappened(v int64)`

SetDateHappened sets DateHappened field to given value.

### HasDateHappened

`func (o *EventAttributes) HasDateHappened() bool`

HasDateHappened returns a boolean if a field has been set.

### GetDeviceName

`func (o *EventAttributes) GetDeviceName() string`

GetDeviceName returns the DeviceName field if non-nil, zero value otherwise.

### GetDeviceNameOk

`func (o *EventAttributes) GetDeviceNameOk() (*string, bool)`

GetDeviceNameOk returns a tuple with the DeviceName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDeviceName

`func (o *EventAttributes) SetDeviceName(v string)`

SetDeviceName sets DeviceName field to given value.

### HasDeviceName

`func (o *EventAttributes) HasDeviceName() bool`

HasDeviceName returns a boolean if a field has been set.

### GetDuration

`func (o *EventAttributes) GetDuration() int64`

GetDuration returns the Duration field if non-nil, zero value otherwise.

### GetDurationOk

`func (o *EventAttributes) GetDurationOk() (*int64, bool)`

GetDurationOk returns a tuple with the Duration field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDuration

`func (o *EventAttributes) SetDuration(v int64)`

SetDuration sets Duration field to given value.

### HasDuration

`func (o *EventAttributes) HasDuration() bool`

HasDuration returns a boolean if a field has been set.

### GetEventObject

`func (o *EventAttributes) GetEventObject() string`

GetEventObject returns the EventObject field if non-nil, zero value otherwise.

### GetEventObjectOk

`func (o *EventAttributes) GetEventObjectOk() (*string, bool)`

GetEventObjectOk returns a tuple with the EventObject field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEventObject

`func (o *EventAttributes) SetEventObject(v string)`

SetEventObject sets EventObject field to given value.

### HasEventObject

`func (o *EventAttributes) HasEventObject() bool`

HasEventObject returns a boolean if a field has been set.

### GetEvt

`func (o *EventAttributes) GetEvt() Event`

GetEvt returns the Evt field if non-nil, zero value otherwise.

### GetEvtOk

`func (o *EventAttributes) GetEvtOk() (*Event, bool)`

GetEvtOk returns a tuple with the Evt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEvt

`func (o *EventAttributes) SetEvt(v Event)`

SetEvt sets Evt field to given value.

### HasEvt

`func (o *EventAttributes) HasEvt() bool`

HasEvt returns a boolean if a field has been set.

### GetHostname

`func (o *EventAttributes) GetHostname() string`

GetHostname returns the Hostname field if non-nil, zero value otherwise.

### GetHostnameOk

`func (o *EventAttributes) GetHostnameOk() (*string, bool)`

GetHostnameOk returns a tuple with the Hostname field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHostname

`func (o *EventAttributes) SetHostname(v string)`

SetHostname sets Hostname field to given value.

### HasHostname

`func (o *EventAttributes) HasHostname() bool`

HasHostname returns a boolean if a field has been set.

### GetMonitor

`func (o *EventAttributes) GetMonitor() MonitorType`

GetMonitor returns the Monitor field if non-nil, zero value otherwise.

### GetMonitorOk

`func (o *EventAttributes) GetMonitorOk() (*MonitorType, bool)`

GetMonitorOk returns a tuple with the Monitor field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMonitor

`func (o *EventAttributes) SetMonitor(v MonitorType)`

SetMonitor sets Monitor field to given value.

### HasMonitor

`func (o *EventAttributes) HasMonitor() bool`

HasMonitor returns a boolean if a field has been set.

### SetMonitorNil

`func (o *EventAttributes) SetMonitorNil(b bool)`

 SetMonitorNil sets the value for Monitor to be an explicit nil

### UnsetMonitor
`func (o *EventAttributes) UnsetMonitor()`

UnsetMonitor ensures that no value is present for Monitor, not even an explicit nil
### GetMonitorGroups

`func (o *EventAttributes) GetMonitorGroups() []string`

GetMonitorGroups returns the MonitorGroups field if non-nil, zero value otherwise.

### GetMonitorGroupsOk

`func (o *EventAttributes) GetMonitorGroupsOk() (*[]string, bool)`

GetMonitorGroupsOk returns a tuple with the MonitorGroups field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMonitorGroups

`func (o *EventAttributes) SetMonitorGroups(v []string)`

SetMonitorGroups sets MonitorGroups field to given value.

### HasMonitorGroups

`func (o *EventAttributes) HasMonitorGroups() bool`

HasMonitorGroups returns a boolean if a field has been set.

### SetMonitorGroupsNil

`func (o *EventAttributes) SetMonitorGroupsNil(b bool)`

 SetMonitorGroupsNil sets the value for MonitorGroups to be an explicit nil

### UnsetMonitorGroups
`func (o *EventAttributes) UnsetMonitorGroups()`

UnsetMonitorGroups ensures that no value is present for MonitorGroups, not even an explicit nil
### GetMonitorId

`func (o *EventAttributes) GetMonitorId() int64`

GetMonitorId returns the MonitorId field if non-nil, zero value otherwise.

### GetMonitorIdOk

`func (o *EventAttributes) GetMonitorIdOk() (*int64, bool)`

GetMonitorIdOk returns a tuple with the MonitorId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMonitorId

`func (o *EventAttributes) SetMonitorId(v int64)`

SetMonitorId sets MonitorId field to given value.

### HasMonitorId

`func (o *EventAttributes) HasMonitorId() bool`

HasMonitorId returns a boolean if a field has been set.

### SetMonitorIdNil

`func (o *EventAttributes) SetMonitorIdNil(b bool)`

 SetMonitorIdNil sets the value for MonitorId to be an explicit nil

### UnsetMonitorId
`func (o *EventAttributes) UnsetMonitorId()`

UnsetMonitorId ensures that no value is present for MonitorId, not even an explicit nil
### GetPriority

`func (o *EventAttributes) GetPriority() EventPriority`

GetPriority returns the Priority field if non-nil, zero value otherwise.

### GetPriorityOk

`func (o *EventAttributes) GetPriorityOk() (*EventPriority, bool)`

GetPriorityOk returns a tuple with the Priority field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPriority

`func (o *EventAttributes) SetPriority(v EventPriority)`

SetPriority sets Priority field to given value.

### HasPriority

`func (o *EventAttributes) HasPriority() bool`

HasPriority returns a boolean if a field has been set.

### SetPriorityNil

`func (o *EventAttributes) SetPriorityNil(b bool)`

 SetPriorityNil sets the value for Priority to be an explicit nil

### UnsetPriority
`func (o *EventAttributes) UnsetPriority()`

UnsetPriority ensures that no value is present for Priority, not even an explicit nil
### GetRelatedEventId

`func (o *EventAttributes) GetRelatedEventId() int64`

GetRelatedEventId returns the RelatedEventId field if non-nil, zero value otherwise.

### GetRelatedEventIdOk

`func (o *EventAttributes) GetRelatedEventIdOk() (*int64, bool)`

GetRelatedEventIdOk returns a tuple with the RelatedEventId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRelatedEventId

`func (o *EventAttributes) SetRelatedEventId(v int64)`

SetRelatedEventId sets RelatedEventId field to given value.

### HasRelatedEventId

`func (o *EventAttributes) HasRelatedEventId() bool`

HasRelatedEventId returns a boolean if a field has been set.

### GetService

`func (o *EventAttributes) GetService() string`

GetService returns the Service field if non-nil, zero value otherwise.

### GetServiceOk

`func (o *EventAttributes) GetServiceOk() (*string, bool)`

GetServiceOk returns a tuple with the Service field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetService

`func (o *EventAttributes) SetService(v string)`

SetService sets Service field to given value.

### HasService

`func (o *EventAttributes) HasService() bool`

HasService returns a boolean if a field has been set.

### GetSourceTypeName

`func (o *EventAttributes) GetSourceTypeName() string`

GetSourceTypeName returns the SourceTypeName field if non-nil, zero value otherwise.

### GetSourceTypeNameOk

`func (o *EventAttributes) GetSourceTypeNameOk() (*string, bool)`

GetSourceTypeNameOk returns a tuple with the SourceTypeName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSourceTypeName

`func (o *EventAttributes) SetSourceTypeName(v string)`

SetSourceTypeName sets SourceTypeName field to given value.

### HasSourceTypeName

`func (o *EventAttributes) HasSourceTypeName() bool`

HasSourceTypeName returns a boolean if a field has been set.

### GetSourcecategory

`func (o *EventAttributes) GetSourcecategory() string`

GetSourcecategory returns the Sourcecategory field if non-nil, zero value otherwise.

### GetSourcecategoryOk

`func (o *EventAttributes) GetSourcecategoryOk() (*string, bool)`

GetSourcecategoryOk returns a tuple with the Sourcecategory field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSourcecategory

`func (o *EventAttributes) SetSourcecategory(v string)`

SetSourcecategory sets Sourcecategory field to given value.

### HasSourcecategory

`func (o *EventAttributes) HasSourcecategory() bool`

HasSourcecategory returns a boolean if a field has been set.

### GetStatus

`func (o *EventAttributes) GetStatus() EventStatusType`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *EventAttributes) GetStatusOk() (*EventStatusType, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *EventAttributes) SetStatus(v EventStatusType)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *EventAttributes) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetTags

`func (o *EventAttributes) GetTags() []string`

GetTags returns the Tags field if non-nil, zero value otherwise.

### GetTagsOk

`func (o *EventAttributes) GetTagsOk() (*[]string, bool)`

GetTagsOk returns a tuple with the Tags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTags

`func (o *EventAttributes) SetTags(v []string)`

SetTags sets Tags field to given value.

### HasTags

`func (o *EventAttributes) HasTags() bool`

HasTags returns a boolean if a field has been set.

### GetTimestamp

`func (o *EventAttributes) GetTimestamp() int64`

GetTimestamp returns the Timestamp field if non-nil, zero value otherwise.

### GetTimestampOk

`func (o *EventAttributes) GetTimestampOk() (*int64, bool)`

GetTimestampOk returns a tuple with the Timestamp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimestamp

`func (o *EventAttributes) SetTimestamp(v int64)`

SetTimestamp sets Timestamp field to given value.

### HasTimestamp

`func (o *EventAttributes) HasTimestamp() bool`

HasTimestamp returns a boolean if a field has been set.

### GetTitle

`func (o *EventAttributes) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *EventAttributes) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *EventAttributes) SetTitle(v string)`

SetTitle sets Title field to given value.

### HasTitle

`func (o *EventAttributes) HasTitle() bool`

HasTitle returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


