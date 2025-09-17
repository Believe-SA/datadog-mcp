# DowntimeMonitorIdentifier

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**MonitorId** | **int64** | ID of the monitor to prevent notifications. | 
**MonitorTags** | **[]string** | A list of monitor tags. For example, tags that are applied directly to monitors, not tags that are used in monitor queries (which are filtered by the scope parameter), to which the downtime applies. The resulting downtime applies to monitors that match **all** provided monitor tags. Setting &#x60;monitor_tags&#x60; to &#x60;[*]&#x60; configures the downtime to mute all monitors for the given scope. | 

## Methods

### NewDowntimeMonitorIdentifier

`func NewDowntimeMonitorIdentifier(monitorId int64, monitorTags []string, ) *DowntimeMonitorIdentifier`

NewDowntimeMonitorIdentifier instantiates a new DowntimeMonitorIdentifier object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDowntimeMonitorIdentifierWithDefaults

`func NewDowntimeMonitorIdentifierWithDefaults() *DowntimeMonitorIdentifier`

NewDowntimeMonitorIdentifierWithDefaults instantiates a new DowntimeMonitorIdentifier object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetMonitorId

`func (o *DowntimeMonitorIdentifier) GetMonitorId() int64`

GetMonitorId returns the MonitorId field if non-nil, zero value otherwise.

### GetMonitorIdOk

`func (o *DowntimeMonitorIdentifier) GetMonitorIdOk() (*int64, bool)`

GetMonitorIdOk returns a tuple with the MonitorId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMonitorId

`func (o *DowntimeMonitorIdentifier) SetMonitorId(v int64)`

SetMonitorId sets MonitorId field to given value.


### GetMonitorTags

`func (o *DowntimeMonitorIdentifier) GetMonitorTags() []string`

GetMonitorTags returns the MonitorTags field if non-nil, zero value otherwise.

### GetMonitorTagsOk

`func (o *DowntimeMonitorIdentifier) GetMonitorTagsOk() (*[]string, bool)`

GetMonitorTagsOk returns a tuple with the MonitorTags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMonitorTags

`func (o *DowntimeMonitorIdentifier) SetMonitorTags(v []string)`

SetMonitorTags sets MonitorTags field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


