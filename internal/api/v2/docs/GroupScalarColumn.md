# GroupScalarColumn

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Name** | Pointer to **string** | The name of the tag key or group. | [optional] 
**Type** | Pointer to [**ScalarColumnTypeGroup**](ScalarColumnTypeGroup.md) |  | [optional] [default to GROUP]
**Values** | Pointer to **[][]string** | The array of tag values for each group found for the results of the formulas or queries. | [optional] 

## Methods

### NewGroupScalarColumn

`func NewGroupScalarColumn() *GroupScalarColumn`

NewGroupScalarColumn instantiates a new GroupScalarColumn object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGroupScalarColumnWithDefaults

`func NewGroupScalarColumnWithDefaults() *GroupScalarColumn`

NewGroupScalarColumnWithDefaults instantiates a new GroupScalarColumn object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetName

`func (o *GroupScalarColumn) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *GroupScalarColumn) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *GroupScalarColumn) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *GroupScalarColumn) HasName() bool`

HasName returns a boolean if a field has been set.

### GetType

`func (o *GroupScalarColumn) GetType() ScalarColumnTypeGroup`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *GroupScalarColumn) GetTypeOk() (*ScalarColumnTypeGroup, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *GroupScalarColumn) SetType(v ScalarColumnTypeGroup)`

SetType sets Type field to given value.

### HasType

`func (o *GroupScalarColumn) HasType() bool`

HasType returns a boolean if a field has been set.

### GetValues

`func (o *GroupScalarColumn) GetValues() [][]string`

GetValues returns the Values field if non-nil, zero value otherwise.

### GetValuesOk

`func (o *GroupScalarColumn) GetValuesOk() (*[][]string, bool)`

GetValuesOk returns a tuple with the Values field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValues

`func (o *GroupScalarColumn) SetValues(v [][]string)`

SetValues sets Values field to given value.

### HasValues

`func (o *GroupScalarColumn) HasValues() bool`

HasValues returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


