# TagFilter

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**TagKey** | Pointer to **string** | The key of the tag. | [optional] 
**TagValue** | Pointer to **string** | The value of the tag. | [optional] 

## Methods

### NewTagFilter

`func NewTagFilter() *TagFilter`

NewTagFilter instantiates a new TagFilter object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTagFilterWithDefaults

`func NewTagFilterWithDefaults() *TagFilter`

NewTagFilterWithDefaults instantiates a new TagFilter object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTagKey

`func (o *TagFilter) GetTagKey() string`

GetTagKey returns the TagKey field if non-nil, zero value otherwise.

### GetTagKeyOk

`func (o *TagFilter) GetTagKeyOk() (*string, bool)`

GetTagKeyOk returns a tuple with the TagKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTagKey

`func (o *TagFilter) SetTagKey(v string)`

SetTagKey sets TagKey field to given value.

### HasTagKey

`func (o *TagFilter) HasTagKey() bool`

HasTagKey returns a boolean if a field has been set.

### GetTagValue

`func (o *TagFilter) GetTagValue() string`

GetTagValue returns the TagValue field if non-nil, zero value otherwise.

### GetTagValueOk

`func (o *TagFilter) GetTagValueOk() (*string, bool)`

GetTagValueOk returns a tuple with the TagValue field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTagValue

`func (o *TagFilter) SetTagValue(v string)`

SetTagValue sets TagValue field to given value.

### HasTagValue

`func (o *TagFilter) HasTagValue() bool`

HasTagValue returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


