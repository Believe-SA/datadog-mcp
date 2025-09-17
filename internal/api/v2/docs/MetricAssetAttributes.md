# MetricAssetAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Tags** | Pointer to **[]string** | List of tag keys used in the asset. | [optional] 
**Title** | Pointer to **string** | Title of the asset. | [optional] 
**Url** | Pointer to **string** | URL path of the asset. | [optional] 

## Methods

### NewMetricAssetAttributes

`func NewMetricAssetAttributes() *MetricAssetAttributes`

NewMetricAssetAttributes instantiates a new MetricAssetAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMetricAssetAttributesWithDefaults

`func NewMetricAssetAttributesWithDefaults() *MetricAssetAttributes`

NewMetricAssetAttributesWithDefaults instantiates a new MetricAssetAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTags

`func (o *MetricAssetAttributes) GetTags() []string`

GetTags returns the Tags field if non-nil, zero value otherwise.

### GetTagsOk

`func (o *MetricAssetAttributes) GetTagsOk() (*[]string, bool)`

GetTagsOk returns a tuple with the Tags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTags

`func (o *MetricAssetAttributes) SetTags(v []string)`

SetTags sets Tags field to given value.

### HasTags

`func (o *MetricAssetAttributes) HasTags() bool`

HasTags returns a boolean if a field has been set.

### GetTitle

`func (o *MetricAssetAttributes) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *MetricAssetAttributes) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *MetricAssetAttributes) SetTitle(v string)`

SetTitle sets Title field to given value.

### HasTitle

`func (o *MetricAssetAttributes) HasTitle() bool`

HasTitle returns a boolean if a field has been set.

### GetUrl

`func (o *MetricAssetAttributes) GetUrl() string`

GetUrl returns the Url field if non-nil, zero value otherwise.

### GetUrlOk

`func (o *MetricAssetAttributes) GetUrlOk() (*string, bool)`

GetUrlOk returns a tuple with the Url field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrl

`func (o *MetricAssetAttributes) SetUrl(v string)`

SetUrl sets Url field to given value.

### HasUrl

`func (o *MetricAssetAttributes) HasUrl() bool`

HasUrl returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


