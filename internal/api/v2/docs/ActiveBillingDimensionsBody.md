# ActiveBillingDimensionsBody

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**ActiveBillingDimensionsAttributes**](ActiveBillingDimensionsAttributes.md) |  | [optional] 
**Id** | Pointer to **string** | Unique ID of the response. | [optional] 
**Type** | Pointer to [**ActiveBillingDimensionsType**](ActiveBillingDimensionsType.md) |  | [optional] [default to BILLING_DIMENSIONS]

## Methods

### NewActiveBillingDimensionsBody

`func NewActiveBillingDimensionsBody() *ActiveBillingDimensionsBody`

NewActiveBillingDimensionsBody instantiates a new ActiveBillingDimensionsBody object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewActiveBillingDimensionsBodyWithDefaults

`func NewActiveBillingDimensionsBodyWithDefaults() *ActiveBillingDimensionsBody`

NewActiveBillingDimensionsBodyWithDefaults instantiates a new ActiveBillingDimensionsBody object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *ActiveBillingDimensionsBody) GetAttributes() ActiveBillingDimensionsAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *ActiveBillingDimensionsBody) GetAttributesOk() (*ActiveBillingDimensionsAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *ActiveBillingDimensionsBody) SetAttributes(v ActiveBillingDimensionsAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *ActiveBillingDimensionsBody) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *ActiveBillingDimensionsBody) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ActiveBillingDimensionsBody) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ActiveBillingDimensionsBody) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *ActiveBillingDimensionsBody) HasId() bool`

HasId returns a boolean if a field has been set.

### GetType

`func (o *ActiveBillingDimensionsBody) GetType() ActiveBillingDimensionsType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ActiveBillingDimensionsBody) GetTypeOk() (*ActiveBillingDimensionsType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ActiveBillingDimensionsBody) SetType(v ActiveBillingDimensionsType)`

SetType sets Type field to given value.

### HasType

`func (o *ActiveBillingDimensionsBody) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


