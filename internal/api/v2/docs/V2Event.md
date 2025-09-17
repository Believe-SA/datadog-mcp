# V2Event

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**V2EventAttributes**](V2EventAttributes.md) |  | [optional] 
**Id** | Pointer to **string** | The event&#39;s ID. | [optional] 
**Type** | Pointer to **string** | Entity type. | [optional] 

## Methods

### NewV2Event

`func NewV2Event() *V2Event`

NewV2Event instantiates a new V2Event object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewV2EventWithDefaults

`func NewV2EventWithDefaults() *V2Event`

NewV2EventWithDefaults instantiates a new V2Event object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *V2Event) GetAttributes() V2EventAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *V2Event) GetAttributesOk() (*V2EventAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *V2Event) SetAttributes(v V2EventAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *V2Event) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *V2Event) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *V2Event) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *V2Event) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *V2Event) HasId() bool`

HasId returns a boolean if a field has been set.

### GetType

`func (o *V2Event) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *V2Event) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *V2Event) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *V2Event) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


