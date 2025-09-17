# TimeseriesFormulaRequestAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Formulas** | Pointer to [**[]QueryFormula**](QueryFormula.md) | List of formulas to be calculated and returned as responses. | [optional] 
**From** | **int64** | Start date (inclusive) of the query in milliseconds since the Unix epoch. | 
**Interval** | Pointer to **int64** | A time interval in milliseconds. May be overridden by a larger interval if the query would result in too many points for the specified timeframe. Defaults to a reasonable interval for the given timeframe. | [optional] 
**Queries** | [**[]TimeseriesQuery**](TimeseriesQuery.md) | List of queries to be run and used as inputs to the formulas. | 
**To** | **int64** | End date (exclusive) of the query in milliseconds since the Unix epoch. | 

## Methods

### NewTimeseriesFormulaRequestAttributes

`func NewTimeseriesFormulaRequestAttributes(from int64, queries []TimeseriesQuery, to int64, ) *TimeseriesFormulaRequestAttributes`

NewTimeseriesFormulaRequestAttributes instantiates a new TimeseriesFormulaRequestAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTimeseriesFormulaRequestAttributesWithDefaults

`func NewTimeseriesFormulaRequestAttributesWithDefaults() *TimeseriesFormulaRequestAttributes`

NewTimeseriesFormulaRequestAttributesWithDefaults instantiates a new TimeseriesFormulaRequestAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetFormulas

`func (o *TimeseriesFormulaRequestAttributes) GetFormulas() []QueryFormula`

GetFormulas returns the Formulas field if non-nil, zero value otherwise.

### GetFormulasOk

`func (o *TimeseriesFormulaRequestAttributes) GetFormulasOk() (*[]QueryFormula, bool)`

GetFormulasOk returns a tuple with the Formulas field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFormulas

`func (o *TimeseriesFormulaRequestAttributes) SetFormulas(v []QueryFormula)`

SetFormulas sets Formulas field to given value.

### HasFormulas

`func (o *TimeseriesFormulaRequestAttributes) HasFormulas() bool`

HasFormulas returns a boolean if a field has been set.

### GetFrom

`func (o *TimeseriesFormulaRequestAttributes) GetFrom() int64`

GetFrom returns the From field if non-nil, zero value otherwise.

### GetFromOk

`func (o *TimeseriesFormulaRequestAttributes) GetFromOk() (*int64, bool)`

GetFromOk returns a tuple with the From field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFrom

`func (o *TimeseriesFormulaRequestAttributes) SetFrom(v int64)`

SetFrom sets From field to given value.


### GetInterval

`func (o *TimeseriesFormulaRequestAttributes) GetInterval() int64`

GetInterval returns the Interval field if non-nil, zero value otherwise.

### GetIntervalOk

`func (o *TimeseriesFormulaRequestAttributes) GetIntervalOk() (*int64, bool)`

GetIntervalOk returns a tuple with the Interval field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInterval

`func (o *TimeseriesFormulaRequestAttributes) SetInterval(v int64)`

SetInterval sets Interval field to given value.

### HasInterval

`func (o *TimeseriesFormulaRequestAttributes) HasInterval() bool`

HasInterval returns a boolean if a field has been set.

### GetQueries

`func (o *TimeseriesFormulaRequestAttributes) GetQueries() []TimeseriesQuery`

GetQueries returns the Queries field if non-nil, zero value otherwise.

### GetQueriesOk

`func (o *TimeseriesFormulaRequestAttributes) GetQueriesOk() (*[]TimeseriesQuery, bool)`

GetQueriesOk returns a tuple with the Queries field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQueries

`func (o *TimeseriesFormulaRequestAttributes) SetQueries(v []TimeseriesQuery)`

SetQueries sets Queries field to given value.


### GetTo

`func (o *TimeseriesFormulaRequestAttributes) GetTo() int64`

GetTo returns the To field if non-nil, zero value otherwise.

### GetToOk

`func (o *TimeseriesFormulaRequestAttributes) GetToOk() (*int64, bool)`

GetToOk returns a tuple with the To field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTo

`func (o *TimeseriesFormulaRequestAttributes) SetTo(v int64)`

SetTo sets To field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


