# EventCreateRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | [**EventPayload**](EventPayload.md) |  | 
**Type** | [**EventCreateRequestType**](EventCreateRequestType.md) |  | 

## Methods

### NewEventCreateRequest

`func NewEventCreateRequest(attributes EventPayload, type_ EventCreateRequestType, ) *EventCreateRequest`

NewEventCreateRequest instantiates a new EventCreateRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEventCreateRequestWithDefaults

`func NewEventCreateRequestWithDefaults() *EventCreateRequest`

NewEventCreateRequestWithDefaults instantiates a new EventCreateRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *EventCreateRequest) GetAttributes() EventPayload`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *EventCreateRequest) GetAttributesOk() (*EventPayload, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *EventCreateRequest) SetAttributes(v EventPayload)`

SetAttributes sets Attributes field to given value.


### GetType

`func (o *EventCreateRequest) GetType() EventCreateRequestType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *EventCreateRequest) GetTypeOk() (*EventCreateRequestType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *EventCreateRequest) SetType(v EventCreateRequestType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


