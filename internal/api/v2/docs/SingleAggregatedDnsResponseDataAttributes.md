# SingleAggregatedDnsResponseDataAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**GroupBys** | Pointer to [**[]SingleAggregatedDnsResponseDataAttributesGroupByItems**](SingleAggregatedDnsResponseDataAttributesGroupByItems.md) | The key, value pairs for each group by. | [optional] 
**Metrics** | Pointer to [**[]SingleAggregatedDnsResponseDataAttributesMetricsItems**](SingleAggregatedDnsResponseDataAttributesMetricsItems.md) | Metrics associated with an aggregated DNS flow. | [optional] 

## Methods

### NewSingleAggregatedDnsResponseDataAttributes

`func NewSingleAggregatedDnsResponseDataAttributes() *SingleAggregatedDnsResponseDataAttributes`

NewSingleAggregatedDnsResponseDataAttributes instantiates a new SingleAggregatedDnsResponseDataAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSingleAggregatedDnsResponseDataAttributesWithDefaults

`func NewSingleAggregatedDnsResponseDataAttributesWithDefaults() *SingleAggregatedDnsResponseDataAttributes`

NewSingleAggregatedDnsResponseDataAttributesWithDefaults instantiates a new SingleAggregatedDnsResponseDataAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetGroupBys

`func (o *SingleAggregatedDnsResponseDataAttributes) GetGroupBys() []SingleAggregatedDnsResponseDataAttributesGroupByItems`

GetGroupBys returns the GroupBys field if non-nil, zero value otherwise.

### GetGroupBysOk

`func (o *SingleAggregatedDnsResponseDataAttributes) GetGroupBysOk() (*[]SingleAggregatedDnsResponseDataAttributesGroupByItems, bool)`

GetGroupBysOk returns a tuple with the GroupBys field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGroupBys

`func (o *SingleAggregatedDnsResponseDataAttributes) SetGroupBys(v []SingleAggregatedDnsResponseDataAttributesGroupByItems)`

SetGroupBys sets GroupBys field to given value.

### HasGroupBys

`func (o *SingleAggregatedDnsResponseDataAttributes) HasGroupBys() bool`

HasGroupBys returns a boolean if a field has been set.

### GetMetrics

`func (o *SingleAggregatedDnsResponseDataAttributes) GetMetrics() []SingleAggregatedDnsResponseDataAttributesMetricsItems`

GetMetrics returns the Metrics field if non-nil, zero value otherwise.

### GetMetricsOk

`func (o *SingleAggregatedDnsResponseDataAttributes) GetMetricsOk() (*[]SingleAggregatedDnsResponseDataAttributesMetricsItems, bool)`

GetMetricsOk returns a tuple with the Metrics field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetrics

`func (o *SingleAggregatedDnsResponseDataAttributes) SetMetrics(v []SingleAggregatedDnsResponseDataAttributesMetricsItems)`

SetMetrics sets Metrics field to given value.

### HasMetrics

`func (o *SingleAggregatedDnsResponseDataAttributes) HasMetrics() bool`

HasMetrics returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


