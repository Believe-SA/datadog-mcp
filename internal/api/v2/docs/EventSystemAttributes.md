# EventSystemAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Category** | Pointer to [**EventSystemAttributesCategory**](EventSystemAttributesCategory.md) |  | [optional] 
**Id** | Pointer to **string** | Event identifier. This field is deprecated and will be removed in a future version. Use the &#x60;uid&#x60; field instead. | [optional] 
**IntegrationId** | Pointer to [**EventSystemAttributesIntegrationId**](EventSystemAttributesIntegrationId.md) |  | [optional] 
**SourceId** | Pointer to **int64** | The source type ID of the event. | [optional] 
**Uid** | Pointer to **string** | A unique identifier for the event. You can use this identifier to query or reference the event. | [optional] 

## Methods

### NewEventSystemAttributes

`func NewEventSystemAttributes() *EventSystemAttributes`

NewEventSystemAttributes instantiates a new EventSystemAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEventSystemAttributesWithDefaults

`func NewEventSystemAttributesWithDefaults() *EventSystemAttributes`

NewEventSystemAttributesWithDefaults instantiates a new EventSystemAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCategory

`func (o *EventSystemAttributes) GetCategory() EventSystemAttributesCategory`

GetCategory returns the Category field if non-nil, zero value otherwise.

### GetCategoryOk

`func (o *EventSystemAttributes) GetCategoryOk() (*EventSystemAttributesCategory, bool)`

GetCategoryOk returns a tuple with the Category field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCategory

`func (o *EventSystemAttributes) SetCategory(v EventSystemAttributesCategory)`

SetCategory sets Category field to given value.

### HasCategory

`func (o *EventSystemAttributes) HasCategory() bool`

HasCategory returns a boolean if a field has been set.

### GetId

`func (o *EventSystemAttributes) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *EventSystemAttributes) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *EventSystemAttributes) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *EventSystemAttributes) HasId() bool`

HasId returns a boolean if a field has been set.

### GetIntegrationId

`func (o *EventSystemAttributes) GetIntegrationId() EventSystemAttributesIntegrationId`

GetIntegrationId returns the IntegrationId field if non-nil, zero value otherwise.

### GetIntegrationIdOk

`func (o *EventSystemAttributes) GetIntegrationIdOk() (*EventSystemAttributesIntegrationId, bool)`

GetIntegrationIdOk returns a tuple with the IntegrationId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIntegrationId

`func (o *EventSystemAttributes) SetIntegrationId(v EventSystemAttributesIntegrationId)`

SetIntegrationId sets IntegrationId field to given value.

### HasIntegrationId

`func (o *EventSystemAttributes) HasIntegrationId() bool`

HasIntegrationId returns a boolean if a field has been set.

### GetSourceId

`func (o *EventSystemAttributes) GetSourceId() int64`

GetSourceId returns the SourceId field if non-nil, zero value otherwise.

### GetSourceIdOk

`func (o *EventSystemAttributes) GetSourceIdOk() (*int64, bool)`

GetSourceIdOk returns a tuple with the SourceId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSourceId

`func (o *EventSystemAttributes) SetSourceId(v int64)`

SetSourceId sets SourceId field to given value.

### HasSourceId

`func (o *EventSystemAttributes) HasSourceId() bool`

HasSourceId returns a boolean if a field has been set.

### GetUid

`func (o *EventSystemAttributes) GetUid() string`

GetUid returns the Uid field if non-nil, zero value otherwise.

### GetUidOk

`func (o *EventSystemAttributes) GetUidOk() (*string, bool)`

GetUidOk returns a tuple with the Uid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUid

`func (o *EventSystemAttributes) SetUid(v string)`

SetUid sets Uid field to given value.

### HasUid

`func (o *EventSystemAttributes) HasUid() bool`

HasUid returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


