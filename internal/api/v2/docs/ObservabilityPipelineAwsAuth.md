# ObservabilityPipelineAwsAuth

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AssumeRole** | Pointer to **string** | The Amazon Resource Name (ARN) of the role to assume. | [optional] 
**ExternalId** | Pointer to **string** | A unique identifier for cross-account role assumption. | [optional] 
**SessionName** | Pointer to **string** | A session identifier used for logging and tracing the assumed role session. | [optional] 

## Methods

### NewObservabilityPipelineAwsAuth

`func NewObservabilityPipelineAwsAuth() *ObservabilityPipelineAwsAuth`

NewObservabilityPipelineAwsAuth instantiates a new ObservabilityPipelineAwsAuth object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewObservabilityPipelineAwsAuthWithDefaults

`func NewObservabilityPipelineAwsAuthWithDefaults() *ObservabilityPipelineAwsAuth`

NewObservabilityPipelineAwsAuthWithDefaults instantiates a new ObservabilityPipelineAwsAuth object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAssumeRole

`func (o *ObservabilityPipelineAwsAuth) GetAssumeRole() string`

GetAssumeRole returns the AssumeRole field if non-nil, zero value otherwise.

### GetAssumeRoleOk

`func (o *ObservabilityPipelineAwsAuth) GetAssumeRoleOk() (*string, bool)`

GetAssumeRoleOk returns a tuple with the AssumeRole field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAssumeRole

`func (o *ObservabilityPipelineAwsAuth) SetAssumeRole(v string)`

SetAssumeRole sets AssumeRole field to given value.

### HasAssumeRole

`func (o *ObservabilityPipelineAwsAuth) HasAssumeRole() bool`

HasAssumeRole returns a boolean if a field has been set.

### GetExternalId

`func (o *ObservabilityPipelineAwsAuth) GetExternalId() string`

GetExternalId returns the ExternalId field if non-nil, zero value otherwise.

### GetExternalIdOk

`func (o *ObservabilityPipelineAwsAuth) GetExternalIdOk() (*string, bool)`

GetExternalIdOk returns a tuple with the ExternalId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExternalId

`func (o *ObservabilityPipelineAwsAuth) SetExternalId(v string)`

SetExternalId sets ExternalId field to given value.

### HasExternalId

`func (o *ObservabilityPipelineAwsAuth) HasExternalId() bool`

HasExternalId returns a boolean if a field has been set.

### GetSessionName

`func (o *ObservabilityPipelineAwsAuth) GetSessionName() string`

GetSessionName returns the SessionName field if non-nil, zero value otherwise.

### GetSessionNameOk

`func (o *ObservabilityPipelineAwsAuth) GetSessionNameOk() (*string, bool)`

GetSessionNameOk returns a tuple with the SessionName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSessionName

`func (o *ObservabilityPipelineAwsAuth) SetSessionName(v string)`

SetSessionName sets SessionName field to given value.

### HasSessionName

`func (o *ObservabilityPipelineAwsAuth) HasSessionName() bool`

HasSessionName returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


