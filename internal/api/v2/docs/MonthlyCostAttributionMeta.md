# MonthlyCostAttributionMeta

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Aggregates** | Pointer to [**[]CostAttributionAggregatesBody**](CostAttributionAggregatesBody.md) | An array of available aggregates. | [optional] 
**Pagination** | Pointer to [**MonthlyCostAttributionPagination**](MonthlyCostAttributionPagination.md) |  | [optional] 

## Methods

### NewMonthlyCostAttributionMeta

`func NewMonthlyCostAttributionMeta() *MonthlyCostAttributionMeta`

NewMonthlyCostAttributionMeta instantiates a new MonthlyCostAttributionMeta object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMonthlyCostAttributionMetaWithDefaults

`func NewMonthlyCostAttributionMetaWithDefaults() *MonthlyCostAttributionMeta`

NewMonthlyCostAttributionMetaWithDefaults instantiates a new MonthlyCostAttributionMeta object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAggregates

`func (o *MonthlyCostAttributionMeta) GetAggregates() []CostAttributionAggregatesBody`

GetAggregates returns the Aggregates field if non-nil, zero value otherwise.

### GetAggregatesOk

`func (o *MonthlyCostAttributionMeta) GetAggregatesOk() (*[]CostAttributionAggregatesBody, bool)`

GetAggregatesOk returns a tuple with the Aggregates field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAggregates

`func (o *MonthlyCostAttributionMeta) SetAggregates(v []CostAttributionAggregatesBody)`

SetAggregates sets Aggregates field to given value.

### HasAggregates

`func (o *MonthlyCostAttributionMeta) HasAggregates() bool`

HasAggregates returns a boolean if a field has been set.

### GetPagination

`func (o *MonthlyCostAttributionMeta) GetPagination() MonthlyCostAttributionPagination`

GetPagination returns the Pagination field if non-nil, zero value otherwise.

### GetPaginationOk

`func (o *MonthlyCostAttributionMeta) GetPaginationOk() (*MonthlyCostAttributionPagination, bool)`

GetPaginationOk returns a tuple with the Pagination field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPagination

`func (o *MonthlyCostAttributionMeta) SetPagination(v MonthlyCostAttributionPagination)`

SetPagination sets Pagination field to given value.

### HasPagination

`func (o *MonthlyCostAttributionMeta) HasPagination() bool`

HasPagination returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


