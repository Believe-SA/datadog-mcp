# EventCreateResponseAttributesAttributesEvt

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** | Event identifier. This field is deprecated and will be removed in a future version. Use the &#x60;uid&#x60; field instead. | [optional] 
**Uid** | Pointer to **string** | A unique identifier for the event. You can use this identifier to query or reference the event. | [optional] 

## Methods

### NewEventCreateResponseAttributesAttributesEvt

`func NewEventCreateResponseAttributesAttributesEvt() *EventCreateResponseAttributesAttributesEvt`

NewEventCreateResponseAttributesAttributesEvt instantiates a new EventCreateResponseAttributesAttributesEvt object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEventCreateResponseAttributesAttributesEvtWithDefaults

`func NewEventCreateResponseAttributesAttributesEvtWithDefaults() *EventCreateResponseAttributesAttributesEvt`

NewEventCreateResponseAttributesAttributesEvtWithDefaults instantiates a new EventCreateResponseAttributesAttributesEvt object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *EventCreateResponseAttributesAttributesEvt) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *EventCreateResponseAttributesAttributesEvt) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *EventCreateResponseAttributesAttributesEvt) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *EventCreateResponseAttributesAttributesEvt) HasId() bool`

HasId returns a boolean if a field has been set.

### GetUid

`func (o *EventCreateResponseAttributesAttributesEvt) GetUid() string`

GetUid returns the Uid field if non-nil, zero value otherwise.

### GetUidOk

`func (o *EventCreateResponseAttributesAttributesEvt) GetUidOk() (*string, bool)`

GetUidOk returns a tuple with the Uid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUid

`func (o *EventCreateResponseAttributesAttributesEvt) SetUid(v string)`

SetUid sets Uid field to given value.

### HasUid

`func (o *EventCreateResponseAttributesAttributesEvt) HasUid() bool`

HasUid returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


