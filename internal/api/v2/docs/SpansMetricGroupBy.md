# SpansMetricGroupBy

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Path** | **string** | The path to the value the span-based metric will be aggregated over. | 
**TagName** | Pointer to **string** | Eventual name of the tag that gets created. By default, the path attribute is used as the tag name. | [optional] 

## Methods

### NewSpansMetricGroupBy

`func NewSpansMetricGroupBy(path string, ) *SpansMetricGroupBy`

NewSpansMetricGroupBy instantiates a new SpansMetricGroupBy object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSpansMetricGroupByWithDefaults

`func NewSpansMetricGroupByWithDefaults() *SpansMetricGroupBy`

NewSpansMetricGroupByWithDefaults instantiates a new SpansMetricGroupBy object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetPath

`func (o *SpansMetricGroupBy) GetPath() string`

GetPath returns the Path field if non-nil, zero value otherwise.

### GetPathOk

`func (o *SpansMetricGroupBy) GetPathOk() (*string, bool)`

GetPathOk returns a tuple with the Path field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPath

`func (o *SpansMetricGroupBy) SetPath(v string)`

SetPath sets Path field to given value.


### GetTagName

`func (o *SpansMetricGroupBy) GetTagName() string`

GetTagName returns the TagName field if non-nil, zero value otherwise.

### GetTagNameOk

`func (o *SpansMetricGroupBy) GetTagNameOk() (*string, bool)`

GetTagNameOk returns a tuple with the TagName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTagName

`func (o *SpansMetricGroupBy) SetTagName(v string)`

SetTagName sets TagName field to given value.

### HasTagName

`func (o *SpansMetricGroupBy) HasTagName() bool`

HasTagName returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


