# EventsListRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Filter** | Pointer to [**EventsQueryFilter**](EventsQueryFilter.md) |  | [optional] 
**Options** | Pointer to [**EventsQueryOptions**](EventsQueryOptions.md) |  | [optional] 
**Page** | Pointer to [**EventsRequestPage**](EventsRequestPage.md) |  | [optional] 
**Sort** | Pointer to [**EventsSort**](EventsSort.md) |  | [optional] 

## Methods

### NewEventsListRequest

`func NewEventsListRequest() *EventsListRequest`

NewEventsListRequest instantiates a new EventsListRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEventsListRequestWithDefaults

`func NewEventsListRequestWithDefaults() *EventsListRequest`

NewEventsListRequestWithDefaults instantiates a new EventsListRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetFilter

`func (o *EventsListRequest) GetFilter() EventsQueryFilter`

GetFilter returns the Filter field if non-nil, zero value otherwise.

### GetFilterOk

`func (o *EventsListRequest) GetFilterOk() (*EventsQueryFilter, bool)`

GetFilterOk returns a tuple with the Filter field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilter

`func (o *EventsListRequest) SetFilter(v EventsQueryFilter)`

SetFilter sets Filter field to given value.

### HasFilter

`func (o *EventsListRequest) HasFilter() bool`

HasFilter returns a boolean if a field has been set.

### GetOptions

`func (o *EventsListRequest) GetOptions() EventsQueryOptions`

GetOptions returns the Options field if non-nil, zero value otherwise.

### GetOptionsOk

`func (o *EventsListRequest) GetOptionsOk() (*EventsQueryOptions, bool)`

GetOptionsOk returns a tuple with the Options field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOptions

`func (o *EventsListRequest) SetOptions(v EventsQueryOptions)`

SetOptions sets Options field to given value.

### HasOptions

`func (o *EventsListRequest) HasOptions() bool`

HasOptions returns a boolean if a field has been set.

### GetPage

`func (o *EventsListRequest) GetPage() EventsRequestPage`

GetPage returns the Page field if non-nil, zero value otherwise.

### GetPageOk

`func (o *EventsListRequest) GetPageOk() (*EventsRequestPage, bool)`

GetPageOk returns a tuple with the Page field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPage

`func (o *EventsListRequest) SetPage(v EventsRequestPage)`

SetPage sets Page field to given value.

### HasPage

`func (o *EventsListRequest) HasPage() bool`

HasPage returns a boolean if a field has been set.

### GetSort

`func (o *EventsListRequest) GetSort() EventsSort`

GetSort returns the Sort field if non-nil, zero value otherwise.

### GetSortOk

`func (o *EventsListRequest) GetSortOk() (*EventsSort, bool)`

GetSortOk returns a tuple with the Sort field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSort

`func (o *EventsListRequest) SetSort(v EventsSort)`

SetSort sets Sort field to given value.

### HasSort

`func (o *EventsListRequest) HasSort() bool`

HasSort returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


