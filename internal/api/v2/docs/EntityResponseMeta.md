# EntityResponseMeta

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Count** | Pointer to **int64** | Total entities count. | [optional] 
**IncludeCount** | Pointer to **int64** | Total included data count. | [optional] 

## Methods

### NewEntityResponseMeta

`func NewEntityResponseMeta() *EntityResponseMeta`

NewEntityResponseMeta instantiates a new EntityResponseMeta object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEntityResponseMetaWithDefaults

`func NewEntityResponseMetaWithDefaults() *EntityResponseMeta`

NewEntityResponseMetaWithDefaults instantiates a new EntityResponseMeta object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCount

`func (o *EntityResponseMeta) GetCount() int64`

GetCount returns the Count field if non-nil, zero value otherwise.

### GetCountOk

`func (o *EntityResponseMeta) GetCountOk() (*int64, bool)`

GetCountOk returns a tuple with the Count field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCount

`func (o *EntityResponseMeta) SetCount(v int64)`

SetCount sets Count field to given value.

### HasCount

`func (o *EntityResponseMeta) HasCount() bool`

HasCount returns a boolean if a field has been set.

### GetIncludeCount

`func (o *EntityResponseMeta) GetIncludeCount() int64`

GetIncludeCount returns the IncludeCount field if non-nil, zero value otherwise.

### GetIncludeCountOk

`func (o *EntityResponseMeta) GetIncludeCountOk() (*int64, bool)`

GetIncludeCountOk returns a tuple with the IncludeCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIncludeCount

`func (o *EntityResponseMeta) SetIncludeCount(v int64)`

SetIncludeCount sets IncludeCount field to given value.

### HasIncludeCount

`func (o *EntityResponseMeta) HasIncludeCount() bool`

HasIncludeCount returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


