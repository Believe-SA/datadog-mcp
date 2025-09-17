# ProjectedCost

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**ProjectedCostAttributes**](ProjectedCostAttributes.md) |  | [optional] 
**Id** | Pointer to **string** | Unique ID of the response. | [optional] 
**Type** | Pointer to [**ProjectedCostType**](ProjectedCostType.md) |  | [optional] [default to PROJECt_COST]

## Methods

### NewProjectedCost

`func NewProjectedCost() *ProjectedCost`

NewProjectedCost instantiates a new ProjectedCost object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewProjectedCostWithDefaults

`func NewProjectedCostWithDefaults() *ProjectedCost`

NewProjectedCostWithDefaults instantiates a new ProjectedCost object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *ProjectedCost) GetAttributes() ProjectedCostAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *ProjectedCost) GetAttributesOk() (*ProjectedCostAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *ProjectedCost) SetAttributes(v ProjectedCostAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *ProjectedCost) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *ProjectedCost) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ProjectedCost) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ProjectedCost) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *ProjectedCost) HasId() bool`

HasId returns a boolean if a field has been set.

### GetType

`func (o *ProjectedCost) GetType() ProjectedCostType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ProjectedCost) GetTypeOk() (*ProjectedCostType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ProjectedCost) SetType(v ProjectedCostType)`

SetType sets Type field to given value.

### HasType

`func (o *ProjectedCost) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


