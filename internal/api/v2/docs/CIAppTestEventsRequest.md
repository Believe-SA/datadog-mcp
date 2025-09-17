# CIAppTestEventsRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Filter** | Pointer to [**CIAppTestsQueryFilter**](CIAppTestsQueryFilter.md) |  | [optional] 
**Options** | Pointer to [**CIAppQueryOptions**](CIAppQueryOptions.md) |  | [optional] 
**Page** | Pointer to [**CIAppQueryPageOptions**](CIAppQueryPageOptions.md) |  | [optional] 
**Sort** | Pointer to [**CIAppSort**](CIAppSort.md) |  | [optional] 

## Methods

### NewCIAppTestEventsRequest

`func NewCIAppTestEventsRequest() *CIAppTestEventsRequest`

NewCIAppTestEventsRequest instantiates a new CIAppTestEventsRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCIAppTestEventsRequestWithDefaults

`func NewCIAppTestEventsRequestWithDefaults() *CIAppTestEventsRequest`

NewCIAppTestEventsRequestWithDefaults instantiates a new CIAppTestEventsRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetFilter

`func (o *CIAppTestEventsRequest) GetFilter() CIAppTestsQueryFilter`

GetFilter returns the Filter field if non-nil, zero value otherwise.

### GetFilterOk

`func (o *CIAppTestEventsRequest) GetFilterOk() (*CIAppTestsQueryFilter, bool)`

GetFilterOk returns a tuple with the Filter field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilter

`func (o *CIAppTestEventsRequest) SetFilter(v CIAppTestsQueryFilter)`

SetFilter sets Filter field to given value.

### HasFilter

`func (o *CIAppTestEventsRequest) HasFilter() bool`

HasFilter returns a boolean if a field has been set.

### GetOptions

`func (o *CIAppTestEventsRequest) GetOptions() CIAppQueryOptions`

GetOptions returns the Options field if non-nil, zero value otherwise.

### GetOptionsOk

`func (o *CIAppTestEventsRequest) GetOptionsOk() (*CIAppQueryOptions, bool)`

GetOptionsOk returns a tuple with the Options field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOptions

`func (o *CIAppTestEventsRequest) SetOptions(v CIAppQueryOptions)`

SetOptions sets Options field to given value.

### HasOptions

`func (o *CIAppTestEventsRequest) HasOptions() bool`

HasOptions returns a boolean if a field has been set.

### GetPage

`func (o *CIAppTestEventsRequest) GetPage() CIAppQueryPageOptions`

GetPage returns the Page field if non-nil, zero value otherwise.

### GetPageOk

`func (o *CIAppTestEventsRequest) GetPageOk() (*CIAppQueryPageOptions, bool)`

GetPageOk returns a tuple with the Page field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPage

`func (o *CIAppTestEventsRequest) SetPage(v CIAppQueryPageOptions)`

SetPage sets Page field to given value.

### HasPage

`func (o *CIAppTestEventsRequest) HasPage() bool`

HasPage returns a boolean if a field has been set.

### GetSort

`func (o *CIAppTestEventsRequest) GetSort() CIAppSort`

GetSort returns the Sort field if non-nil, zero value otherwise.

### GetSortOk

`func (o *CIAppTestEventsRequest) GetSortOk() (*CIAppSort, bool)`

GetSortOk returns a tuple with the Sort field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSort

`func (o *CIAppTestEventsRequest) SetSort(v CIAppSort)`

SetSort sets Sort field to given value.

### HasSort

`func (o *CIAppTestEventsRequest) HasSort() bool`

HasSort returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


