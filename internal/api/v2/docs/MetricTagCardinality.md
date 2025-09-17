# MetricTagCardinality

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**MetricTagCardinalityAttributes**](MetricTagCardinalityAttributes.md) |  | [optional] 
**Id** | Pointer to **string** | The name of the tag key. | [optional] 
**Type** | Pointer to **string** | This describes the endpoint action. | [optional] [default to "tag_cardinality"]

## Methods

### NewMetricTagCardinality

`func NewMetricTagCardinality() *MetricTagCardinality`

NewMetricTagCardinality instantiates a new MetricTagCardinality object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMetricTagCardinalityWithDefaults

`func NewMetricTagCardinalityWithDefaults() *MetricTagCardinality`

NewMetricTagCardinalityWithDefaults instantiates a new MetricTagCardinality object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *MetricTagCardinality) GetAttributes() MetricTagCardinalityAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *MetricTagCardinality) GetAttributesOk() (*MetricTagCardinalityAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *MetricTagCardinality) SetAttributes(v MetricTagCardinalityAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *MetricTagCardinality) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *MetricTagCardinality) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *MetricTagCardinality) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *MetricTagCardinality) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *MetricTagCardinality) HasId() bool`

HasId returns a boolean if a field has been set.

### GetType

`func (o *MetricTagCardinality) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *MetricTagCardinality) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *MetricTagCardinality) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *MetricTagCardinality) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


