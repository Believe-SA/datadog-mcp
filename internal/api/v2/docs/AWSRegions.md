# AWSRegions

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**IncludeAll** | **bool** | Include all regions. | 
**IncludeOnly** | **[]string** | Include only these regions. | 

## Methods

### NewAWSRegions

`func NewAWSRegions(includeAll bool, includeOnly []string, ) *AWSRegions`

NewAWSRegions instantiates a new AWSRegions object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAWSRegionsWithDefaults

`func NewAWSRegionsWithDefaults() *AWSRegions`

NewAWSRegionsWithDefaults instantiates a new AWSRegions object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetIncludeAll

`func (o *AWSRegions) GetIncludeAll() bool`

GetIncludeAll returns the IncludeAll field if non-nil, zero value otherwise.

### GetIncludeAllOk

`func (o *AWSRegions) GetIncludeAllOk() (*bool, bool)`

GetIncludeAllOk returns a tuple with the IncludeAll field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIncludeAll

`func (o *AWSRegions) SetIncludeAll(v bool)`

SetIncludeAll sets IncludeAll field to given value.


### GetIncludeOnly

`func (o *AWSRegions) GetIncludeOnly() []string`

GetIncludeOnly returns the IncludeOnly field if non-nil, zero value otherwise.

### GetIncludeOnlyOk

`func (o *AWSRegions) GetIncludeOnlyOk() (*[]string, bool)`

GetIncludeOnlyOk returns a tuple with the IncludeOnly field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIncludeOnly

`func (o *AWSRegions) SetIncludeOnly(v []string)`

SetIncludeOnly sets IncludeOnly field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


