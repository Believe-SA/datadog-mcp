# SpansMetricResponseAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Compute** | Pointer to [**SpansMetricResponseCompute**](SpansMetricResponseCompute.md) |  | [optional] 
**Filter** | Pointer to [**SpansMetricResponseFilter**](SpansMetricResponseFilter.md) |  | [optional] 
**GroupBy** | Pointer to [**[]SpansMetricResponseGroupBy**](SpansMetricResponseGroupBy.md) | The rules for the group by. | [optional] 

## Methods

### NewSpansMetricResponseAttributes

`func NewSpansMetricResponseAttributes() *SpansMetricResponseAttributes`

NewSpansMetricResponseAttributes instantiates a new SpansMetricResponseAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSpansMetricResponseAttributesWithDefaults

`func NewSpansMetricResponseAttributesWithDefaults() *SpansMetricResponseAttributes`

NewSpansMetricResponseAttributesWithDefaults instantiates a new SpansMetricResponseAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCompute

`func (o *SpansMetricResponseAttributes) GetCompute() SpansMetricResponseCompute`

GetCompute returns the Compute field if non-nil, zero value otherwise.

### GetComputeOk

`func (o *SpansMetricResponseAttributes) GetComputeOk() (*SpansMetricResponseCompute, bool)`

GetComputeOk returns a tuple with the Compute field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCompute

`func (o *SpansMetricResponseAttributes) SetCompute(v SpansMetricResponseCompute)`

SetCompute sets Compute field to given value.

### HasCompute

`func (o *SpansMetricResponseAttributes) HasCompute() bool`

HasCompute returns a boolean if a field has been set.

### GetFilter

`func (o *SpansMetricResponseAttributes) GetFilter() SpansMetricResponseFilter`

GetFilter returns the Filter field if non-nil, zero value otherwise.

### GetFilterOk

`func (o *SpansMetricResponseAttributes) GetFilterOk() (*SpansMetricResponseFilter, bool)`

GetFilterOk returns a tuple with the Filter field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilter

`func (o *SpansMetricResponseAttributes) SetFilter(v SpansMetricResponseFilter)`

SetFilter sets Filter field to given value.

### HasFilter

`func (o *SpansMetricResponseAttributes) HasFilter() bool`

HasFilter returns a boolean if a field has been set.

### GetGroupBy

`func (o *SpansMetricResponseAttributes) GetGroupBy() []SpansMetricResponseGroupBy`

GetGroupBy returns the GroupBy field if non-nil, zero value otherwise.

### GetGroupByOk

`func (o *SpansMetricResponseAttributes) GetGroupByOk() (*[]SpansMetricResponseGroupBy, bool)`

GetGroupByOk returns a tuple with the GroupBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGroupBy

`func (o *SpansMetricResponseAttributes) SetGroupBy(v []SpansMetricResponseGroupBy)`

SetGroupBy sets GroupBy field to given value.

### HasGroupBy

`func (o *SpansMetricResponseAttributes) HasGroupBy() bool`

HasGroupBy returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


