# ListFindingsPage

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Cursor** | Pointer to **string** | The cursor used to paginate requests. | [optional] 
**TotalFilteredCount** | Pointer to **int64** | The total count of findings after the filter has been applied. | [optional] 

## Methods

### NewListFindingsPage

`func NewListFindingsPage() *ListFindingsPage`

NewListFindingsPage instantiates a new ListFindingsPage object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewListFindingsPageWithDefaults

`func NewListFindingsPageWithDefaults() *ListFindingsPage`

NewListFindingsPageWithDefaults instantiates a new ListFindingsPage object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCursor

`func (o *ListFindingsPage) GetCursor() string`

GetCursor returns the Cursor field if non-nil, zero value otherwise.

### GetCursorOk

`func (o *ListFindingsPage) GetCursorOk() (*string, bool)`

GetCursorOk returns a tuple with the Cursor field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCursor

`func (o *ListFindingsPage) SetCursor(v string)`

SetCursor sets Cursor field to given value.

### HasCursor

`func (o *ListFindingsPage) HasCursor() bool`

HasCursor returns a boolean if a field has been set.

### GetTotalFilteredCount

`func (o *ListFindingsPage) GetTotalFilteredCount() int64`

GetTotalFilteredCount returns the TotalFilteredCount field if non-nil, zero value otherwise.

### GetTotalFilteredCountOk

`func (o *ListFindingsPage) GetTotalFilteredCountOk() (*int64, bool)`

GetTotalFilteredCountOk returns a tuple with the TotalFilteredCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalFilteredCount

`func (o *ListFindingsPage) SetTotalFilteredCount(v int64)`

SetTotalFilteredCount sets TotalFilteredCount field to given value.

### HasTotalFilteredCount

`func (o *ListFindingsPage) HasTotalFilteredCount() bool`

HasTotalFilteredCount returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


