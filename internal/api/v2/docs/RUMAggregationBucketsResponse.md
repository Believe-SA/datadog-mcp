# RUMAggregationBucketsResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Buckets** | Pointer to [**[]RUMBucketResponse**](RUMBucketResponse.md) | The list of matching buckets, one item per bucket. | [optional] 

## Methods

### NewRUMAggregationBucketsResponse

`func NewRUMAggregationBucketsResponse() *RUMAggregationBucketsResponse`

NewRUMAggregationBucketsResponse instantiates a new RUMAggregationBucketsResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRUMAggregationBucketsResponseWithDefaults

`func NewRUMAggregationBucketsResponseWithDefaults() *RUMAggregationBucketsResponse`

NewRUMAggregationBucketsResponseWithDefaults instantiates a new RUMAggregationBucketsResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetBuckets

`func (o *RUMAggregationBucketsResponse) GetBuckets() []RUMBucketResponse`

GetBuckets returns the Buckets field if non-nil, zero value otherwise.

### GetBucketsOk

`func (o *RUMAggregationBucketsResponse) GetBucketsOk() (*[]RUMBucketResponse, bool)`

GetBucketsOk returns a tuple with the Buckets field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBuckets

`func (o *RUMAggregationBucketsResponse) SetBuckets(v []RUMBucketResponse)`

SetBuckets sets Buckets field to given value.

### HasBuckets

`func (o *RUMAggregationBucketsResponse) HasBuckets() bool`

HasBuckets returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


