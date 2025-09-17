# AWSNamespaceFiltersExcludeOnly

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ExcludeOnly** | **[]string** | Exclude only these namespaces from metrics collection. Defaults to &#x60;[\&quot;AWS/SQS\&quot;, \&quot;AWS/ElasticMapReduce\&quot;, \&quot;AWS/Usage\&quot;]&#x60;. &#x60;AWS/SQS&#x60;, &#x60;AWS/ElasticMapReduce&#x60;, and &#x60;AWS/Usage&#x60; are excluded by default to reduce your AWS CloudWatch costs from &#x60;GetMetricData&#x60; API calls. | 

## Methods

### NewAWSNamespaceFiltersExcludeOnly

`func NewAWSNamespaceFiltersExcludeOnly(excludeOnly []string, ) *AWSNamespaceFiltersExcludeOnly`

NewAWSNamespaceFiltersExcludeOnly instantiates a new AWSNamespaceFiltersExcludeOnly object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAWSNamespaceFiltersExcludeOnlyWithDefaults

`func NewAWSNamespaceFiltersExcludeOnlyWithDefaults() *AWSNamespaceFiltersExcludeOnly`

NewAWSNamespaceFiltersExcludeOnlyWithDefaults instantiates a new AWSNamespaceFiltersExcludeOnly object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetExcludeOnly

`func (o *AWSNamespaceFiltersExcludeOnly) GetExcludeOnly() []string`

GetExcludeOnly returns the ExcludeOnly field if non-nil, zero value otherwise.

### GetExcludeOnlyOk

`func (o *AWSNamespaceFiltersExcludeOnly) GetExcludeOnlyOk() (*[]string, bool)`

GetExcludeOnlyOk returns a tuple with the ExcludeOnly field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExcludeOnly

`func (o *AWSNamespaceFiltersExcludeOnly) SetExcludeOnly(v []string)`

SetExcludeOnly sets ExcludeOnly field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


