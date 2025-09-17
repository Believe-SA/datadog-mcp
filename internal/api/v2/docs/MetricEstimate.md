# MetricEstimate

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**MetricEstimateAttributes**](MetricEstimateAttributes.md) |  | [optional] 
**Id** | Pointer to **string** | The metric name for this resource. | [optional] 
**Type** | Pointer to [**MetricEstimateResourceType**](MetricEstimateResourceType.md) |  | [optional] [default to METRIC_CARDINALITY_ESTIMATE]

## Methods

### NewMetricEstimate

`func NewMetricEstimate() *MetricEstimate`

NewMetricEstimate instantiates a new MetricEstimate object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMetricEstimateWithDefaults

`func NewMetricEstimateWithDefaults() *MetricEstimate`

NewMetricEstimateWithDefaults instantiates a new MetricEstimate object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *MetricEstimate) GetAttributes() MetricEstimateAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *MetricEstimate) GetAttributesOk() (*MetricEstimateAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *MetricEstimate) SetAttributes(v MetricEstimateAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *MetricEstimate) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *MetricEstimate) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *MetricEstimate) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *MetricEstimate) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *MetricEstimate) HasId() bool`

HasId returns a boolean if a field has been set.

### GetType

`func (o *MetricEstimate) GetType() MetricEstimateResourceType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *MetricEstimate) GetTypeOk() (*MetricEstimateResourceType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *MetricEstimate) SetType(v MetricEstimateResourceType)`

SetType sets Type field to given value.

### HasType

`func (o *MetricEstimate) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


