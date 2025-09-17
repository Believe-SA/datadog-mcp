# ListAPIsResponseMetaPagination

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Limit** | Pointer to **int64** | Number of items in the current page. | [optional] 
**Offset** | Pointer to **int64** | Offset for pagination. | [optional] 
**TotalCount** | Pointer to **int64** | Total number of items. | [optional] 

## Methods

### NewListAPIsResponseMetaPagination

`func NewListAPIsResponseMetaPagination() *ListAPIsResponseMetaPagination`

NewListAPIsResponseMetaPagination instantiates a new ListAPIsResponseMetaPagination object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewListAPIsResponseMetaPaginationWithDefaults

`func NewListAPIsResponseMetaPaginationWithDefaults() *ListAPIsResponseMetaPagination`

NewListAPIsResponseMetaPaginationWithDefaults instantiates a new ListAPIsResponseMetaPagination object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetLimit

`func (o *ListAPIsResponseMetaPagination) GetLimit() int64`

GetLimit returns the Limit field if non-nil, zero value otherwise.

### GetLimitOk

`func (o *ListAPIsResponseMetaPagination) GetLimitOk() (*int64, bool)`

GetLimitOk returns a tuple with the Limit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLimit

`func (o *ListAPIsResponseMetaPagination) SetLimit(v int64)`

SetLimit sets Limit field to given value.

### HasLimit

`func (o *ListAPIsResponseMetaPagination) HasLimit() bool`

HasLimit returns a boolean if a field has been set.

### GetOffset

`func (o *ListAPIsResponseMetaPagination) GetOffset() int64`

GetOffset returns the Offset field if non-nil, zero value otherwise.

### GetOffsetOk

`func (o *ListAPIsResponseMetaPagination) GetOffsetOk() (*int64, bool)`

GetOffsetOk returns a tuple with the Offset field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOffset

`func (o *ListAPIsResponseMetaPagination) SetOffset(v int64)`

SetOffset sets Offset field to given value.

### HasOffset

`func (o *ListAPIsResponseMetaPagination) HasOffset() bool`

HasOffset returns a boolean if a field has been set.

### GetTotalCount

`func (o *ListAPIsResponseMetaPagination) GetTotalCount() int64`

GetTotalCount returns the TotalCount field if non-nil, zero value otherwise.

### GetTotalCountOk

`func (o *ListAPIsResponseMetaPagination) GetTotalCountOk() (*int64, bool)`

GetTotalCountOk returns a tuple with the TotalCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalCount

`func (o *ListAPIsResponseMetaPagination) SetTotalCount(v int64)`

SetTotalCount sets TotalCount field to given value.

### HasTotalCount

`func (o *ListAPIsResponseMetaPagination) HasTotalCount() bool`

HasTotalCount returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


