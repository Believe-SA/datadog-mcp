# EventPayload

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AggregationKey** | Pointer to **string** | A string used for aggregation when [correlating](https://docs.datadoghq.com/service_management/events/correlation/) events. If you specify a key, events are deduplicated to alerts based on this key. Limited to 100 characters. | [optional] 
**Attributes** | [**EventPayloadAttributes**](EventPayloadAttributes.md) |  | 
**Category** | [**EventCategory**](EventCategory.md) |  | 
**IntegrationId** | Pointer to [**EventPayloadIntegrationId**](EventPayloadIntegrationId.md) |  | [optional] 
**Message** | Pointer to **string** | Free formed text associated with the event. It&#39;s suggested to use &#x60;data.attributes.attributes.custom&#x60; for well-structured attributes. Limited to 4000 characters. | [optional] 
**Tags** | Pointer to **[]string** | A list of tags associated with the event. Maximum of 100 tags allowed. Refer to [Tags docs](https://docs.datadoghq.com/getting_started/tagging/). | [optional] 
**Timestamp** | Pointer to **string** | Timestamp when the event occurred. Must follow [ISO 8601](https://www.iso.org/iso-8601-date-and-time-format.html) format. For example &#x60;\&quot;2017-01-15T01:30:15.010000Z\&quot;&#x60;. Defaults to the timestamp of receipt. Limited to values no older than 18 hours. | [optional] 
**Title** | **string** | The title of the event. Limited to 500 characters. | 

## Methods

### NewEventPayload

`func NewEventPayload(attributes EventPayloadAttributes, category EventCategory, title string, ) *EventPayload`

NewEventPayload instantiates a new EventPayload object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEventPayloadWithDefaults

`func NewEventPayloadWithDefaults() *EventPayload`

NewEventPayloadWithDefaults instantiates a new EventPayload object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAggregationKey

`func (o *EventPayload) GetAggregationKey() string`

GetAggregationKey returns the AggregationKey field if non-nil, zero value otherwise.

### GetAggregationKeyOk

`func (o *EventPayload) GetAggregationKeyOk() (*string, bool)`

GetAggregationKeyOk returns a tuple with the AggregationKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAggregationKey

`func (o *EventPayload) SetAggregationKey(v string)`

SetAggregationKey sets AggregationKey field to given value.

### HasAggregationKey

`func (o *EventPayload) HasAggregationKey() bool`

HasAggregationKey returns a boolean if a field has been set.

### GetAttributes

`func (o *EventPayload) GetAttributes() EventPayloadAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *EventPayload) GetAttributesOk() (*EventPayloadAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *EventPayload) SetAttributes(v EventPayloadAttributes)`

SetAttributes sets Attributes field to given value.


### GetCategory

`func (o *EventPayload) GetCategory() EventCategory`

GetCategory returns the Category field if non-nil, zero value otherwise.

### GetCategoryOk

`func (o *EventPayload) GetCategoryOk() (*EventCategory, bool)`

GetCategoryOk returns a tuple with the Category field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCategory

`func (o *EventPayload) SetCategory(v EventCategory)`

SetCategory sets Category field to given value.


### GetIntegrationId

`func (o *EventPayload) GetIntegrationId() EventPayloadIntegrationId`

GetIntegrationId returns the IntegrationId field if non-nil, zero value otherwise.

### GetIntegrationIdOk

`func (o *EventPayload) GetIntegrationIdOk() (*EventPayloadIntegrationId, bool)`

GetIntegrationIdOk returns a tuple with the IntegrationId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIntegrationId

`func (o *EventPayload) SetIntegrationId(v EventPayloadIntegrationId)`

SetIntegrationId sets IntegrationId field to given value.

### HasIntegrationId

`func (o *EventPayload) HasIntegrationId() bool`

HasIntegrationId returns a boolean if a field has been set.

### GetMessage

`func (o *EventPayload) GetMessage() string`

GetMessage returns the Message field if non-nil, zero value otherwise.

### GetMessageOk

`func (o *EventPayload) GetMessageOk() (*string, bool)`

GetMessageOk returns a tuple with the Message field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessage

`func (o *EventPayload) SetMessage(v string)`

SetMessage sets Message field to given value.

### HasMessage

`func (o *EventPayload) HasMessage() bool`

HasMessage returns a boolean if a field has been set.

### GetTags

`func (o *EventPayload) GetTags() []string`

GetTags returns the Tags field if non-nil, zero value otherwise.

### GetTagsOk

`func (o *EventPayload) GetTagsOk() (*[]string, bool)`

GetTagsOk returns a tuple with the Tags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTags

`func (o *EventPayload) SetTags(v []string)`

SetTags sets Tags field to given value.

### HasTags

`func (o *EventPayload) HasTags() bool`

HasTags returns a boolean if a field has been set.

### GetTimestamp

`func (o *EventPayload) GetTimestamp() string`

GetTimestamp returns the Timestamp field if non-nil, zero value otherwise.

### GetTimestampOk

`func (o *EventPayload) GetTimestampOk() (*string, bool)`

GetTimestampOk returns a tuple with the Timestamp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimestamp

`func (o *EventPayload) SetTimestamp(v string)`

SetTimestamp sets Timestamp field to given value.

### HasTimestamp

`func (o *EventPayload) HasTimestamp() bool`

HasTimestamp returns a boolean if a field has been set.

### GetTitle

`func (o *EventPayload) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *EventPayload) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *EventPayload) SetTitle(v string)`

SetTitle sets Title field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


