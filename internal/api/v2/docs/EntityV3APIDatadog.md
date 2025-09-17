# EntityV3APIDatadog

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CodeLocations** | Pointer to [**[]EntityV3DatadogCodeLocationItem**](EntityV3DatadogCodeLocationItem.md) | Schema for mapping source code locations to an entity. | [optional] 
**Events** | Pointer to [**[]EntityV3DatadogEventItem**](EntityV3DatadogEventItem.md) | Events associations. | [optional] 
**Logs** | Pointer to [**[]EntityV3DatadogLogItem**](EntityV3DatadogLogItem.md) | Logs association. | [optional] 
**PerformanceData** | Pointer to [**EntityV3DatadogPerformance**](EntityV3DatadogPerformance.md) |  | [optional] 
**Pipelines** | Pointer to [**EntityV3DatadogPipelines**](EntityV3DatadogPipelines.md) |  | [optional] 

## Methods

### NewEntityV3APIDatadog

`func NewEntityV3APIDatadog() *EntityV3APIDatadog`

NewEntityV3APIDatadog instantiates a new EntityV3APIDatadog object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEntityV3APIDatadogWithDefaults

`func NewEntityV3APIDatadogWithDefaults() *EntityV3APIDatadog`

NewEntityV3APIDatadogWithDefaults instantiates a new EntityV3APIDatadog object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCodeLocations

`func (o *EntityV3APIDatadog) GetCodeLocations() []EntityV3DatadogCodeLocationItem`

GetCodeLocations returns the CodeLocations field if non-nil, zero value otherwise.

### GetCodeLocationsOk

`func (o *EntityV3APIDatadog) GetCodeLocationsOk() (*[]EntityV3DatadogCodeLocationItem, bool)`

GetCodeLocationsOk returns a tuple with the CodeLocations field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCodeLocations

`func (o *EntityV3APIDatadog) SetCodeLocations(v []EntityV3DatadogCodeLocationItem)`

SetCodeLocations sets CodeLocations field to given value.

### HasCodeLocations

`func (o *EntityV3APIDatadog) HasCodeLocations() bool`

HasCodeLocations returns a boolean if a field has been set.

### GetEvents

`func (o *EntityV3APIDatadog) GetEvents() []EntityV3DatadogEventItem`

GetEvents returns the Events field if non-nil, zero value otherwise.

### GetEventsOk

`func (o *EntityV3APIDatadog) GetEventsOk() (*[]EntityV3DatadogEventItem, bool)`

GetEventsOk returns a tuple with the Events field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEvents

`func (o *EntityV3APIDatadog) SetEvents(v []EntityV3DatadogEventItem)`

SetEvents sets Events field to given value.

### HasEvents

`func (o *EntityV3APIDatadog) HasEvents() bool`

HasEvents returns a boolean if a field has been set.

### GetLogs

`func (o *EntityV3APIDatadog) GetLogs() []EntityV3DatadogLogItem`

GetLogs returns the Logs field if non-nil, zero value otherwise.

### GetLogsOk

`func (o *EntityV3APIDatadog) GetLogsOk() (*[]EntityV3DatadogLogItem, bool)`

GetLogsOk returns a tuple with the Logs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLogs

`func (o *EntityV3APIDatadog) SetLogs(v []EntityV3DatadogLogItem)`

SetLogs sets Logs field to given value.

### HasLogs

`func (o *EntityV3APIDatadog) HasLogs() bool`

HasLogs returns a boolean if a field has been set.

### GetPerformanceData

`func (o *EntityV3APIDatadog) GetPerformanceData() EntityV3DatadogPerformance`

GetPerformanceData returns the PerformanceData field if non-nil, zero value otherwise.

### GetPerformanceDataOk

`func (o *EntityV3APIDatadog) GetPerformanceDataOk() (*EntityV3DatadogPerformance, bool)`

GetPerformanceDataOk returns a tuple with the PerformanceData field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPerformanceData

`func (o *EntityV3APIDatadog) SetPerformanceData(v EntityV3DatadogPerformance)`

SetPerformanceData sets PerformanceData field to given value.

### HasPerformanceData

`func (o *EntityV3APIDatadog) HasPerformanceData() bool`

HasPerformanceData returns a boolean if a field has been set.

### GetPipelines

`func (o *EntityV3APIDatadog) GetPipelines() EntityV3DatadogPipelines`

GetPipelines returns the Pipelines field if non-nil, zero value otherwise.

### GetPipelinesOk

`func (o *EntityV3APIDatadog) GetPipelinesOk() (*EntityV3DatadogPipelines, bool)`

GetPipelinesOk returns a tuple with the Pipelines field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPipelines

`func (o *EntityV3APIDatadog) SetPipelines(v EntityV3DatadogPipelines)`

SetPipelines sets Pipelines field to given value.

### HasPipelines

`func (o *EntityV3APIDatadog) HasPipelines() bool`

HasPipelines returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


