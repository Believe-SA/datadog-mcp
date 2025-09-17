# CSMAgentsMetadata

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**PageIndex** | Pointer to **int64** | The index of the current page in the paginated results. | [optional] 
**PageSize** | Pointer to **int64** | The number of items per page in the paginated results. | [optional] 
**TotalFiltered** | Pointer to **int64** | Total number of items that match the filter criteria. | [optional] 

## Methods

### NewCSMAgentsMetadata

`func NewCSMAgentsMetadata() *CSMAgentsMetadata`

NewCSMAgentsMetadata instantiates a new CSMAgentsMetadata object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCSMAgentsMetadataWithDefaults

`func NewCSMAgentsMetadataWithDefaults() *CSMAgentsMetadata`

NewCSMAgentsMetadataWithDefaults instantiates a new CSMAgentsMetadata object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetPageIndex

`func (o *CSMAgentsMetadata) GetPageIndex() int64`

GetPageIndex returns the PageIndex field if non-nil, zero value otherwise.

### GetPageIndexOk

`func (o *CSMAgentsMetadata) GetPageIndexOk() (*int64, bool)`

GetPageIndexOk returns a tuple with the PageIndex field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPageIndex

`func (o *CSMAgentsMetadata) SetPageIndex(v int64)`

SetPageIndex sets PageIndex field to given value.

### HasPageIndex

`func (o *CSMAgentsMetadata) HasPageIndex() bool`

HasPageIndex returns a boolean if a field has been set.

### GetPageSize

`func (o *CSMAgentsMetadata) GetPageSize() int64`

GetPageSize returns the PageSize field if non-nil, zero value otherwise.

### GetPageSizeOk

`func (o *CSMAgentsMetadata) GetPageSizeOk() (*int64, bool)`

GetPageSizeOk returns a tuple with the PageSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPageSize

`func (o *CSMAgentsMetadata) SetPageSize(v int64)`

SetPageSize sets PageSize field to given value.

### HasPageSize

`func (o *CSMAgentsMetadata) HasPageSize() bool`

HasPageSize returns a boolean if a field has been set.

### GetTotalFiltered

`func (o *CSMAgentsMetadata) GetTotalFiltered() int64`

GetTotalFiltered returns the TotalFiltered field if non-nil, zero value otherwise.

### GetTotalFilteredOk

`func (o *CSMAgentsMetadata) GetTotalFilteredOk() (*int64, bool)`

GetTotalFilteredOk returns a tuple with the TotalFiltered field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalFiltered

`func (o *CSMAgentsMetadata) SetTotalFiltered(v int64)`

SetTotalFiltered sets TotalFiltered field to given value.

### HasTotalFiltered

`func (o *CSMAgentsMetadata) HasTotalFiltered() bool`

HasTotalFiltered returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


