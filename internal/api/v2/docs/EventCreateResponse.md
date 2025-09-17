# EventCreateResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**EventCreateResponseAttributes**](EventCreateResponseAttributes.md) |  | [optional] 
**Type** | Pointer to **string** | Entity type. | [optional] 

## Methods

### NewEventCreateResponse

`func NewEventCreateResponse() *EventCreateResponse`

NewEventCreateResponse instantiates a new EventCreateResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEventCreateResponseWithDefaults

`func NewEventCreateResponseWithDefaults() *EventCreateResponse`

NewEventCreateResponseWithDefaults instantiates a new EventCreateResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *EventCreateResponse) GetAttributes() EventCreateResponseAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *EventCreateResponse) GetAttributesOk() (*EventCreateResponseAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *EventCreateResponse) SetAttributes(v EventCreateResponseAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *EventCreateResponse) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetType

`func (o *EventCreateResponse) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *EventCreateResponse) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *EventCreateResponse) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *EventCreateResponse) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


