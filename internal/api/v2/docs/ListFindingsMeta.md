# ListFindingsMeta

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Page** | Pointer to [**ListFindingsPage**](ListFindingsPage.md) |  | [optional] 
**SnapshotTimestamp** | Pointer to **int64** | The point in time corresponding to the listed findings. | [optional] 

## Methods

### NewListFindingsMeta

`func NewListFindingsMeta() *ListFindingsMeta`

NewListFindingsMeta instantiates a new ListFindingsMeta object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewListFindingsMetaWithDefaults

`func NewListFindingsMetaWithDefaults() *ListFindingsMeta`

NewListFindingsMetaWithDefaults instantiates a new ListFindingsMeta object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetPage

`func (o *ListFindingsMeta) GetPage() ListFindingsPage`

GetPage returns the Page field if non-nil, zero value otherwise.

### GetPageOk

`func (o *ListFindingsMeta) GetPageOk() (*ListFindingsPage, bool)`

GetPageOk returns a tuple with the Page field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPage

`func (o *ListFindingsMeta) SetPage(v ListFindingsPage)`

SetPage sets Page field to given value.

### HasPage

`func (o *ListFindingsMeta) HasPage() bool`

HasPage returns a boolean if a field has been set.

### GetSnapshotTimestamp

`func (o *ListFindingsMeta) GetSnapshotTimestamp() int64`

GetSnapshotTimestamp returns the SnapshotTimestamp field if non-nil, zero value otherwise.

### GetSnapshotTimestampOk

`func (o *ListFindingsMeta) GetSnapshotTimestampOk() (*int64, bool)`

GetSnapshotTimestampOk returns a tuple with the SnapshotTimestamp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSnapshotTimestamp

`func (o *ListFindingsMeta) SetSnapshotTimestamp(v int64)`

SetSnapshotTimestamp sets SnapshotTimestamp field to given value.

### HasSnapshotTimestamp

`func (o *ListFindingsMeta) HasSnapshotTimestamp() bool`

HasSnapshotTimestamp returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


