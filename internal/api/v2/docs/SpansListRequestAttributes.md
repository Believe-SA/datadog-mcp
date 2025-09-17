# SpansListRequestAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Filter** | Pointer to [**SpansQueryFilter**](SpansQueryFilter.md) |  | [optional] 
**Options** | Pointer to [**SpansQueryOptions**](SpansQueryOptions.md) |  | [optional] 
**Page** | Pointer to [**SpansListRequestPage**](SpansListRequestPage.md) |  | [optional] 
**Sort** | Pointer to [**SpansSort**](SpansSort.md) |  | [optional] 

## Methods

### NewSpansListRequestAttributes

`func NewSpansListRequestAttributes() *SpansListRequestAttributes`

NewSpansListRequestAttributes instantiates a new SpansListRequestAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSpansListRequestAttributesWithDefaults

`func NewSpansListRequestAttributesWithDefaults() *SpansListRequestAttributes`

NewSpansListRequestAttributesWithDefaults instantiates a new SpansListRequestAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetFilter

`func (o *SpansListRequestAttributes) GetFilter() SpansQueryFilter`

GetFilter returns the Filter field if non-nil, zero value otherwise.

### GetFilterOk

`func (o *SpansListRequestAttributes) GetFilterOk() (*SpansQueryFilter, bool)`

GetFilterOk returns a tuple with the Filter field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilter

`func (o *SpansListRequestAttributes) SetFilter(v SpansQueryFilter)`

SetFilter sets Filter field to given value.

### HasFilter

`func (o *SpansListRequestAttributes) HasFilter() bool`

HasFilter returns a boolean if a field has been set.

### GetOptions

`func (o *SpansListRequestAttributes) GetOptions() SpansQueryOptions`

GetOptions returns the Options field if non-nil, zero value otherwise.

### GetOptionsOk

`func (o *SpansListRequestAttributes) GetOptionsOk() (*SpansQueryOptions, bool)`

GetOptionsOk returns a tuple with the Options field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOptions

`func (o *SpansListRequestAttributes) SetOptions(v SpansQueryOptions)`

SetOptions sets Options field to given value.

### HasOptions

`func (o *SpansListRequestAttributes) HasOptions() bool`

HasOptions returns a boolean if a field has been set.

### GetPage

`func (o *SpansListRequestAttributes) GetPage() SpansListRequestPage`

GetPage returns the Page field if non-nil, zero value otherwise.

### GetPageOk

`func (o *SpansListRequestAttributes) GetPageOk() (*SpansListRequestPage, bool)`

GetPageOk returns a tuple with the Page field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPage

`func (o *SpansListRequestAttributes) SetPage(v SpansListRequestPage)`

SetPage sets Page field to given value.

### HasPage

`func (o *SpansListRequestAttributes) HasPage() bool`

HasPage returns a boolean if a field has been set.

### GetSort

`func (o *SpansListRequestAttributes) GetSort() SpansSort`

GetSort returns the Sort field if non-nil, zero value otherwise.

### GetSortOk

`func (o *SpansListRequestAttributes) GetSortOk() (*SpansSort, bool)`

GetSortOk returns a tuple with the Sort field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSort

`func (o *SpansListRequestAttributes) SetSort(v SpansSort)`

SetSort sets Sort field to given value.

### HasSort

`func (o *SpansListRequestAttributes) HasSort() bool`

HasSort returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


