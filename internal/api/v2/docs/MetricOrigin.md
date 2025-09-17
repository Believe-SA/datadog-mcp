# MetricOrigin

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**MetricType** | Pointer to **int32** | The origin metric type code | [optional] [default to 0]
**Product** | Pointer to **int32** | The origin product code | [optional] [default to 0]
**Service** | Pointer to **int32** | The origin service code | [optional] [default to 0]

## Methods

### NewMetricOrigin

`func NewMetricOrigin() *MetricOrigin`

NewMetricOrigin instantiates a new MetricOrigin object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMetricOriginWithDefaults

`func NewMetricOriginWithDefaults() *MetricOrigin`

NewMetricOriginWithDefaults instantiates a new MetricOrigin object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetMetricType

`func (o *MetricOrigin) GetMetricType() int32`

GetMetricType returns the MetricType field if non-nil, zero value otherwise.

### GetMetricTypeOk

`func (o *MetricOrigin) GetMetricTypeOk() (*int32, bool)`

GetMetricTypeOk returns a tuple with the MetricType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetricType

`func (o *MetricOrigin) SetMetricType(v int32)`

SetMetricType sets MetricType field to given value.

### HasMetricType

`func (o *MetricOrigin) HasMetricType() bool`

HasMetricType returns a boolean if a field has been set.

### GetProduct

`func (o *MetricOrigin) GetProduct() int32`

GetProduct returns the Product field if non-nil, zero value otherwise.

### GetProductOk

`func (o *MetricOrigin) GetProductOk() (*int32, bool)`

GetProductOk returns a tuple with the Product field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProduct

`func (o *MetricOrigin) SetProduct(v int32)`

SetProduct sets Product field to given value.

### HasProduct

`func (o *MetricOrigin) HasProduct() bool`

HasProduct returns a boolean if a field has been set.

### GetService

`func (o *MetricOrigin) GetService() int32`

GetService returns the Service field if non-nil, zero value otherwise.

### GetServiceOk

`func (o *MetricOrigin) GetServiceOk() (*int32, bool)`

GetServiceOk returns a tuple with the Service field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetService

`func (o *MetricOrigin) SetService(v int32)`

SetService sets Service field to given value.

### HasService

`func (o *MetricOrigin) HasService() bool`

HasService returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


