# AWSNamespaceFilters

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ExcludeOnly** | **[]string** | Exclude only these namespaces from metrics collection. Defaults to &#x60;[\&quot;AWS/SQS\&quot;, \&quot;AWS/ElasticMapReduce\&quot;, \&quot;AWS/Usage\&quot;]&#x60;. &#x60;AWS/SQS&#x60;, &#x60;AWS/ElasticMapReduce&#x60;, and &#x60;AWS/Usage&#x60; are excluded by default to reduce your AWS CloudWatch costs from &#x60;GetMetricData&#x60; API calls. | 
**IncludeOnly** | **[]string** | Include only these namespaces. | 

## Methods

### NewAWSNamespaceFilters

`func NewAWSNamespaceFilters(excludeOnly []string, includeOnly []string, ) *AWSNamespaceFilters`

NewAWSNamespaceFilters instantiates a new AWSNamespaceFilters object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAWSNamespaceFiltersWithDefaults

`func NewAWSNamespaceFiltersWithDefaults() *AWSNamespaceFilters`

NewAWSNamespaceFiltersWithDefaults instantiates a new AWSNamespaceFilters object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetExcludeOnly

`func (o *AWSNamespaceFilters) GetExcludeOnly() []string`

GetExcludeOnly returns the ExcludeOnly field if non-nil, zero value otherwise.

### GetExcludeOnlyOk

`func (o *AWSNamespaceFilters) GetExcludeOnlyOk() (*[]string, bool)`

GetExcludeOnlyOk returns a tuple with the ExcludeOnly field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExcludeOnly

`func (o *AWSNamespaceFilters) SetExcludeOnly(v []string)`

SetExcludeOnly sets ExcludeOnly field to given value.


### GetIncludeOnly

`func (o *AWSNamespaceFilters) GetIncludeOnly() []string`

GetIncludeOnly returns the IncludeOnly field if non-nil, zero value otherwise.

### GetIncludeOnlyOk

`func (o *AWSNamespaceFilters) GetIncludeOnlyOk() (*[]string, bool)`

GetIncludeOnlyOk returns a tuple with the IncludeOnly field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIncludeOnly

`func (o *AWSNamespaceFilters) SetIncludeOnly(v []string)`

SetIncludeOnly sets IncludeOnly field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


