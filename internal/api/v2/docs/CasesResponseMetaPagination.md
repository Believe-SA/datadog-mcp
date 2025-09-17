# CasesResponseMetaPagination

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Current** | Pointer to **int64** | Current page number | [optional] 
**Size** | Pointer to **int64** | Number of cases in current page | [optional] 
**Total** | Pointer to **int64** | Total number of pages | [optional] 

## Methods

### NewCasesResponseMetaPagination

`func NewCasesResponseMetaPagination() *CasesResponseMetaPagination`

NewCasesResponseMetaPagination instantiates a new CasesResponseMetaPagination object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCasesResponseMetaPaginationWithDefaults

`func NewCasesResponseMetaPaginationWithDefaults() *CasesResponseMetaPagination`

NewCasesResponseMetaPaginationWithDefaults instantiates a new CasesResponseMetaPagination object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCurrent

`func (o *CasesResponseMetaPagination) GetCurrent() int64`

GetCurrent returns the Current field if non-nil, zero value otherwise.

### GetCurrentOk

`func (o *CasesResponseMetaPagination) GetCurrentOk() (*int64, bool)`

GetCurrentOk returns a tuple with the Current field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrent

`func (o *CasesResponseMetaPagination) SetCurrent(v int64)`

SetCurrent sets Current field to given value.

### HasCurrent

`func (o *CasesResponseMetaPagination) HasCurrent() bool`

HasCurrent returns a boolean if a field has been set.

### GetSize

`func (o *CasesResponseMetaPagination) GetSize() int64`

GetSize returns the Size field if non-nil, zero value otherwise.

### GetSizeOk

`func (o *CasesResponseMetaPagination) GetSizeOk() (*int64, bool)`

GetSizeOk returns a tuple with the Size field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSize

`func (o *CasesResponseMetaPagination) SetSize(v int64)`

SetSize sets Size field to given value.

### HasSize

`func (o *CasesResponseMetaPagination) HasSize() bool`

HasSize returns a boolean if a field has been set.

### GetTotal

`func (o *CasesResponseMetaPagination) GetTotal() int64`

GetTotal returns the Total field if non-nil, zero value otherwise.

### GetTotalOk

`func (o *CasesResponseMetaPagination) GetTotalOk() (*int64, bool)`

GetTotalOk returns a tuple with the Total field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotal

`func (o *CasesResponseMetaPagination) SetTotal(v int64)`

SetTotal sets Total field to given value.

### HasTotal

`func (o *CasesResponseMetaPagination) HasTotal() bool`

HasTotal returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


