# ScalarFormulaResponseAtrributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Columns** | Pointer to [**[]ScalarColumn**](ScalarColumn.md) | List of response columns, each corresponding to an individual formula or query in the request and with values in parallel arrays matching the series list. | [optional] 

## Methods

### NewScalarFormulaResponseAtrributes

`func NewScalarFormulaResponseAtrributes() *ScalarFormulaResponseAtrributes`

NewScalarFormulaResponseAtrributes instantiates a new ScalarFormulaResponseAtrributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewScalarFormulaResponseAtrributesWithDefaults

`func NewScalarFormulaResponseAtrributesWithDefaults() *ScalarFormulaResponseAtrributes`

NewScalarFormulaResponseAtrributesWithDefaults instantiates a new ScalarFormulaResponseAtrributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetColumns

`func (o *ScalarFormulaResponseAtrributes) GetColumns() []ScalarColumn`

GetColumns returns the Columns field if non-nil, zero value otherwise.

### GetColumnsOk

`func (o *ScalarFormulaResponseAtrributes) GetColumnsOk() (*[]ScalarColumn, bool)`

GetColumnsOk returns a tuple with the Columns field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetColumns

`func (o *ScalarFormulaResponseAtrributes) SetColumns(v []ScalarColumn)`

SetColumns sets Columns field to given value.

### HasColumns

`func (o *ScalarFormulaResponseAtrributes) HasColumns() bool`

HasColumns returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


