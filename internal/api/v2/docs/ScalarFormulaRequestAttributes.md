# ScalarFormulaRequestAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Formulas** | Pointer to [**[]QueryFormula**](QueryFormula.md) | List of formulas to be calculated and returned as responses. | [optional] 
**From** | **int64** | Start date (inclusive) of the query in milliseconds since the Unix epoch. | 
**Queries** | [**[]ScalarQuery**](ScalarQuery.md) | List of queries to be run and used as inputs to the formulas. | 
**To** | **int64** | End date (exclusive) of the query in milliseconds since the Unix epoch. | 

## Methods

### NewScalarFormulaRequestAttributes

`func NewScalarFormulaRequestAttributes(from int64, queries []ScalarQuery, to int64, ) *ScalarFormulaRequestAttributes`

NewScalarFormulaRequestAttributes instantiates a new ScalarFormulaRequestAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewScalarFormulaRequestAttributesWithDefaults

`func NewScalarFormulaRequestAttributesWithDefaults() *ScalarFormulaRequestAttributes`

NewScalarFormulaRequestAttributesWithDefaults instantiates a new ScalarFormulaRequestAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetFormulas

`func (o *ScalarFormulaRequestAttributes) GetFormulas() []QueryFormula`

GetFormulas returns the Formulas field if non-nil, zero value otherwise.

### GetFormulasOk

`func (o *ScalarFormulaRequestAttributes) GetFormulasOk() (*[]QueryFormula, bool)`

GetFormulasOk returns a tuple with the Formulas field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFormulas

`func (o *ScalarFormulaRequestAttributes) SetFormulas(v []QueryFormula)`

SetFormulas sets Formulas field to given value.

### HasFormulas

`func (o *ScalarFormulaRequestAttributes) HasFormulas() bool`

HasFormulas returns a boolean if a field has been set.

### GetFrom

`func (o *ScalarFormulaRequestAttributes) GetFrom() int64`

GetFrom returns the From field if non-nil, zero value otherwise.

### GetFromOk

`func (o *ScalarFormulaRequestAttributes) GetFromOk() (*int64, bool)`

GetFromOk returns a tuple with the From field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFrom

`func (o *ScalarFormulaRequestAttributes) SetFrom(v int64)`

SetFrom sets From field to given value.


### GetQueries

`func (o *ScalarFormulaRequestAttributes) GetQueries() []ScalarQuery`

GetQueries returns the Queries field if non-nil, zero value otherwise.

### GetQueriesOk

`func (o *ScalarFormulaRequestAttributes) GetQueriesOk() (*[]ScalarQuery, bool)`

GetQueriesOk returns a tuple with the Queries field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQueries

`func (o *ScalarFormulaRequestAttributes) SetQueries(v []ScalarQuery)`

SetQueries sets Queries field to given value.


### GetTo

`func (o *ScalarFormulaRequestAttributes) GetTo() int64`

GetTo returns the To field if non-nil, zero value otherwise.

### GetToOk

`func (o *ScalarFormulaRequestAttributes) GetToOk() (*int64, bool)`

GetToOk returns a tuple with the To field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTo

`func (o *ScalarFormulaRequestAttributes) SetTo(v int64)`

SetTo sets To field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


