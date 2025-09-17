# RumMetricResponseGroupBy

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Path** | Pointer to **string** | The path to the value the rum-based metric will be aggregated over. | [optional] 
**TagName** | Pointer to **string** | Eventual name of the tag that gets created. By default, &#x60;path&#x60; is used as the tag name. | [optional] 

## Methods

### NewRumMetricResponseGroupBy

`func NewRumMetricResponseGroupBy() *RumMetricResponseGroupBy`

NewRumMetricResponseGroupBy instantiates a new RumMetricResponseGroupBy object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRumMetricResponseGroupByWithDefaults

`func NewRumMetricResponseGroupByWithDefaults() *RumMetricResponseGroupBy`

NewRumMetricResponseGroupByWithDefaults instantiates a new RumMetricResponseGroupBy object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetPath

`func (o *RumMetricResponseGroupBy) GetPath() string`

GetPath returns the Path field if non-nil, zero value otherwise.

### GetPathOk

`func (o *RumMetricResponseGroupBy) GetPathOk() (*string, bool)`

GetPathOk returns a tuple with the Path field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPath

`func (o *RumMetricResponseGroupBy) SetPath(v string)`

SetPath sets Path field to given value.

### HasPath

`func (o *RumMetricResponseGroupBy) HasPath() bool`

HasPath returns a boolean if a field has been set.

### GetTagName

`func (o *RumMetricResponseGroupBy) GetTagName() string`

GetTagName returns the TagName field if non-nil, zero value otherwise.

### GetTagNameOk

`func (o *RumMetricResponseGroupBy) GetTagNameOk() (*string, bool)`

GetTagNameOk returns a tuple with the TagName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTagName

`func (o *RumMetricResponseGroupBy) SetTagName(v string)`

SetTagName sets TagName field to given value.

### HasTagName

`func (o *RumMetricResponseGroupBy) HasTagName() bool`

HasTagName returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


