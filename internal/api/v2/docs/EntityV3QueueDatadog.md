# EntityV3QueueDatadog

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Events** | Pointer to [**[]EntityV3DatadogEventItem**](EntityV3DatadogEventItem.md) | Events associations. | [optional] 
**Logs** | Pointer to [**[]EntityV3DatadogLogItem**](EntityV3DatadogLogItem.md) | Logs association. | [optional] 
**PerformanceData** | Pointer to [**EntityV3DatadogPerformance**](EntityV3DatadogPerformance.md) |  | [optional] 

## Methods

### NewEntityV3QueueDatadog

`func NewEntityV3QueueDatadog() *EntityV3QueueDatadog`

NewEntityV3QueueDatadog instantiates a new EntityV3QueueDatadog object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEntityV3QueueDatadogWithDefaults

`func NewEntityV3QueueDatadogWithDefaults() *EntityV3QueueDatadog`

NewEntityV3QueueDatadogWithDefaults instantiates a new EntityV3QueueDatadog object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEvents

`func (o *EntityV3QueueDatadog) GetEvents() []EntityV3DatadogEventItem`

GetEvents returns the Events field if non-nil, zero value otherwise.

### GetEventsOk

`func (o *EntityV3QueueDatadog) GetEventsOk() (*[]EntityV3DatadogEventItem, bool)`

GetEventsOk returns a tuple with the Events field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEvents

`func (o *EntityV3QueueDatadog) SetEvents(v []EntityV3DatadogEventItem)`

SetEvents sets Events field to given value.

### HasEvents

`func (o *EntityV3QueueDatadog) HasEvents() bool`

HasEvents returns a boolean if a field has been set.

### GetLogs

`func (o *EntityV3QueueDatadog) GetLogs() []EntityV3DatadogLogItem`

GetLogs returns the Logs field if non-nil, zero value otherwise.

### GetLogsOk

`func (o *EntityV3QueueDatadog) GetLogsOk() (*[]EntityV3DatadogLogItem, bool)`

GetLogsOk returns a tuple with the Logs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLogs

`func (o *EntityV3QueueDatadog) SetLogs(v []EntityV3DatadogLogItem)`

SetLogs sets Logs field to given value.

### HasLogs

`func (o *EntityV3QueueDatadog) HasLogs() bool`

HasLogs returns a boolean if a field has been set.

### GetPerformanceData

`func (o *EntityV3QueueDatadog) GetPerformanceData() EntityV3DatadogPerformance`

GetPerformanceData returns the PerformanceData field if non-nil, zero value otherwise.

### GetPerformanceDataOk

`func (o *EntityV3QueueDatadog) GetPerformanceDataOk() (*EntityV3DatadogPerformance, bool)`

GetPerformanceDataOk returns a tuple with the PerformanceData field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPerformanceData

`func (o *EntityV3QueueDatadog) SetPerformanceData(v EntityV3DatadogPerformance)`

SetPerformanceData sets PerformanceData field to given value.

### HasPerformanceData

`func (o *EntityV3QueueDatadog) HasPerformanceData() bool`

HasPerformanceData returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


