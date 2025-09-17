# BudgetEntry

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Amount** | Pointer to **float64** | The &#x60;amount&#x60; of the budget entry. | [optional] 
**Month** | Pointer to **int64** | The &#x60;month&#x60; of the budget entry. | [optional] 
**TagFilters** | Pointer to [**[]TagFilter**](TagFilter.md) | The &#x60;tag_filters&#x60; of the budget entry. | [optional] 

## Methods

### NewBudgetEntry

`func NewBudgetEntry() *BudgetEntry`

NewBudgetEntry instantiates a new BudgetEntry object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewBudgetEntryWithDefaults

`func NewBudgetEntryWithDefaults() *BudgetEntry`

NewBudgetEntryWithDefaults instantiates a new BudgetEntry object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAmount

`func (o *BudgetEntry) GetAmount() float64`

GetAmount returns the Amount field if non-nil, zero value otherwise.

### GetAmountOk

`func (o *BudgetEntry) GetAmountOk() (*float64, bool)`

GetAmountOk returns a tuple with the Amount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAmount

`func (o *BudgetEntry) SetAmount(v float64)`

SetAmount sets Amount field to given value.

### HasAmount

`func (o *BudgetEntry) HasAmount() bool`

HasAmount returns a boolean if a field has been set.

### GetMonth

`func (o *BudgetEntry) GetMonth() int64`

GetMonth returns the Month field if non-nil, zero value otherwise.

### GetMonthOk

`func (o *BudgetEntry) GetMonthOk() (*int64, bool)`

GetMonthOk returns a tuple with the Month field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMonth

`func (o *BudgetEntry) SetMonth(v int64)`

SetMonth sets Month field to given value.

### HasMonth

`func (o *BudgetEntry) HasMonth() bool`

HasMonth returns a boolean if a field has been set.

### GetTagFilters

`func (o *BudgetEntry) GetTagFilters() []TagFilter`

GetTagFilters returns the TagFilters field if non-nil, zero value otherwise.

### GetTagFiltersOk

`func (o *BudgetEntry) GetTagFiltersOk() (*[]TagFilter, bool)`

GetTagFiltersOk returns a tuple with the TagFilters field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTagFilters

`func (o *BudgetEntry) SetTagFilters(v []TagFilter)`

SetTagFilters sets TagFilters field to given value.

### HasTagFilters

`func (o *BudgetEntry) HasTagFilters() bool`

HasTagFilters returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


