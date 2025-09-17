# MonitorDowntimeMatchResponseAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**End** | Pointer to **NullableTime** | The end of the downtime. | [optional] 
**Groups** | Pointer to **[]string** | An array of groups associated with the downtime. | [optional] 
**Scope** | Pointer to **string** | The scope to which the downtime applies. Must follow the [common search syntax](https://docs.datadoghq.com/logs/explorer/search_syntax/). | [optional] 
**Start** | Pointer to **time.Time** | The start of the downtime. | [optional] 

## Methods

### NewMonitorDowntimeMatchResponseAttributes

`func NewMonitorDowntimeMatchResponseAttributes() *MonitorDowntimeMatchResponseAttributes`

NewMonitorDowntimeMatchResponseAttributes instantiates a new MonitorDowntimeMatchResponseAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMonitorDowntimeMatchResponseAttributesWithDefaults

`func NewMonitorDowntimeMatchResponseAttributesWithDefaults() *MonitorDowntimeMatchResponseAttributes`

NewMonitorDowntimeMatchResponseAttributesWithDefaults instantiates a new MonitorDowntimeMatchResponseAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEnd

`func (o *MonitorDowntimeMatchResponseAttributes) GetEnd() time.Time`

GetEnd returns the End field if non-nil, zero value otherwise.

### GetEndOk

`func (o *MonitorDowntimeMatchResponseAttributes) GetEndOk() (*time.Time, bool)`

GetEndOk returns a tuple with the End field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnd

`func (o *MonitorDowntimeMatchResponseAttributes) SetEnd(v time.Time)`

SetEnd sets End field to given value.

### HasEnd

`func (o *MonitorDowntimeMatchResponseAttributes) HasEnd() bool`

HasEnd returns a boolean if a field has been set.

### SetEndNil

`func (o *MonitorDowntimeMatchResponseAttributes) SetEndNil(b bool)`

 SetEndNil sets the value for End to be an explicit nil

### UnsetEnd
`func (o *MonitorDowntimeMatchResponseAttributes) UnsetEnd()`

UnsetEnd ensures that no value is present for End, not even an explicit nil
### GetGroups

`func (o *MonitorDowntimeMatchResponseAttributes) GetGroups() []string`

GetGroups returns the Groups field if non-nil, zero value otherwise.

### GetGroupsOk

`func (o *MonitorDowntimeMatchResponseAttributes) GetGroupsOk() (*[]string, bool)`

GetGroupsOk returns a tuple with the Groups field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGroups

`func (o *MonitorDowntimeMatchResponseAttributes) SetGroups(v []string)`

SetGroups sets Groups field to given value.

### HasGroups

`func (o *MonitorDowntimeMatchResponseAttributes) HasGroups() bool`

HasGroups returns a boolean if a field has been set.

### GetScope

`func (o *MonitorDowntimeMatchResponseAttributes) GetScope() string`

GetScope returns the Scope field if non-nil, zero value otherwise.

### GetScopeOk

`func (o *MonitorDowntimeMatchResponseAttributes) GetScopeOk() (*string, bool)`

GetScopeOk returns a tuple with the Scope field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScope

`func (o *MonitorDowntimeMatchResponseAttributes) SetScope(v string)`

SetScope sets Scope field to given value.

### HasScope

`func (o *MonitorDowntimeMatchResponseAttributes) HasScope() bool`

HasScope returns a boolean if a field has been set.

### GetStart

`func (o *MonitorDowntimeMatchResponseAttributes) GetStart() time.Time`

GetStart returns the Start field if non-nil, zero value otherwise.

### GetStartOk

`func (o *MonitorDowntimeMatchResponseAttributes) GetStartOk() (*time.Time, bool)`

GetStartOk returns a tuple with the Start field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStart

`func (o *MonitorDowntimeMatchResponseAttributes) SetStart(v time.Time)`

SetStart sets Start field to given value.

### HasStart

`func (o *MonitorDowntimeMatchResponseAttributes) HasStart() bool`

HasStart returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


