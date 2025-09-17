# BudgetAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CreatedAt** | Pointer to **int64** | The timestamp when the budget was created. | [optional] 
**CreatedBy** | Pointer to **string** | The id of the user that created the budget. | [optional] 
**EndMonth** | Pointer to **int64** | The month when the budget ends. | [optional] 
**Entries** | Pointer to [**[]BudgetEntry**](BudgetEntry.md) | The entries of the budget. | [optional] 
**MetricsQuery** | Pointer to **string** | The cost query used to track against the budget. | [optional] 
**Name** | Pointer to **string** | The name of the budget. | [optional] 
**OrgId** | Pointer to **int64** | The id of the org the budget belongs to. | [optional] 
**StartMonth** | Pointer to **int64** | The month when the budget starts. | [optional] 
**TotalAmount** | Pointer to **float64** | The sum of all budget entries&#39; amounts. | [optional] 
**UpdatedAt** | Pointer to **int64** | The timestamp when the budget was last updated. | [optional] 
**UpdatedBy** | Pointer to **string** | The id of the user that created the budget. | [optional] 

## Methods

### NewBudgetAttributes

`func NewBudgetAttributes() *BudgetAttributes`

NewBudgetAttributes instantiates a new BudgetAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewBudgetAttributesWithDefaults

`func NewBudgetAttributesWithDefaults() *BudgetAttributes`

NewBudgetAttributesWithDefaults instantiates a new BudgetAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCreatedAt

`func (o *BudgetAttributes) GetCreatedAt() int64`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *BudgetAttributes) GetCreatedAtOk() (*int64, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *BudgetAttributes) SetCreatedAt(v int64)`

SetCreatedAt sets CreatedAt field to given value.

### HasCreatedAt

`func (o *BudgetAttributes) HasCreatedAt() bool`

HasCreatedAt returns a boolean if a field has been set.

### GetCreatedBy

`func (o *BudgetAttributes) GetCreatedBy() string`

GetCreatedBy returns the CreatedBy field if non-nil, zero value otherwise.

### GetCreatedByOk

`func (o *BudgetAttributes) GetCreatedByOk() (*string, bool)`

GetCreatedByOk returns a tuple with the CreatedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedBy

`func (o *BudgetAttributes) SetCreatedBy(v string)`

SetCreatedBy sets CreatedBy field to given value.

### HasCreatedBy

`func (o *BudgetAttributes) HasCreatedBy() bool`

HasCreatedBy returns a boolean if a field has been set.

### GetEndMonth

`func (o *BudgetAttributes) GetEndMonth() int64`

GetEndMonth returns the EndMonth field if non-nil, zero value otherwise.

### GetEndMonthOk

`func (o *BudgetAttributes) GetEndMonthOk() (*int64, bool)`

GetEndMonthOk returns a tuple with the EndMonth field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndMonth

`func (o *BudgetAttributes) SetEndMonth(v int64)`

SetEndMonth sets EndMonth field to given value.

### HasEndMonth

`func (o *BudgetAttributes) HasEndMonth() bool`

HasEndMonth returns a boolean if a field has been set.

### GetEntries

`func (o *BudgetAttributes) GetEntries() []BudgetEntry`

GetEntries returns the Entries field if non-nil, zero value otherwise.

### GetEntriesOk

`func (o *BudgetAttributes) GetEntriesOk() (*[]BudgetEntry, bool)`

GetEntriesOk returns a tuple with the Entries field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEntries

`func (o *BudgetAttributes) SetEntries(v []BudgetEntry)`

SetEntries sets Entries field to given value.

### HasEntries

`func (o *BudgetAttributes) HasEntries() bool`

HasEntries returns a boolean if a field has been set.

### GetMetricsQuery

`func (o *BudgetAttributes) GetMetricsQuery() string`

GetMetricsQuery returns the MetricsQuery field if non-nil, zero value otherwise.

### GetMetricsQueryOk

`func (o *BudgetAttributes) GetMetricsQueryOk() (*string, bool)`

GetMetricsQueryOk returns a tuple with the MetricsQuery field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetricsQuery

`func (o *BudgetAttributes) SetMetricsQuery(v string)`

SetMetricsQuery sets MetricsQuery field to given value.

### HasMetricsQuery

`func (o *BudgetAttributes) HasMetricsQuery() bool`

HasMetricsQuery returns a boolean if a field has been set.

### GetName

`func (o *BudgetAttributes) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *BudgetAttributes) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *BudgetAttributes) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *BudgetAttributes) HasName() bool`

HasName returns a boolean if a field has been set.

### GetOrgId

`func (o *BudgetAttributes) GetOrgId() int64`

GetOrgId returns the OrgId field if non-nil, zero value otherwise.

### GetOrgIdOk

`func (o *BudgetAttributes) GetOrgIdOk() (*int64, bool)`

GetOrgIdOk returns a tuple with the OrgId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrgId

`func (o *BudgetAttributes) SetOrgId(v int64)`

SetOrgId sets OrgId field to given value.

### HasOrgId

`func (o *BudgetAttributes) HasOrgId() bool`

HasOrgId returns a boolean if a field has been set.

### GetStartMonth

`func (o *BudgetAttributes) GetStartMonth() int64`

GetStartMonth returns the StartMonth field if non-nil, zero value otherwise.

### GetStartMonthOk

`func (o *BudgetAttributes) GetStartMonthOk() (*int64, bool)`

GetStartMonthOk returns a tuple with the StartMonth field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartMonth

`func (o *BudgetAttributes) SetStartMonth(v int64)`

SetStartMonth sets StartMonth field to given value.

### HasStartMonth

`func (o *BudgetAttributes) HasStartMonth() bool`

HasStartMonth returns a boolean if a field has been set.

### GetTotalAmount

`func (o *BudgetAttributes) GetTotalAmount() float64`

GetTotalAmount returns the TotalAmount field if non-nil, zero value otherwise.

### GetTotalAmountOk

`func (o *BudgetAttributes) GetTotalAmountOk() (*float64, bool)`

GetTotalAmountOk returns a tuple with the TotalAmount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalAmount

`func (o *BudgetAttributes) SetTotalAmount(v float64)`

SetTotalAmount sets TotalAmount field to given value.

### HasTotalAmount

`func (o *BudgetAttributes) HasTotalAmount() bool`

HasTotalAmount returns a boolean if a field has been set.

### GetUpdatedAt

`func (o *BudgetAttributes) GetUpdatedAt() int64`

GetUpdatedAt returns the UpdatedAt field if non-nil, zero value otherwise.

### GetUpdatedAtOk

`func (o *BudgetAttributes) GetUpdatedAtOk() (*int64, bool)`

GetUpdatedAtOk returns a tuple with the UpdatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedAt

`func (o *BudgetAttributes) SetUpdatedAt(v int64)`

SetUpdatedAt sets UpdatedAt field to given value.

### HasUpdatedAt

`func (o *BudgetAttributes) HasUpdatedAt() bool`

HasUpdatedAt returns a boolean if a field has been set.

### GetUpdatedBy

`func (o *BudgetAttributes) GetUpdatedBy() string`

GetUpdatedBy returns the UpdatedBy field if non-nil, zero value otherwise.

### GetUpdatedByOk

`func (o *BudgetAttributes) GetUpdatedByOk() (*string, bool)`

GetUpdatedByOk returns a tuple with the UpdatedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedBy

`func (o *BudgetAttributes) SetUpdatedBy(v string)`

SetUpdatedBy sets UpdatedBy field to given value.

### HasUpdatedBy

`func (o *BudgetAttributes) HasUpdatedBy() bool`

HasUpdatedBy returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


