# MetricDashboardAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Popularity** | Pointer to **float64** | Value from 0 to 5 that ranks popularity of the dashboard. | [optional] 
**Tags** | Pointer to **[]string** | List of tag keys used in the asset. | [optional] 
**Title** | Pointer to **string** | Title of the asset. | [optional] 
**Url** | Pointer to **string** | URL path of the asset. | [optional] 

## Methods

### NewMetricDashboardAttributes

`func NewMetricDashboardAttributes() *MetricDashboardAttributes`

NewMetricDashboardAttributes instantiates a new MetricDashboardAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMetricDashboardAttributesWithDefaults

`func NewMetricDashboardAttributesWithDefaults() *MetricDashboardAttributes`

NewMetricDashboardAttributesWithDefaults instantiates a new MetricDashboardAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetPopularity

`func (o *MetricDashboardAttributes) GetPopularity() float64`

GetPopularity returns the Popularity field if non-nil, zero value otherwise.

### GetPopularityOk

`func (o *MetricDashboardAttributes) GetPopularityOk() (*float64, bool)`

GetPopularityOk returns a tuple with the Popularity field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPopularity

`func (o *MetricDashboardAttributes) SetPopularity(v float64)`

SetPopularity sets Popularity field to given value.

### HasPopularity

`func (o *MetricDashboardAttributes) HasPopularity() bool`

HasPopularity returns a boolean if a field has been set.

### GetTags

`func (o *MetricDashboardAttributes) GetTags() []string`

GetTags returns the Tags field if non-nil, zero value otherwise.

### GetTagsOk

`func (o *MetricDashboardAttributes) GetTagsOk() (*[]string, bool)`

GetTagsOk returns a tuple with the Tags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTags

`func (o *MetricDashboardAttributes) SetTags(v []string)`

SetTags sets Tags field to given value.

### HasTags

`func (o *MetricDashboardAttributes) HasTags() bool`

HasTags returns a boolean if a field has been set.

### GetTitle

`func (o *MetricDashboardAttributes) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *MetricDashboardAttributes) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *MetricDashboardAttributes) SetTitle(v string)`

SetTitle sets Title field to given value.

### HasTitle

`func (o *MetricDashboardAttributes) HasTitle() bool`

HasTitle returns a boolean if a field has been set.

### GetUrl

`func (o *MetricDashboardAttributes) GetUrl() string`

GetUrl returns the Url field if non-nil, zero value otherwise.

### GetUrlOk

`func (o *MetricDashboardAttributes) GetUrlOk() (*string, bool)`

GetUrlOk returns a tuple with the Url field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrl

`func (o *MetricDashboardAttributes) SetUrl(v string)`

SetUrl sets Url field to given value.

### HasUrl

`func (o *MetricDashboardAttributes) HasUrl() bool`

HasUrl returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


