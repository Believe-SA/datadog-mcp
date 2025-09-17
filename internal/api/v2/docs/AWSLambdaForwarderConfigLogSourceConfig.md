# AWSLambdaForwarderConfigLogSourceConfig

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**TagFilters** | Pointer to [**[]AWSLogSourceTagFilter**](AWSLogSourceTagFilter.md) | List of AWS log source tag filters. Defaults to &#x60;[]&#x60;. | [optional] 

## Methods

### NewAWSLambdaForwarderConfigLogSourceConfig

`func NewAWSLambdaForwarderConfigLogSourceConfig() *AWSLambdaForwarderConfigLogSourceConfig`

NewAWSLambdaForwarderConfigLogSourceConfig instantiates a new AWSLambdaForwarderConfigLogSourceConfig object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAWSLambdaForwarderConfigLogSourceConfigWithDefaults

`func NewAWSLambdaForwarderConfigLogSourceConfigWithDefaults() *AWSLambdaForwarderConfigLogSourceConfig`

NewAWSLambdaForwarderConfigLogSourceConfigWithDefaults instantiates a new AWSLambdaForwarderConfigLogSourceConfig object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTagFilters

`func (o *AWSLambdaForwarderConfigLogSourceConfig) GetTagFilters() []AWSLogSourceTagFilter`

GetTagFilters returns the TagFilters field if non-nil, zero value otherwise.

### GetTagFiltersOk

`func (o *AWSLambdaForwarderConfigLogSourceConfig) GetTagFiltersOk() (*[]AWSLogSourceTagFilter, bool)`

GetTagFiltersOk returns a tuple with the TagFilters field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTagFilters

`func (o *AWSLambdaForwarderConfigLogSourceConfig) SetTagFilters(v []AWSLogSourceTagFilter)`

SetTagFilters sets TagFilters field to given value.

### HasTagFilters

`func (o *AWSLambdaForwarderConfigLogSourceConfig) HasTagFilters() bool`

HasTagFilters returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


