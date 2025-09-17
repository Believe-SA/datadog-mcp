# MetricAssetDashboardRelationship

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** | The related dashboard&#39;s ID. | [optional] 
**Type** | Pointer to [**MetricDashboardType**](MetricDashboardType.md) |  | [optional] 

## Methods

### NewMetricAssetDashboardRelationship

`func NewMetricAssetDashboardRelationship() *MetricAssetDashboardRelationship`

NewMetricAssetDashboardRelationship instantiates a new MetricAssetDashboardRelationship object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMetricAssetDashboardRelationshipWithDefaults

`func NewMetricAssetDashboardRelationshipWithDefaults() *MetricAssetDashboardRelationship`

NewMetricAssetDashboardRelationshipWithDefaults instantiates a new MetricAssetDashboardRelationship object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *MetricAssetDashboardRelationship) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *MetricAssetDashboardRelationship) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *MetricAssetDashboardRelationship) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *MetricAssetDashboardRelationship) HasId() bool`

HasId returns a boolean if a field has been set.

### GetType

`func (o *MetricAssetDashboardRelationship) GetType() MetricDashboardType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *MetricAssetDashboardRelationship) GetTypeOk() (*MetricDashboardType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *MetricAssetDashboardRelationship) SetType(v MetricDashboardType)`

SetType sets Type field to given value.

### HasType

`func (o *MetricAssetDashboardRelationship) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


