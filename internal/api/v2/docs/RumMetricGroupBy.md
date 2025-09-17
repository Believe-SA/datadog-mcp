# RumMetricGroupBy

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Path** | **string** | The path to the value the rum-based metric will be aggregated over. | 
**TagName** | Pointer to **string** | Eventual name of the tag that gets created. By default, &#x60;path&#x60; is used as the tag name. | [optional] 

## Methods

### NewRumMetricGroupBy

`func NewRumMetricGroupBy(path string, ) *RumMetricGroupBy`

NewRumMetricGroupBy instantiates a new RumMetricGroupBy object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRumMetricGroupByWithDefaults

`func NewRumMetricGroupByWithDefaults() *RumMetricGroupBy`

NewRumMetricGroupByWithDefaults instantiates a new RumMetricGroupBy object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetPath

`func (o *RumMetricGroupBy) GetPath() string`

GetPath returns the Path field if non-nil, zero value otherwise.

### GetPathOk

`func (o *RumMetricGroupBy) GetPathOk() (*string, bool)`

GetPathOk returns a tuple with the Path field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPath

`func (o *RumMetricGroupBy) SetPath(v string)`

SetPath sets Path field to given value.


### GetTagName

`func (o *RumMetricGroupBy) GetTagName() string`

GetTagName returns the TagName field if non-nil, zero value otherwise.

### GetTagNameOk

`func (o *RumMetricGroupBy) GetTagNameOk() (*string, bool)`

GetTagNameOk returns a tuple with the TagName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTagName

`func (o *RumMetricGroupBy) SetTagName(v string)`

SetTagName sets TagName field to given value.

### HasTagName

`func (o *RumMetricGroupBy) HasTagName() bool`

HasTagName returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


