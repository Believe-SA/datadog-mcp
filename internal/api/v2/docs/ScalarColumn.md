# ScalarColumn

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Name** | Pointer to **string** | The name referencing the formula or query for this column. | [optional] 
**Type** | Pointer to [**ScalarColumnTypeNumber**](ScalarColumnTypeNumber.md) |  | [optional] [default to NUMBER]
**Values** | Pointer to **[]float64** | The array of numerical values for one formula or query. | [optional] 
**Meta** | Pointer to [**ScalarMeta**](ScalarMeta.md) |  | [optional] 

## Methods

### NewScalarColumn

`func NewScalarColumn() *ScalarColumn`

NewScalarColumn instantiates a new ScalarColumn object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewScalarColumnWithDefaults

`func NewScalarColumnWithDefaults() *ScalarColumn`

NewScalarColumnWithDefaults instantiates a new ScalarColumn object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetName

`func (o *ScalarColumn) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *ScalarColumn) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *ScalarColumn) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *ScalarColumn) HasName() bool`

HasName returns a boolean if a field has been set.

### GetType

`func (o *ScalarColumn) GetType() ScalarColumnTypeNumber`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ScalarColumn) GetTypeOk() (*ScalarColumnTypeNumber, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ScalarColumn) SetType(v ScalarColumnTypeNumber)`

SetType sets Type field to given value.

### HasType

`func (o *ScalarColumn) HasType() bool`

HasType returns a boolean if a field has been set.

### GetValues

`func (o *ScalarColumn) GetValues() []*float64`

GetValues returns the Values field if non-nil, zero value otherwise.

### GetValuesOk

`func (o *ScalarColumn) GetValuesOk() (*[]*float64, bool)`

GetValuesOk returns a tuple with the Values field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValues

`func (o *ScalarColumn) SetValues(v []*float64)`

SetValues sets Values field to given value.

### HasValues

`func (o *ScalarColumn) HasValues() bool`

HasValues returns a boolean if a field has been set.

### GetMeta

`func (o *ScalarColumn) GetMeta() ScalarMeta`

GetMeta returns the Meta field if non-nil, zero value otherwise.

### GetMetaOk

`func (o *ScalarColumn) GetMetaOk() (*ScalarMeta, bool)`

GetMetaOk returns a tuple with the Meta field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMeta

`func (o *ScalarColumn) SetMeta(v ScalarMeta)`

SetMeta sets Meta field to given value.

### HasMeta

`func (o *ScalarColumn) HasMeta() bool`

HasMeta returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


