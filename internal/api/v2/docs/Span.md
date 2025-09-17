# Span

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**SpansAttributes**](SpansAttributes.md) |  | [optional] 
**Id** | Pointer to **string** | Unique ID of the Span. | [optional] 
**Type** | Pointer to [**SpansType**](SpansType.md) |  | [optional] [default to SPANS]

## Methods

### NewSpan

`func NewSpan() *Span`

NewSpan instantiates a new Span object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSpanWithDefaults

`func NewSpanWithDefaults() *Span`

NewSpanWithDefaults instantiates a new Span object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *Span) GetAttributes() SpansAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *Span) GetAttributesOk() (*SpansAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *Span) SetAttributes(v SpansAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *Span) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *Span) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *Span) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *Span) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *Span) HasId() bool`

HasId returns a boolean if a field has been set.

### GetType

`func (o *Span) GetType() SpansType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *Span) GetTypeOk() (*SpansType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *Span) SetType(v SpansType)`

SetType sets Type field to given value.

### HasType

`func (o *Span) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


