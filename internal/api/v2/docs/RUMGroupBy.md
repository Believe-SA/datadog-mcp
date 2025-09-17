# RUMGroupBy

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Facet** | **string** | The name of the facet to use (required). | 
**Histogram** | Pointer to [**RUMGroupByHistogram**](RUMGroupByHistogram.md) |  | [optional] 
**Limit** | Pointer to **int64** | The maximum buckets to return for this group-by. | [optional] [default to 10]
**Missing** | Pointer to [**RUMGroupByMissing**](RUMGroupByMissing.md) |  | [optional] 
**Sort** | Pointer to [**RUMAggregateSort**](RUMAggregateSort.md) |  | [optional] 
**Total** | Pointer to [**RUMGroupByTotal**](RUMGroupByTotal.md) |  | [optional] [default to false]

## Methods

### NewRUMGroupBy

`func NewRUMGroupBy(facet string, ) *RUMGroupBy`

NewRUMGroupBy instantiates a new RUMGroupBy object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRUMGroupByWithDefaults

`func NewRUMGroupByWithDefaults() *RUMGroupBy`

NewRUMGroupByWithDefaults instantiates a new RUMGroupBy object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetFacet

`func (o *RUMGroupBy) GetFacet() string`

GetFacet returns the Facet field if non-nil, zero value otherwise.

### GetFacetOk

`func (o *RUMGroupBy) GetFacetOk() (*string, bool)`

GetFacetOk returns a tuple with the Facet field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFacet

`func (o *RUMGroupBy) SetFacet(v string)`

SetFacet sets Facet field to given value.


### GetHistogram

`func (o *RUMGroupBy) GetHistogram() RUMGroupByHistogram`

GetHistogram returns the Histogram field if non-nil, zero value otherwise.

### GetHistogramOk

`func (o *RUMGroupBy) GetHistogramOk() (*RUMGroupByHistogram, bool)`

GetHistogramOk returns a tuple with the Histogram field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHistogram

`func (o *RUMGroupBy) SetHistogram(v RUMGroupByHistogram)`

SetHistogram sets Histogram field to given value.

### HasHistogram

`func (o *RUMGroupBy) HasHistogram() bool`

HasHistogram returns a boolean if a field has been set.

### GetLimit

`func (o *RUMGroupBy) GetLimit() int64`

GetLimit returns the Limit field if non-nil, zero value otherwise.

### GetLimitOk

`func (o *RUMGroupBy) GetLimitOk() (*int64, bool)`

GetLimitOk returns a tuple with the Limit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLimit

`func (o *RUMGroupBy) SetLimit(v int64)`

SetLimit sets Limit field to given value.

### HasLimit

`func (o *RUMGroupBy) HasLimit() bool`

HasLimit returns a boolean if a field has been set.

### GetMissing

`func (o *RUMGroupBy) GetMissing() RUMGroupByMissing`

GetMissing returns the Missing field if non-nil, zero value otherwise.

### GetMissingOk

`func (o *RUMGroupBy) GetMissingOk() (*RUMGroupByMissing, bool)`

GetMissingOk returns a tuple with the Missing field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMissing

`func (o *RUMGroupBy) SetMissing(v RUMGroupByMissing)`

SetMissing sets Missing field to given value.

### HasMissing

`func (o *RUMGroupBy) HasMissing() bool`

HasMissing returns a boolean if a field has been set.

### GetSort

`func (o *RUMGroupBy) GetSort() RUMAggregateSort`

GetSort returns the Sort field if non-nil, zero value otherwise.

### GetSortOk

`func (o *RUMGroupBy) GetSortOk() (*RUMAggregateSort, bool)`

GetSortOk returns a tuple with the Sort field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSort

`func (o *RUMGroupBy) SetSort(v RUMAggregateSort)`

SetSort sets Sort field to given value.

### HasSort

`func (o *RUMGroupBy) HasSort() bool`

HasSort returns a boolean if a field has been set.

### GetTotal

`func (o *RUMGroupBy) GetTotal() RUMGroupByTotal`

GetTotal returns the Total field if non-nil, zero value otherwise.

### GetTotalOk

`func (o *RUMGroupBy) GetTotalOk() (*RUMGroupByTotal, bool)`

GetTotalOk returns a tuple with the Total field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotal

`func (o *RUMGroupBy) SetTotal(v RUMGroupByTotal)`

SetTotal sets Total field to given value.

### HasTotal

`func (o *RUMGroupBy) HasTotal() bool`

HasTotal returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


