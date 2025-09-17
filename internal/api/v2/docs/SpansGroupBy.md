# SpansGroupBy

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Facet** | **string** | The name of the facet to use (required). | 
**Histogram** | Pointer to [**SpansGroupByHistogram**](SpansGroupByHistogram.md) |  | [optional] 
**Limit** | Pointer to **int64** | The maximum buckets to return for this group by. | [optional] [default to 10]
**Missing** | Pointer to [**SpansGroupByMissing**](SpansGroupByMissing.md) |  | [optional] 
**Sort** | Pointer to [**SpansAggregateSort**](SpansAggregateSort.md) |  | [optional] 
**Total** | Pointer to [**SpansGroupByTotal**](SpansGroupByTotal.md) |  | [optional] [default to false]

## Methods

### NewSpansGroupBy

`func NewSpansGroupBy(facet string, ) *SpansGroupBy`

NewSpansGroupBy instantiates a new SpansGroupBy object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSpansGroupByWithDefaults

`func NewSpansGroupByWithDefaults() *SpansGroupBy`

NewSpansGroupByWithDefaults instantiates a new SpansGroupBy object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetFacet

`func (o *SpansGroupBy) GetFacet() string`

GetFacet returns the Facet field if non-nil, zero value otherwise.

### GetFacetOk

`func (o *SpansGroupBy) GetFacetOk() (*string, bool)`

GetFacetOk returns a tuple with the Facet field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFacet

`func (o *SpansGroupBy) SetFacet(v string)`

SetFacet sets Facet field to given value.


### GetHistogram

`func (o *SpansGroupBy) GetHistogram() SpansGroupByHistogram`

GetHistogram returns the Histogram field if non-nil, zero value otherwise.

### GetHistogramOk

`func (o *SpansGroupBy) GetHistogramOk() (*SpansGroupByHistogram, bool)`

GetHistogramOk returns a tuple with the Histogram field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHistogram

`func (o *SpansGroupBy) SetHistogram(v SpansGroupByHistogram)`

SetHistogram sets Histogram field to given value.

### HasHistogram

`func (o *SpansGroupBy) HasHistogram() bool`

HasHistogram returns a boolean if a field has been set.

### GetLimit

`func (o *SpansGroupBy) GetLimit() int64`

GetLimit returns the Limit field if non-nil, zero value otherwise.

### GetLimitOk

`func (o *SpansGroupBy) GetLimitOk() (*int64, bool)`

GetLimitOk returns a tuple with the Limit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLimit

`func (o *SpansGroupBy) SetLimit(v int64)`

SetLimit sets Limit field to given value.

### HasLimit

`func (o *SpansGroupBy) HasLimit() bool`

HasLimit returns a boolean if a field has been set.

### GetMissing

`func (o *SpansGroupBy) GetMissing() SpansGroupByMissing`

GetMissing returns the Missing field if non-nil, zero value otherwise.

### GetMissingOk

`func (o *SpansGroupBy) GetMissingOk() (*SpansGroupByMissing, bool)`

GetMissingOk returns a tuple with the Missing field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMissing

`func (o *SpansGroupBy) SetMissing(v SpansGroupByMissing)`

SetMissing sets Missing field to given value.

### HasMissing

`func (o *SpansGroupBy) HasMissing() bool`

HasMissing returns a boolean if a field has been set.

### GetSort

`func (o *SpansGroupBy) GetSort() SpansAggregateSort`

GetSort returns the Sort field if non-nil, zero value otherwise.

### GetSortOk

`func (o *SpansGroupBy) GetSortOk() (*SpansAggregateSort, bool)`

GetSortOk returns a tuple with the Sort field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSort

`func (o *SpansGroupBy) SetSort(v SpansAggregateSort)`

SetSort sets Sort field to given value.

### HasSort

`func (o *SpansGroupBy) HasSort() bool`

HasSort returns a boolean if a field has been set.

### GetTotal

`func (o *SpansGroupBy) GetTotal() SpansGroupByTotal`

GetTotal returns the Total field if non-nil, zero value otherwise.

### GetTotalOk

`func (o *SpansGroupBy) GetTotalOk() (*SpansGroupByTotal, bool)`

GetTotalOk returns a tuple with the Total field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotal

`func (o *SpansGroupBy) SetTotal(v SpansGroupByTotal)`

SetTotal sets Total field to given value.

### HasTotal

`func (o *SpansGroupBy) HasTotal() bool`

HasTotal returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


