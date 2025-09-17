# CIAppPipelinesGroupBy

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Facet** | **string** | The name of the facet to use (required). | 
**Histogram** | Pointer to [**CIAppGroupByHistogram**](CIAppGroupByHistogram.md) |  | [optional] 
**Limit** | Pointer to **int64** | The maximum buckets to return for this group-by. | [optional] [default to 10]
**Missing** | Pointer to [**CIAppGroupByMissing**](CIAppGroupByMissing.md) |  | [optional] 
**Sort** | Pointer to [**CIAppAggregateSort**](CIAppAggregateSort.md) |  | [optional] 
**Total** | Pointer to [**CIAppGroupByTotal**](CIAppGroupByTotal.md) |  | [optional] [default to false]

## Methods

### NewCIAppPipelinesGroupBy

`func NewCIAppPipelinesGroupBy(facet string, ) *CIAppPipelinesGroupBy`

NewCIAppPipelinesGroupBy instantiates a new CIAppPipelinesGroupBy object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCIAppPipelinesGroupByWithDefaults

`func NewCIAppPipelinesGroupByWithDefaults() *CIAppPipelinesGroupBy`

NewCIAppPipelinesGroupByWithDefaults instantiates a new CIAppPipelinesGroupBy object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetFacet

`func (o *CIAppPipelinesGroupBy) GetFacet() string`

GetFacet returns the Facet field if non-nil, zero value otherwise.

### GetFacetOk

`func (o *CIAppPipelinesGroupBy) GetFacetOk() (*string, bool)`

GetFacetOk returns a tuple with the Facet field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFacet

`func (o *CIAppPipelinesGroupBy) SetFacet(v string)`

SetFacet sets Facet field to given value.


### GetHistogram

`func (o *CIAppPipelinesGroupBy) GetHistogram() CIAppGroupByHistogram`

GetHistogram returns the Histogram field if non-nil, zero value otherwise.

### GetHistogramOk

`func (o *CIAppPipelinesGroupBy) GetHistogramOk() (*CIAppGroupByHistogram, bool)`

GetHistogramOk returns a tuple with the Histogram field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHistogram

`func (o *CIAppPipelinesGroupBy) SetHistogram(v CIAppGroupByHistogram)`

SetHistogram sets Histogram field to given value.

### HasHistogram

`func (o *CIAppPipelinesGroupBy) HasHistogram() bool`

HasHistogram returns a boolean if a field has been set.

### GetLimit

`func (o *CIAppPipelinesGroupBy) GetLimit() int64`

GetLimit returns the Limit field if non-nil, zero value otherwise.

### GetLimitOk

`func (o *CIAppPipelinesGroupBy) GetLimitOk() (*int64, bool)`

GetLimitOk returns a tuple with the Limit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLimit

`func (o *CIAppPipelinesGroupBy) SetLimit(v int64)`

SetLimit sets Limit field to given value.

### HasLimit

`func (o *CIAppPipelinesGroupBy) HasLimit() bool`

HasLimit returns a boolean if a field has been set.

### GetMissing

`func (o *CIAppPipelinesGroupBy) GetMissing() CIAppGroupByMissing`

GetMissing returns the Missing field if non-nil, zero value otherwise.

### GetMissingOk

`func (o *CIAppPipelinesGroupBy) GetMissingOk() (*CIAppGroupByMissing, bool)`

GetMissingOk returns a tuple with the Missing field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMissing

`func (o *CIAppPipelinesGroupBy) SetMissing(v CIAppGroupByMissing)`

SetMissing sets Missing field to given value.

### HasMissing

`func (o *CIAppPipelinesGroupBy) HasMissing() bool`

HasMissing returns a boolean if a field has been set.

### GetSort

`func (o *CIAppPipelinesGroupBy) GetSort() CIAppAggregateSort`

GetSort returns the Sort field if non-nil, zero value otherwise.

### GetSortOk

`func (o *CIAppPipelinesGroupBy) GetSortOk() (*CIAppAggregateSort, bool)`

GetSortOk returns a tuple with the Sort field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSort

`func (o *CIAppPipelinesGroupBy) SetSort(v CIAppAggregateSort)`

SetSort sets Sort field to given value.

### HasSort

`func (o *CIAppPipelinesGroupBy) HasSort() bool`

HasSort returns a boolean if a field has been set.

### GetTotal

`func (o *CIAppPipelinesGroupBy) GetTotal() CIAppGroupByTotal`

GetTotal returns the Total field if non-nil, zero value otherwise.

### GetTotalOk

`func (o *CIAppPipelinesGroupBy) GetTotalOk() (*CIAppGroupByTotal, bool)`

GetTotalOk returns a tuple with the Total field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotal

`func (o *CIAppPipelinesGroupBy) SetTotal(v CIAppGroupByTotal)`

SetTotal sets Total field to given value.

### HasTotal

`func (o *CIAppPipelinesGroupBy) HasTotal() bool`

HasTotal returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


