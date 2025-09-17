# DORADeploymentRequestAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CustomTags** | Pointer to **[]string** | A list of user-defined tags. The tags must follow the &#x60;key:value&#x60; pattern. Up to 100 may be added per event. | [optional] 
**Env** | Pointer to **string** | Environment name to where the service was deployed. | [optional] 
**FinishedAt** | **int64** | Unix timestamp when the deployment finished. It must be in nanoseconds, milliseconds, or seconds, and it should not be older than 1 hour. | 
**Git** | Pointer to [**DORAGitInfo**](DORAGitInfo.md) |  | [optional] 
**Id** | Pointer to **string** | Deployment ID. | [optional] 
**Service** | **string** | Service name. | 
**StartedAt** | **int64** | Unix timestamp when the deployment started. It must be in nanoseconds, milliseconds, or seconds. | 
**Team** | Pointer to **string** | Name of the team owning the deployed service. If not provided, this is automatically populated with the team associated with the service in the Service Catalog. | [optional] 
**Version** | Pointer to **string** | Version to correlate with [APM Deployment Tracking](https://docs.datadoghq.com/tracing/services/deployment_tracking/). | [optional] 

## Methods

### NewDORADeploymentRequestAttributes

`func NewDORADeploymentRequestAttributes(finishedAt int64, service string, startedAt int64, ) *DORADeploymentRequestAttributes`

NewDORADeploymentRequestAttributes instantiates a new DORADeploymentRequestAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDORADeploymentRequestAttributesWithDefaults

`func NewDORADeploymentRequestAttributesWithDefaults() *DORADeploymentRequestAttributes`

NewDORADeploymentRequestAttributesWithDefaults instantiates a new DORADeploymentRequestAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCustomTags

`func (o *DORADeploymentRequestAttributes) GetCustomTags() []string`

GetCustomTags returns the CustomTags field if non-nil, zero value otherwise.

### GetCustomTagsOk

`func (o *DORADeploymentRequestAttributes) GetCustomTagsOk() (*[]string, bool)`

GetCustomTagsOk returns a tuple with the CustomTags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomTags

`func (o *DORADeploymentRequestAttributes) SetCustomTags(v []string)`

SetCustomTags sets CustomTags field to given value.

### HasCustomTags

`func (o *DORADeploymentRequestAttributes) HasCustomTags() bool`

HasCustomTags returns a boolean if a field has been set.

### SetCustomTagsNil

`func (o *DORADeploymentRequestAttributes) SetCustomTagsNil(b bool)`

 SetCustomTagsNil sets the value for CustomTags to be an explicit nil

### UnsetCustomTags
`func (o *DORADeploymentRequestAttributes) UnsetCustomTags()`

UnsetCustomTags ensures that no value is present for CustomTags, not even an explicit nil
### GetEnv

`func (o *DORADeploymentRequestAttributes) GetEnv() string`

GetEnv returns the Env field if non-nil, zero value otherwise.

### GetEnvOk

`func (o *DORADeploymentRequestAttributes) GetEnvOk() (*string, bool)`

GetEnvOk returns a tuple with the Env field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnv

`func (o *DORADeploymentRequestAttributes) SetEnv(v string)`

SetEnv sets Env field to given value.

### HasEnv

`func (o *DORADeploymentRequestAttributes) HasEnv() bool`

HasEnv returns a boolean if a field has been set.

### GetFinishedAt

`func (o *DORADeploymentRequestAttributes) GetFinishedAt() int64`

GetFinishedAt returns the FinishedAt field if non-nil, zero value otherwise.

### GetFinishedAtOk

`func (o *DORADeploymentRequestAttributes) GetFinishedAtOk() (*int64, bool)`

GetFinishedAtOk returns a tuple with the FinishedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFinishedAt

`func (o *DORADeploymentRequestAttributes) SetFinishedAt(v int64)`

SetFinishedAt sets FinishedAt field to given value.


### GetGit

`func (o *DORADeploymentRequestAttributes) GetGit() DORAGitInfo`

GetGit returns the Git field if non-nil, zero value otherwise.

### GetGitOk

`func (o *DORADeploymentRequestAttributes) GetGitOk() (*DORAGitInfo, bool)`

GetGitOk returns a tuple with the Git field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGit

`func (o *DORADeploymentRequestAttributes) SetGit(v DORAGitInfo)`

SetGit sets Git field to given value.

### HasGit

`func (o *DORADeploymentRequestAttributes) HasGit() bool`

HasGit returns a boolean if a field has been set.

### GetId

`func (o *DORADeploymentRequestAttributes) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *DORADeploymentRequestAttributes) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *DORADeploymentRequestAttributes) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *DORADeploymentRequestAttributes) HasId() bool`

HasId returns a boolean if a field has been set.

### GetService

`func (o *DORADeploymentRequestAttributes) GetService() string`

GetService returns the Service field if non-nil, zero value otherwise.

### GetServiceOk

`func (o *DORADeploymentRequestAttributes) GetServiceOk() (*string, bool)`

GetServiceOk returns a tuple with the Service field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetService

`func (o *DORADeploymentRequestAttributes) SetService(v string)`

SetService sets Service field to given value.


### GetStartedAt

`func (o *DORADeploymentRequestAttributes) GetStartedAt() int64`

GetStartedAt returns the StartedAt field if non-nil, zero value otherwise.

### GetStartedAtOk

`func (o *DORADeploymentRequestAttributes) GetStartedAtOk() (*int64, bool)`

GetStartedAtOk returns a tuple with the StartedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartedAt

`func (o *DORADeploymentRequestAttributes) SetStartedAt(v int64)`

SetStartedAt sets StartedAt field to given value.


### GetTeam

`func (o *DORADeploymentRequestAttributes) GetTeam() string`

GetTeam returns the Team field if non-nil, zero value otherwise.

### GetTeamOk

`func (o *DORADeploymentRequestAttributes) GetTeamOk() (*string, bool)`

GetTeamOk returns a tuple with the Team field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTeam

`func (o *DORADeploymentRequestAttributes) SetTeam(v string)`

SetTeam sets Team field to given value.

### HasTeam

`func (o *DORADeploymentRequestAttributes) HasTeam() bool`

HasTeam returns a boolean if a field has been set.

### GetVersion

`func (o *DORADeploymentRequestAttributes) GetVersion() string`

GetVersion returns the Version field if non-nil, zero value otherwise.

### GetVersionOk

`func (o *DORADeploymentRequestAttributes) GetVersionOk() (*string, bool)`

GetVersionOk returns a tuple with the Version field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersion

`func (o *DORADeploymentRequestAttributes) SetVersion(v string)`

SetVersion sets Version field to given value.

### HasVersion

`func (o *DORADeploymentRequestAttributes) HasVersion() bool`

HasVersion returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


