# ObservabilityPipelineAmazonOpenSearchDestinationAuth

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AssumeRole** | Pointer to **string** | The ARN of the role to assume (used with &#x60;aws&#x60; strategy). | [optional] 
**AwsRegion** | Pointer to **string** | AWS region | [optional] 
**ExternalId** | Pointer to **string** | External ID for the assumed role (used with &#x60;aws&#x60; strategy). | [optional] 
**SessionName** | Pointer to **string** | Session name for the assumed role (used with &#x60;aws&#x60; strategy). | [optional] 
**Strategy** | [**ObservabilityPipelineAmazonOpenSearchDestinationAuthStrategy**](ObservabilityPipelineAmazonOpenSearchDestinationAuthStrategy.md) |  | 

## Methods

### NewObservabilityPipelineAmazonOpenSearchDestinationAuth

`func NewObservabilityPipelineAmazonOpenSearchDestinationAuth(strategy ObservabilityPipelineAmazonOpenSearchDestinationAuthStrategy, ) *ObservabilityPipelineAmazonOpenSearchDestinationAuth`

NewObservabilityPipelineAmazonOpenSearchDestinationAuth instantiates a new ObservabilityPipelineAmazonOpenSearchDestinationAuth object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewObservabilityPipelineAmazonOpenSearchDestinationAuthWithDefaults

`func NewObservabilityPipelineAmazonOpenSearchDestinationAuthWithDefaults() *ObservabilityPipelineAmazonOpenSearchDestinationAuth`

NewObservabilityPipelineAmazonOpenSearchDestinationAuthWithDefaults instantiates a new ObservabilityPipelineAmazonOpenSearchDestinationAuth object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAssumeRole

`func (o *ObservabilityPipelineAmazonOpenSearchDestinationAuth) GetAssumeRole() string`

GetAssumeRole returns the AssumeRole field if non-nil, zero value otherwise.

### GetAssumeRoleOk

`func (o *ObservabilityPipelineAmazonOpenSearchDestinationAuth) GetAssumeRoleOk() (*string, bool)`

GetAssumeRoleOk returns a tuple with the AssumeRole field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAssumeRole

`func (o *ObservabilityPipelineAmazonOpenSearchDestinationAuth) SetAssumeRole(v string)`

SetAssumeRole sets AssumeRole field to given value.

### HasAssumeRole

`func (o *ObservabilityPipelineAmazonOpenSearchDestinationAuth) HasAssumeRole() bool`

HasAssumeRole returns a boolean if a field has been set.

### GetAwsRegion

`func (o *ObservabilityPipelineAmazonOpenSearchDestinationAuth) GetAwsRegion() string`

GetAwsRegion returns the AwsRegion field if non-nil, zero value otherwise.

### GetAwsRegionOk

`func (o *ObservabilityPipelineAmazonOpenSearchDestinationAuth) GetAwsRegionOk() (*string, bool)`

GetAwsRegionOk returns a tuple with the AwsRegion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAwsRegion

`func (o *ObservabilityPipelineAmazonOpenSearchDestinationAuth) SetAwsRegion(v string)`

SetAwsRegion sets AwsRegion field to given value.

### HasAwsRegion

`func (o *ObservabilityPipelineAmazonOpenSearchDestinationAuth) HasAwsRegion() bool`

HasAwsRegion returns a boolean if a field has been set.

### GetExternalId

`func (o *ObservabilityPipelineAmazonOpenSearchDestinationAuth) GetExternalId() string`

GetExternalId returns the ExternalId field if non-nil, zero value otherwise.

### GetExternalIdOk

`func (o *ObservabilityPipelineAmazonOpenSearchDestinationAuth) GetExternalIdOk() (*string, bool)`

GetExternalIdOk returns a tuple with the ExternalId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExternalId

`func (o *ObservabilityPipelineAmazonOpenSearchDestinationAuth) SetExternalId(v string)`

SetExternalId sets ExternalId field to given value.

### HasExternalId

`func (o *ObservabilityPipelineAmazonOpenSearchDestinationAuth) HasExternalId() bool`

HasExternalId returns a boolean if a field has been set.

### GetSessionName

`func (o *ObservabilityPipelineAmazonOpenSearchDestinationAuth) GetSessionName() string`

GetSessionName returns the SessionName field if non-nil, zero value otherwise.

### GetSessionNameOk

`func (o *ObservabilityPipelineAmazonOpenSearchDestinationAuth) GetSessionNameOk() (*string, bool)`

GetSessionNameOk returns a tuple with the SessionName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSessionName

`func (o *ObservabilityPipelineAmazonOpenSearchDestinationAuth) SetSessionName(v string)`

SetSessionName sets SessionName field to given value.

### HasSessionName

`func (o *ObservabilityPipelineAmazonOpenSearchDestinationAuth) HasSessionName() bool`

HasSessionName returns a boolean if a field has been set.

### GetStrategy

`func (o *ObservabilityPipelineAmazonOpenSearchDestinationAuth) GetStrategy() ObservabilityPipelineAmazonOpenSearchDestinationAuthStrategy`

GetStrategy returns the Strategy field if non-nil, zero value otherwise.

### GetStrategyOk

`func (o *ObservabilityPipelineAmazonOpenSearchDestinationAuth) GetStrategyOk() (*ObservabilityPipelineAmazonOpenSearchDestinationAuthStrategy, bool)`

GetStrategyOk returns a tuple with the Strategy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStrategy

`func (o *ObservabilityPipelineAmazonOpenSearchDestinationAuth) SetStrategy(v ObservabilityPipelineAmazonOpenSearchDestinationAuthStrategy)`

SetStrategy sets Strategy field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


