# AWSLogSourceTagFilter

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Source** | Pointer to **string** | The AWS log source to which the tag filters defined in &#x60;tags&#x60; are applied. | [optional] 
**Tags** | Pointer to **[]string** | The AWS resource tags to filter on for the log source specified by &#x60;source&#x60;. | [optional] 

## Methods

### NewAWSLogSourceTagFilter

`func NewAWSLogSourceTagFilter() *AWSLogSourceTagFilter`

NewAWSLogSourceTagFilter instantiates a new AWSLogSourceTagFilter object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAWSLogSourceTagFilterWithDefaults

`func NewAWSLogSourceTagFilterWithDefaults() *AWSLogSourceTagFilter`

NewAWSLogSourceTagFilterWithDefaults instantiates a new AWSLogSourceTagFilter object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetSource

`func (o *AWSLogSourceTagFilter) GetSource() string`

GetSource returns the Source field if non-nil, zero value otherwise.

### GetSourceOk

`func (o *AWSLogSourceTagFilter) GetSourceOk() (*string, bool)`

GetSourceOk returns a tuple with the Source field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSource

`func (o *AWSLogSourceTagFilter) SetSource(v string)`

SetSource sets Source field to given value.

### HasSource

`func (o *AWSLogSourceTagFilter) HasSource() bool`

HasSource returns a boolean if a field has been set.

### GetTags

`func (o *AWSLogSourceTagFilter) GetTags() []string`

GetTags returns the Tags field if non-nil, zero value otherwise.

### GetTagsOk

`func (o *AWSLogSourceTagFilter) GetTagsOk() (*[]string, bool)`

GetTagsOk returns a tuple with the Tags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTags

`func (o *AWSLogSourceTagFilter) SetTags(v []string)`

SetTags sets Tags field to given value.

### HasTags

`func (o *AWSLogSourceTagFilter) HasTags() bool`

HasTags returns a boolean if a field has been set.

### SetTagsNil

`func (o *AWSLogSourceTagFilter) SetTagsNil(b bool)`

 SetTagsNil sets the value for Tags to be an explicit nil

### UnsetTags
`func (o *AWSLogSourceTagFilter) UnsetTags()`

UnsetTags ensures that no value is present for Tags, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


