# CIAppTestEvent

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**CIAppEventAttributes**](CIAppEventAttributes.md) |  | [optional] 
**Id** | Pointer to **string** | Unique ID of the event. | [optional] 
**Type** | Pointer to [**CIAppTestEventTypeName**](CIAppTestEventTypeName.md) |  | [optional] 

## Methods

### NewCIAppTestEvent

`func NewCIAppTestEvent() *CIAppTestEvent`

NewCIAppTestEvent instantiates a new CIAppTestEvent object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCIAppTestEventWithDefaults

`func NewCIAppTestEventWithDefaults() *CIAppTestEvent`

NewCIAppTestEventWithDefaults instantiates a new CIAppTestEvent object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *CIAppTestEvent) GetAttributes() CIAppEventAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *CIAppTestEvent) GetAttributesOk() (*CIAppEventAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *CIAppTestEvent) SetAttributes(v CIAppEventAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *CIAppTestEvent) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *CIAppTestEvent) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *CIAppTestEvent) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *CIAppTestEvent) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *CIAppTestEvent) HasId() bool`

HasId returns a boolean if a field has been set.

### GetType

`func (o *CIAppTestEvent) GetType() CIAppTestEventTypeName`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *CIAppTestEvent) GetTypeOk() (*CIAppTestEventTypeName, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *CIAppTestEvent) SetType(v CIAppTestEventTypeName)`

SetType sets Type field to given value.

### HasType

`func (o *CIAppTestEvent) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


