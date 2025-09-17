# RUMAggregateRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Compute** | Pointer to [**[]RUMCompute**](RUMCompute.md) | The list of metrics or timeseries to compute for the retrieved buckets. | [optional] 
**Filter** | Pointer to [**RUMQueryFilter**](RUMQueryFilter.md) |  | [optional] 
**GroupBy** | Pointer to [**[]RUMGroupBy**](RUMGroupBy.md) | The rules for the group by. | [optional] 
**Options** | Pointer to [**RUMQueryOptions**](RUMQueryOptions.md) |  | [optional] 
**Page** | Pointer to [**RUMQueryPageOptions**](RUMQueryPageOptions.md) |  | [optional] 

## Methods

### NewRUMAggregateRequest

`func NewRUMAggregateRequest() *RUMAggregateRequest`

NewRUMAggregateRequest instantiates a new RUMAggregateRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRUMAggregateRequestWithDefaults

`func NewRUMAggregateRequestWithDefaults() *RUMAggregateRequest`

NewRUMAggregateRequestWithDefaults instantiates a new RUMAggregateRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCompute

`func (o *RUMAggregateRequest) GetCompute() []RUMCompute`

GetCompute returns the Compute field if non-nil, zero value otherwise.

### GetComputeOk

`func (o *RUMAggregateRequest) GetComputeOk() (*[]RUMCompute, bool)`

GetComputeOk returns a tuple with the Compute field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCompute

`func (o *RUMAggregateRequest) SetCompute(v []RUMCompute)`

SetCompute sets Compute field to given value.

### HasCompute

`func (o *RUMAggregateRequest) HasCompute() bool`

HasCompute returns a boolean if a field has been set.

### GetFilter

`func (o *RUMAggregateRequest) GetFilter() RUMQueryFilter`

GetFilter returns the Filter field if non-nil, zero value otherwise.

### GetFilterOk

`func (o *RUMAggregateRequest) GetFilterOk() (*RUMQueryFilter, bool)`

GetFilterOk returns a tuple with the Filter field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilter

`func (o *RUMAggregateRequest) SetFilter(v RUMQueryFilter)`

SetFilter sets Filter field to given value.

### HasFilter

`func (o *RUMAggregateRequest) HasFilter() bool`

HasFilter returns a boolean if a field has been set.

### GetGroupBy

`func (o *RUMAggregateRequest) GetGroupBy() []RUMGroupBy`

GetGroupBy returns the GroupBy field if non-nil, zero value otherwise.

### GetGroupByOk

`func (o *RUMAggregateRequest) GetGroupByOk() (*[]RUMGroupBy, bool)`

GetGroupByOk returns a tuple with the GroupBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGroupBy

`func (o *RUMAggregateRequest) SetGroupBy(v []RUMGroupBy)`

SetGroupBy sets GroupBy field to given value.

### HasGroupBy

`func (o *RUMAggregateRequest) HasGroupBy() bool`

HasGroupBy returns a boolean if a field has been set.

### GetOptions

`func (o *RUMAggregateRequest) GetOptions() RUMQueryOptions`

GetOptions returns the Options field if non-nil, zero value otherwise.

### GetOptionsOk

`func (o *RUMAggregateRequest) GetOptionsOk() (*RUMQueryOptions, bool)`

GetOptionsOk returns a tuple with the Options field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOptions

`func (o *RUMAggregateRequest) SetOptions(v RUMQueryOptions)`

SetOptions sets Options field to given value.

### HasOptions

`func (o *RUMAggregateRequest) HasOptions() bool`

HasOptions returns a boolean if a field has been set.

### GetPage

`func (o *RUMAggregateRequest) GetPage() RUMQueryPageOptions`

GetPage returns the Page field if non-nil, zero value otherwise.

### GetPageOk

`func (o *RUMAggregateRequest) GetPageOk() (*RUMQueryPageOptions, bool)`

GetPageOk returns a tuple with the Page field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPage

`func (o *RUMAggregateRequest) SetPage(v RUMQueryPageOptions)`

SetPage sets Page field to given value.

### HasPage

`func (o *RUMAggregateRequest) HasPage() bool`

HasPage returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


