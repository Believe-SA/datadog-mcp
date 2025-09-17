# MetricAssetMonitorRelationship

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** | The related monitor&#39;s ID. | [optional] 
**Type** | Pointer to [**MetricMonitorType**](MetricMonitorType.md) |  | [optional] 

## Methods

### NewMetricAssetMonitorRelationship

`func NewMetricAssetMonitorRelationship() *MetricAssetMonitorRelationship`

NewMetricAssetMonitorRelationship instantiates a new MetricAssetMonitorRelationship object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMetricAssetMonitorRelationshipWithDefaults

`func NewMetricAssetMonitorRelationshipWithDefaults() *MetricAssetMonitorRelationship`

NewMetricAssetMonitorRelationshipWithDefaults instantiates a new MetricAssetMonitorRelationship object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *MetricAssetMonitorRelationship) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *MetricAssetMonitorRelationship) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *MetricAssetMonitorRelationship) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *MetricAssetMonitorRelationship) HasId() bool`

HasId returns a boolean if a field has been set.

### GetType

`func (o *MetricAssetMonitorRelationship) GetType() MetricMonitorType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *MetricAssetMonitorRelationship) GetTypeOk() (*MetricMonitorType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *MetricAssetMonitorRelationship) SetType(v MetricMonitorType)`

SetType sets Type field to given value.

### HasType

`func (o *MetricAssetMonitorRelationship) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


