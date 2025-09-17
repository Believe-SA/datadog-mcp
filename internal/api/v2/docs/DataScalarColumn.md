# DataScalarColumn

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Meta** | Pointer to [**ScalarMeta**](ScalarMeta.md) |  | [optional] 
**Name** | Pointer to **string** | The name referencing the formula or query for this column. | [optional] 
**Type** | Pointer to [**ScalarColumnTypeNumber**](ScalarColumnTypeNumber.md) |  | [optional] [default to NUMBER]
**Values** | Pointer to **[]float64** | The array of numerical values for one formula or query. | [optional] 

## Methods

### NewDataScalarColumn

`func NewDataScalarColumn() *DataScalarColumn`

NewDataScalarColumn instantiates a new DataScalarColumn object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDataScalarColumnWithDefaults

`func NewDataScalarColumnWithDefaults() *DataScalarColumn`

NewDataScalarColumnWithDefaults instantiates a new DataScalarColumn object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetMeta

`func (o *DataScalarColumn) GetMeta() ScalarMeta`

GetMeta returns the Meta field if non-nil, zero value otherwise.

### GetMetaOk

`func (o *DataScalarColumn) GetMetaOk() (*ScalarMeta, bool)`

GetMetaOk returns a tuple with the Meta field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMeta

`func (o *DataScalarColumn) SetMeta(v ScalarMeta)`

SetMeta sets Meta field to given value.

### HasMeta

`func (o *DataScalarColumn) HasMeta() bool`

HasMeta returns a boolean if a field has been set.

### GetName

`func (o *DataScalarColumn) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *DataScalarColumn) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *DataScalarColumn) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *DataScalarColumn) HasName() bool`

HasName returns a boolean if a field has been set.

### GetType

`func (o *DataScalarColumn) GetType() ScalarColumnTypeNumber`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *DataScalarColumn) GetTypeOk() (*ScalarColumnTypeNumber, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *DataScalarColumn) SetType(v ScalarColumnTypeNumber)`

SetType sets Type field to given value.

### HasType

`func (o *DataScalarColumn) HasType() bool`

HasType returns a boolean if a field has been set.

### GetValues

`func (o *DataScalarColumn) GetValues() []*float64`

GetValues returns the Values field if non-nil, zero value otherwise.

### GetValuesOk

`func (o *DataScalarColumn) GetValuesOk() (*[]*float64, bool)`

GetValuesOk returns a tuple with the Values field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValues

`func (o *DataScalarColumn) SetValues(v []*float64)`

SetValues sets Values field to given value.

### HasValues

`func (o *DataScalarColumn) HasValues() bool`

HasValues returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


