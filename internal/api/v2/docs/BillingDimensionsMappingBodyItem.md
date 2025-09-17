# BillingDimensionsMappingBodyItem

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**BillingDimensionsMappingBodyItemAttributes**](BillingDimensionsMappingBodyItemAttributes.md) |  | [optional] 
**Id** | Pointer to **string** | ID of the billing dimension. | [optional] 
**Type** | Pointer to [**ActiveBillingDimensionsType**](ActiveBillingDimensionsType.md) |  | [optional] [default to BILLING_DIMENSIONS]

## Methods

### NewBillingDimensionsMappingBodyItem

`func NewBillingDimensionsMappingBodyItem() *BillingDimensionsMappingBodyItem`

NewBillingDimensionsMappingBodyItem instantiates a new BillingDimensionsMappingBodyItem object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewBillingDimensionsMappingBodyItemWithDefaults

`func NewBillingDimensionsMappingBodyItemWithDefaults() *BillingDimensionsMappingBodyItem`

NewBillingDimensionsMappingBodyItemWithDefaults instantiates a new BillingDimensionsMappingBodyItem object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *BillingDimensionsMappingBodyItem) GetAttributes() BillingDimensionsMappingBodyItemAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *BillingDimensionsMappingBodyItem) GetAttributesOk() (*BillingDimensionsMappingBodyItemAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *BillingDimensionsMappingBodyItem) SetAttributes(v BillingDimensionsMappingBodyItemAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *BillingDimensionsMappingBodyItem) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *BillingDimensionsMappingBodyItem) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *BillingDimensionsMappingBodyItem) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *BillingDimensionsMappingBodyItem) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *BillingDimensionsMappingBodyItem) HasId() bool`

HasId returns a boolean if a field has been set.

### GetType

`func (o *BillingDimensionsMappingBodyItem) GetType() ActiveBillingDimensionsType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *BillingDimensionsMappingBodyItem) GetTypeOk() (*ActiveBillingDimensionsType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *BillingDimensionsMappingBodyItem) SetType(v ActiveBillingDimensionsType)`

SetType sets Type field to given value.

### HasType

`func (o *BillingDimensionsMappingBodyItem) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


