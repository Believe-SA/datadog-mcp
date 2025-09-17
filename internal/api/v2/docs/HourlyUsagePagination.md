# HourlyUsagePagination

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**NextRecordId** | Pointer to **NullableString** | The cursor to get the next results (if any). To make the next request, use the same parameters and add &#x60;next_record_id&#x60;. | [optional] 

## Methods

### NewHourlyUsagePagination

`func NewHourlyUsagePagination() *HourlyUsagePagination`

NewHourlyUsagePagination instantiates a new HourlyUsagePagination object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHourlyUsagePaginationWithDefaults

`func NewHourlyUsagePaginationWithDefaults() *HourlyUsagePagination`

NewHourlyUsagePaginationWithDefaults instantiates a new HourlyUsagePagination object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetNextRecordId

`func (o *HourlyUsagePagination) GetNextRecordId() string`

GetNextRecordId returns the NextRecordId field if non-nil, zero value otherwise.

### GetNextRecordIdOk

`func (o *HourlyUsagePagination) GetNextRecordIdOk() (*string, bool)`

GetNextRecordIdOk returns a tuple with the NextRecordId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNextRecordId

`func (o *HourlyUsagePagination) SetNextRecordId(v string)`

SetNextRecordId sets NextRecordId field to given value.

### HasNextRecordId

`func (o *HourlyUsagePagination) HasNextRecordId() bool`

HasNextRecordId returns a boolean if a field has been set.

### SetNextRecordIdNil

`func (o *HourlyUsagePagination) SetNextRecordIdNil(b bool)`

 SetNextRecordIdNil sets the value for NextRecordId to be an explicit nil

### UnsetNextRecordId
`func (o *HourlyUsagePagination) UnsetNextRecordId()`

UnsetNextRecordId ensures that no value is present for NextRecordId, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


