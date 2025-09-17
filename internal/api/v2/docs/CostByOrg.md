# CostByOrg

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**CostByOrgAttributes**](CostByOrgAttributes.md) |  | [optional] 
**Id** | Pointer to **string** | Unique ID of the response. | [optional] 
**Type** | Pointer to [**CostByOrgType**](CostByOrgType.md) |  | [optional] [default to COST_BY_ORG]

## Methods

### NewCostByOrg

`func NewCostByOrg() *CostByOrg`

NewCostByOrg instantiates a new CostByOrg object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCostByOrgWithDefaults

`func NewCostByOrgWithDefaults() *CostByOrg`

NewCostByOrgWithDefaults instantiates a new CostByOrg object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *CostByOrg) GetAttributes() CostByOrgAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *CostByOrg) GetAttributesOk() (*CostByOrgAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *CostByOrg) SetAttributes(v CostByOrgAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *CostByOrg) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *CostByOrg) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *CostByOrg) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *CostByOrg) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *CostByOrg) HasId() bool`

HasId returns a boolean if a field has been set.

### GetType

`func (o *CostByOrg) GetType() CostByOrgType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *CostByOrg) GetTypeOk() (*CostByOrgType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *CostByOrg) SetType(v CostByOrgType)`

SetType sets Type field to given value.

### HasType

`func (o *CostByOrg) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


