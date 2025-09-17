# MonthlyCostAttributionBody

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**MonthlyCostAttributionAttributes**](MonthlyCostAttributionAttributes.md) |  | [optional] 
**Id** | Pointer to **string** | Unique ID of the response. | [optional] 
**Type** | Pointer to [**CostAttributionType**](CostAttributionType.md) |  | [optional] [default to COST_BY_TAG]

## Methods

### NewMonthlyCostAttributionBody

`func NewMonthlyCostAttributionBody() *MonthlyCostAttributionBody`

NewMonthlyCostAttributionBody instantiates a new MonthlyCostAttributionBody object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMonthlyCostAttributionBodyWithDefaults

`func NewMonthlyCostAttributionBodyWithDefaults() *MonthlyCostAttributionBody`

NewMonthlyCostAttributionBodyWithDefaults instantiates a new MonthlyCostAttributionBody object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *MonthlyCostAttributionBody) GetAttributes() MonthlyCostAttributionAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *MonthlyCostAttributionBody) GetAttributesOk() (*MonthlyCostAttributionAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *MonthlyCostAttributionBody) SetAttributes(v MonthlyCostAttributionAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *MonthlyCostAttributionBody) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *MonthlyCostAttributionBody) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *MonthlyCostAttributionBody) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *MonthlyCostAttributionBody) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *MonthlyCostAttributionBody) HasId() bool`

HasId returns a boolean if a field has been set.

### GetType

`func (o *MonthlyCostAttributionBody) GetType() CostAttributionType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *MonthlyCostAttributionBody) GetTypeOk() (*CostAttributionType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *MonthlyCostAttributionBody) SetType(v CostAttributionType)`

SetType sets Type field to given value.

### HasType

`func (o *MonthlyCostAttributionBody) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


