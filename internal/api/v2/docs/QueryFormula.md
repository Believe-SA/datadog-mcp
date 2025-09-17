# QueryFormula

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Formula** | **string** | Formula string, referencing one or more queries with their name property. | 
**Limit** | Pointer to [**FormulaLimit**](FormulaLimit.md) |  | [optional] 

## Methods

### NewQueryFormula

`func NewQueryFormula(formula string, ) *QueryFormula`

NewQueryFormula instantiates a new QueryFormula object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewQueryFormulaWithDefaults

`func NewQueryFormulaWithDefaults() *QueryFormula`

NewQueryFormulaWithDefaults instantiates a new QueryFormula object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetFormula

`func (o *QueryFormula) GetFormula() string`

GetFormula returns the Formula field if non-nil, zero value otherwise.

### GetFormulaOk

`func (o *QueryFormula) GetFormulaOk() (*string, bool)`

GetFormulaOk returns a tuple with the Formula field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFormula

`func (o *QueryFormula) SetFormula(v string)`

SetFormula sets Formula field to given value.


### GetLimit

`func (o *QueryFormula) GetLimit() FormulaLimit`

GetLimit returns the Limit field if non-nil, zero value otherwise.

### GetLimitOk

`func (o *QueryFormula) GetLimitOk() (*FormulaLimit, bool)`

GetLimitOk returns a tuple with the Limit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLimit

`func (o *QueryFormula) SetLimit(v FormulaLimit)`

SetLimit sets Limit field to given value.

### HasLimit

`func (o *QueryFormula) HasLimit() bool`

HasLimit returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


