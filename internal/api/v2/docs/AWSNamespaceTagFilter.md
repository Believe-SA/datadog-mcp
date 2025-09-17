# AWSNamespaceTagFilter

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Namespace** | Pointer to **string** | The AWS service for which the tag filters defined in &#x60;tags&#x60; will be applied. | [optional] 
**Tags** | Pointer to **[]string** | The AWS resource tags to filter on for the service specified by &#x60;namespace&#x60;. | [optional] 

## Methods

### NewAWSNamespaceTagFilter

`func NewAWSNamespaceTagFilter() *AWSNamespaceTagFilter`

NewAWSNamespaceTagFilter instantiates a new AWSNamespaceTagFilter object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAWSNamespaceTagFilterWithDefaults

`func NewAWSNamespaceTagFilterWithDefaults() *AWSNamespaceTagFilter`

NewAWSNamespaceTagFilterWithDefaults instantiates a new AWSNamespaceTagFilter object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetNamespace

`func (o *AWSNamespaceTagFilter) GetNamespace() string`

GetNamespace returns the Namespace field if non-nil, zero value otherwise.

### GetNamespaceOk

`func (o *AWSNamespaceTagFilter) GetNamespaceOk() (*string, bool)`

GetNamespaceOk returns a tuple with the Namespace field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNamespace

`func (o *AWSNamespaceTagFilter) SetNamespace(v string)`

SetNamespace sets Namespace field to given value.

### HasNamespace

`func (o *AWSNamespaceTagFilter) HasNamespace() bool`

HasNamespace returns a boolean if a field has been set.

### GetTags

`func (o *AWSNamespaceTagFilter) GetTags() []string`

GetTags returns the Tags field if non-nil, zero value otherwise.

### GetTagsOk

`func (o *AWSNamespaceTagFilter) GetTagsOk() (*[]string, bool)`

GetTagsOk returns a tuple with the Tags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTags

`func (o *AWSNamespaceTagFilter) SetTags(v []string)`

SetTags sets Tags field to given value.

### HasTags

`func (o *AWSNamespaceTagFilter) HasTags() bool`

HasTags returns a boolean if a field has been set.

### SetTagsNil

`func (o *AWSNamespaceTagFilter) SetTagsNil(b bool)`

 SetTagsNil sets the value for Tags to be an explicit nil

### UnsetTags
`func (o *AWSNamespaceTagFilter) UnsetTags()`

UnsetTags ensures that no value is present for Tags, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


