# AlertEventAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AggregationKey** | Pointer to **string** | Aggregation key of the event. | [optional] 
**Custom** | Pointer to **map[string]interface{}** | JSON object of custom attributes. | [optional] 
**Evt** | Pointer to [**EventSystemAttributes**](EventSystemAttributes.md) |  | [optional] 
**Links** | Pointer to [**[]AlertEventAttributesLinksItem**](AlertEventAttributesLinksItem.md) | The links related to the event. | [optional] 
**Priority** | Pointer to [**AlertEventAttributesPriority**](AlertEventAttributesPriority.md) |  | [optional] 
**Service** | Pointer to **string** | Service that triggered the event. | [optional] 
**Status** | Pointer to [**AlertEventAttributesStatus**](AlertEventAttributesStatus.md) |  | [optional] 
**Timestamp** | Pointer to **int64** | POSIX timestamp of the event. | [optional] 
**Title** | Pointer to **string** | The title of the event. | [optional] 

## Methods

### NewAlertEventAttributes

`func NewAlertEventAttributes() *AlertEventAttributes`

NewAlertEventAttributes instantiates a new AlertEventAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAlertEventAttributesWithDefaults

`func NewAlertEventAttributesWithDefaults() *AlertEventAttributes`

NewAlertEventAttributesWithDefaults instantiates a new AlertEventAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAggregationKey

`func (o *AlertEventAttributes) GetAggregationKey() string`

GetAggregationKey returns the AggregationKey field if non-nil, zero value otherwise.

### GetAggregationKeyOk

`func (o *AlertEventAttributes) GetAggregationKeyOk() (*string, bool)`

GetAggregationKeyOk returns a tuple with the AggregationKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAggregationKey

`func (o *AlertEventAttributes) SetAggregationKey(v string)`

SetAggregationKey sets AggregationKey field to given value.

### HasAggregationKey

`func (o *AlertEventAttributes) HasAggregationKey() bool`

HasAggregationKey returns a boolean if a field has been set.

### GetCustom

`func (o *AlertEventAttributes) GetCustom() map[string]interface{}`

GetCustom returns the Custom field if non-nil, zero value otherwise.

### GetCustomOk

`func (o *AlertEventAttributes) GetCustomOk() (*map[string]interface{}, bool)`

GetCustomOk returns a tuple with the Custom field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustom

`func (o *AlertEventAttributes) SetCustom(v map[string]interface{})`

SetCustom sets Custom field to given value.

### HasCustom

`func (o *AlertEventAttributes) HasCustom() bool`

HasCustom returns a boolean if a field has been set.

### GetEvt

`func (o *AlertEventAttributes) GetEvt() EventSystemAttributes`

GetEvt returns the Evt field if non-nil, zero value otherwise.

### GetEvtOk

`func (o *AlertEventAttributes) GetEvtOk() (*EventSystemAttributes, bool)`

GetEvtOk returns a tuple with the Evt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEvt

`func (o *AlertEventAttributes) SetEvt(v EventSystemAttributes)`

SetEvt sets Evt field to given value.

### HasEvt

`func (o *AlertEventAttributes) HasEvt() bool`

HasEvt returns a boolean if a field has been set.

### GetLinks

`func (o *AlertEventAttributes) GetLinks() []AlertEventAttributesLinksItem`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *AlertEventAttributes) GetLinksOk() (*[]AlertEventAttributesLinksItem, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *AlertEventAttributes) SetLinks(v []AlertEventAttributesLinksItem)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *AlertEventAttributes) HasLinks() bool`

HasLinks returns a boolean if a field has been set.

### GetPriority

`func (o *AlertEventAttributes) GetPriority() AlertEventAttributesPriority`

GetPriority returns the Priority field if non-nil, zero value otherwise.

### GetPriorityOk

`func (o *AlertEventAttributes) GetPriorityOk() (*AlertEventAttributesPriority, bool)`

GetPriorityOk returns a tuple with the Priority field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPriority

`func (o *AlertEventAttributes) SetPriority(v AlertEventAttributesPriority)`

SetPriority sets Priority field to given value.

### HasPriority

`func (o *AlertEventAttributes) HasPriority() bool`

HasPriority returns a boolean if a field has been set.

### GetService

`func (o *AlertEventAttributes) GetService() string`

GetService returns the Service field if non-nil, zero value otherwise.

### GetServiceOk

`func (o *AlertEventAttributes) GetServiceOk() (*string, bool)`

GetServiceOk returns a tuple with the Service field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetService

`func (o *AlertEventAttributes) SetService(v string)`

SetService sets Service field to given value.

### HasService

`func (o *AlertEventAttributes) HasService() bool`

HasService returns a boolean if a field has been set.

### GetStatus

`func (o *AlertEventAttributes) GetStatus() AlertEventAttributesStatus`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *AlertEventAttributes) GetStatusOk() (*AlertEventAttributesStatus, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *AlertEventAttributes) SetStatus(v AlertEventAttributesStatus)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *AlertEventAttributes) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetTimestamp

`func (o *AlertEventAttributes) GetTimestamp() int64`

GetTimestamp returns the Timestamp field if non-nil, zero value otherwise.

### GetTimestampOk

`func (o *AlertEventAttributes) GetTimestampOk() (*int64, bool)`

GetTimestampOk returns a tuple with the Timestamp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimestamp

`func (o *AlertEventAttributes) SetTimestamp(v int64)`

SetTimestamp sets Timestamp field to given value.

### HasTimestamp

`func (o *AlertEventAttributes) HasTimestamp() bool`

HasTimestamp returns a boolean if a field has been set.

### GetTitle

`func (o *AlertEventAttributes) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *AlertEventAttributes) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *AlertEventAttributes) SetTitle(v string)`

SetTitle sets Title field to given value.

### HasTitle

`func (o *AlertEventAttributes) HasTitle() bool`

HasTitle returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


