# CustomCostListResponseMeta

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**TotalFilteredCount** | Pointer to **int64** | Number of Custom Costs files returned by the List Custom Costs endpoint | [optional] 
**Version** | Pointer to **string** | Version of Custom Costs file | [optional] 

## Methods

### NewCustomCostListResponseMeta

`func NewCustomCostListResponseMeta() *CustomCostListResponseMeta`

NewCustomCostListResponseMeta instantiates a new CustomCostListResponseMeta object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCustomCostListResponseMetaWithDefaults

`func NewCustomCostListResponseMetaWithDefaults() *CustomCostListResponseMeta`

NewCustomCostListResponseMetaWithDefaults instantiates a new CustomCostListResponseMeta object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTotalFilteredCount

`func (o *CustomCostListResponseMeta) GetTotalFilteredCount() int64`

GetTotalFilteredCount returns the TotalFilteredCount field if non-nil, zero value otherwise.

### GetTotalFilteredCountOk

`func (o *CustomCostListResponseMeta) GetTotalFilteredCountOk() (*int64, bool)`

GetTotalFilteredCountOk returns a tuple with the TotalFilteredCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalFilteredCount

`func (o *CustomCostListResponseMeta) SetTotalFilteredCount(v int64)`

SetTotalFilteredCount sets TotalFilteredCount field to given value.

### HasTotalFilteredCount

`func (o *CustomCostListResponseMeta) HasTotalFilteredCount() bool`

HasTotalFilteredCount returns a boolean if a field has been set.

### GetVersion

`func (o *CustomCostListResponseMeta) GetVersion() string`

GetVersion returns the Version field if non-nil, zero value otherwise.

### GetVersionOk

`func (o *CustomCostListResponseMeta) GetVersionOk() (*string, bool)`

GetVersionOk returns a tuple with the Version field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersion

`func (o *CustomCostListResponseMeta) SetVersion(v string)`

SetVersion sets Version field to given value.

### HasVersion

`func (o *CustomCostListResponseMeta) HasVersion() bool`

HasVersion returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


