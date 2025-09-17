# PowerpacksResponseMetaPagination

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**FirstOffset** | Pointer to **int64** | The first offset. | [optional] 
**LastOffset** | Pointer to **NullableInt64** | The last offset. | [optional] 
**Limit** | Pointer to **int64** | Pagination limit. | [optional] 
**NextOffset** | Pointer to **int64** | The next offset. | [optional] 
**Offset** | Pointer to **int64** | The offset. | [optional] 
**PrevOffset** | Pointer to **int64** | The previous offset. | [optional] 
**Total** | Pointer to **int64** | Total results. | [optional] 
**Type** | Pointer to **string** | Offset type. | [optional] 

## Methods

### NewPowerpacksResponseMetaPagination

`func NewPowerpacksResponseMetaPagination() *PowerpacksResponseMetaPagination`

NewPowerpacksResponseMetaPagination instantiates a new PowerpacksResponseMetaPagination object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPowerpacksResponseMetaPaginationWithDefaults

`func NewPowerpacksResponseMetaPaginationWithDefaults() *PowerpacksResponseMetaPagination`

NewPowerpacksResponseMetaPaginationWithDefaults instantiates a new PowerpacksResponseMetaPagination object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetFirstOffset

`func (o *PowerpacksResponseMetaPagination) GetFirstOffset() int64`

GetFirstOffset returns the FirstOffset field if non-nil, zero value otherwise.

### GetFirstOffsetOk

`func (o *PowerpacksResponseMetaPagination) GetFirstOffsetOk() (*int64, bool)`

GetFirstOffsetOk returns a tuple with the FirstOffset field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFirstOffset

`func (o *PowerpacksResponseMetaPagination) SetFirstOffset(v int64)`

SetFirstOffset sets FirstOffset field to given value.

### HasFirstOffset

`func (o *PowerpacksResponseMetaPagination) HasFirstOffset() bool`

HasFirstOffset returns a boolean if a field has been set.

### GetLastOffset

`func (o *PowerpacksResponseMetaPagination) GetLastOffset() int64`

GetLastOffset returns the LastOffset field if non-nil, zero value otherwise.

### GetLastOffsetOk

`func (o *PowerpacksResponseMetaPagination) GetLastOffsetOk() (*int64, bool)`

GetLastOffsetOk returns a tuple with the LastOffset field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastOffset

`func (o *PowerpacksResponseMetaPagination) SetLastOffset(v int64)`

SetLastOffset sets LastOffset field to given value.

### HasLastOffset

`func (o *PowerpacksResponseMetaPagination) HasLastOffset() bool`

HasLastOffset returns a boolean if a field has been set.

### SetLastOffsetNil

`func (o *PowerpacksResponseMetaPagination) SetLastOffsetNil(b bool)`

 SetLastOffsetNil sets the value for LastOffset to be an explicit nil

### UnsetLastOffset
`func (o *PowerpacksResponseMetaPagination) UnsetLastOffset()`

UnsetLastOffset ensures that no value is present for LastOffset, not even an explicit nil
### GetLimit

`func (o *PowerpacksResponseMetaPagination) GetLimit() int64`

GetLimit returns the Limit field if non-nil, zero value otherwise.

### GetLimitOk

`func (o *PowerpacksResponseMetaPagination) GetLimitOk() (*int64, bool)`

GetLimitOk returns a tuple with the Limit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLimit

`func (o *PowerpacksResponseMetaPagination) SetLimit(v int64)`

SetLimit sets Limit field to given value.

### HasLimit

`func (o *PowerpacksResponseMetaPagination) HasLimit() bool`

HasLimit returns a boolean if a field has been set.

### GetNextOffset

`func (o *PowerpacksResponseMetaPagination) GetNextOffset() int64`

GetNextOffset returns the NextOffset field if non-nil, zero value otherwise.

### GetNextOffsetOk

`func (o *PowerpacksResponseMetaPagination) GetNextOffsetOk() (*int64, bool)`

GetNextOffsetOk returns a tuple with the NextOffset field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNextOffset

`func (o *PowerpacksResponseMetaPagination) SetNextOffset(v int64)`

SetNextOffset sets NextOffset field to given value.

### HasNextOffset

`func (o *PowerpacksResponseMetaPagination) HasNextOffset() bool`

HasNextOffset returns a boolean if a field has been set.

### GetOffset

`func (o *PowerpacksResponseMetaPagination) GetOffset() int64`

GetOffset returns the Offset field if non-nil, zero value otherwise.

### GetOffsetOk

`func (o *PowerpacksResponseMetaPagination) GetOffsetOk() (*int64, bool)`

GetOffsetOk returns a tuple with the Offset field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOffset

`func (o *PowerpacksResponseMetaPagination) SetOffset(v int64)`

SetOffset sets Offset field to given value.

### HasOffset

`func (o *PowerpacksResponseMetaPagination) HasOffset() bool`

HasOffset returns a boolean if a field has been set.

### GetPrevOffset

`func (o *PowerpacksResponseMetaPagination) GetPrevOffset() int64`

GetPrevOffset returns the PrevOffset field if non-nil, zero value otherwise.

### GetPrevOffsetOk

`func (o *PowerpacksResponseMetaPagination) GetPrevOffsetOk() (*int64, bool)`

GetPrevOffsetOk returns a tuple with the PrevOffset field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrevOffset

`func (o *PowerpacksResponseMetaPagination) SetPrevOffset(v int64)`

SetPrevOffset sets PrevOffset field to given value.

### HasPrevOffset

`func (o *PowerpacksResponseMetaPagination) HasPrevOffset() bool`

HasPrevOffset returns a boolean if a field has been set.

### GetTotal

`func (o *PowerpacksResponseMetaPagination) GetTotal() int64`

GetTotal returns the Total field if non-nil, zero value otherwise.

### GetTotalOk

`func (o *PowerpacksResponseMetaPagination) GetTotalOk() (*int64, bool)`

GetTotalOk returns a tuple with the Total field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotal

`func (o *PowerpacksResponseMetaPagination) SetTotal(v int64)`

SetTotal sets Total field to given value.

### HasTotal

`func (o *PowerpacksResponseMetaPagination) HasTotal() bool`

HasTotal returns a boolean if a field has been set.

### GetType

`func (o *PowerpacksResponseMetaPagination) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *PowerpacksResponseMetaPagination) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *PowerpacksResponseMetaPagination) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *PowerpacksResponseMetaPagination) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


