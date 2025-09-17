# DORAFailureRequestAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CustomTags** | Pointer to **[]string** | A list of user-defined tags. The tags must follow the &#x60;key:value&#x60; pattern. Up to 100 may be added per event. | [optional] 
**Env** | Pointer to **string** | Environment name that was impacted by the failure. | [optional] 
**FinishedAt** | Pointer to **int64** | Unix timestamp when the failure finished. It must be in nanoseconds, milliseconds, or seconds, and it should not be older than 1 hour. | [optional] 
**Git** | Pointer to [**DORAGitInfo**](DORAGitInfo.md) |  | [optional] 
**Id** | Pointer to **string** | Failure ID. Must have at least 16 characters. Required to update a previously sent failure. | [optional] 
**Name** | Pointer to **string** | Failure name. | [optional] 
**Services** | Pointer to **[]string** | Service names impacted by the failure. If possible, use names registered in the Service Catalog. Required when the team field is not provided. | [optional] 
**Severity** | Pointer to **string** | Failure severity. | [optional] 
**StartedAt** | **int64** | Unix timestamp when the failure started. It must be in nanoseconds, milliseconds, or seconds. | 
**Team** | Pointer to **string** | Name of the team owning the services impacted. If possible, use team handles registered in Datadog. Required when the services field is not provided. | [optional] 
**Version** | Pointer to **string** | Version to correlate with [APM Deployment Tracking](https://docs.datadoghq.com/tracing/services/deployment_tracking/). | [optional] 

## Methods

### NewDORAFailureRequestAttributes

`func NewDORAFailureRequestAttributes(startedAt int64, ) *DORAFailureRequestAttributes`

NewDORAFailureRequestAttributes instantiates a new DORAFailureRequestAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDORAFailureRequestAttributesWithDefaults

`func NewDORAFailureRequestAttributesWithDefaults() *DORAFailureRequestAttributes`

NewDORAFailureRequestAttributesWithDefaults instantiates a new DORAFailureRequestAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCustomTags

`func (o *DORAFailureRequestAttributes) GetCustomTags() []string`

GetCustomTags returns the CustomTags field if non-nil, zero value otherwise.

### GetCustomTagsOk

`func (o *DORAFailureRequestAttributes) GetCustomTagsOk() (*[]string, bool)`

GetCustomTagsOk returns a tuple with the CustomTags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomTags

`func (o *DORAFailureRequestAttributes) SetCustomTags(v []string)`

SetCustomTags sets CustomTags field to given value.

### HasCustomTags

`func (o *DORAFailureRequestAttributes) HasCustomTags() bool`

HasCustomTags returns a boolean if a field has been set.

### SetCustomTagsNil

`func (o *DORAFailureRequestAttributes) SetCustomTagsNil(b bool)`

 SetCustomTagsNil sets the value for CustomTags to be an explicit nil

### UnsetCustomTags
`func (o *DORAFailureRequestAttributes) UnsetCustomTags()`

UnsetCustomTags ensures that no value is present for CustomTags, not even an explicit nil
### GetEnv

`func (o *DORAFailureRequestAttributes) GetEnv() string`

GetEnv returns the Env field if non-nil, zero value otherwise.

### GetEnvOk

`func (o *DORAFailureRequestAttributes) GetEnvOk() (*string, bool)`

GetEnvOk returns a tuple with the Env field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnv

`func (o *DORAFailureRequestAttributes) SetEnv(v string)`

SetEnv sets Env field to given value.

### HasEnv

`func (o *DORAFailureRequestAttributes) HasEnv() bool`

HasEnv returns a boolean if a field has been set.

### GetFinishedAt

`func (o *DORAFailureRequestAttributes) GetFinishedAt() int64`

GetFinishedAt returns the FinishedAt field if non-nil, zero value otherwise.

### GetFinishedAtOk

`func (o *DORAFailureRequestAttributes) GetFinishedAtOk() (*int64, bool)`

GetFinishedAtOk returns a tuple with the FinishedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFinishedAt

`func (o *DORAFailureRequestAttributes) SetFinishedAt(v int64)`

SetFinishedAt sets FinishedAt field to given value.

### HasFinishedAt

`func (o *DORAFailureRequestAttributes) HasFinishedAt() bool`

HasFinishedAt returns a boolean if a field has been set.

### GetGit

`func (o *DORAFailureRequestAttributes) GetGit() DORAGitInfo`

GetGit returns the Git field if non-nil, zero value otherwise.

### GetGitOk

`func (o *DORAFailureRequestAttributes) GetGitOk() (*DORAGitInfo, bool)`

GetGitOk returns a tuple with the Git field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGit

`func (o *DORAFailureRequestAttributes) SetGit(v DORAGitInfo)`

SetGit sets Git field to given value.

### HasGit

`func (o *DORAFailureRequestAttributes) HasGit() bool`

HasGit returns a boolean if a field has been set.

### GetId

`func (o *DORAFailureRequestAttributes) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *DORAFailureRequestAttributes) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *DORAFailureRequestAttributes) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *DORAFailureRequestAttributes) HasId() bool`

HasId returns a boolean if a field has been set.

### GetName

`func (o *DORAFailureRequestAttributes) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *DORAFailureRequestAttributes) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *DORAFailureRequestAttributes) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *DORAFailureRequestAttributes) HasName() bool`

HasName returns a boolean if a field has been set.

### GetServices

`func (o *DORAFailureRequestAttributes) GetServices() []string`

GetServices returns the Services field if non-nil, zero value otherwise.

### GetServicesOk

`func (o *DORAFailureRequestAttributes) GetServicesOk() (*[]string, bool)`

GetServicesOk returns a tuple with the Services field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServices

`func (o *DORAFailureRequestAttributes) SetServices(v []string)`

SetServices sets Services field to given value.

### HasServices

`func (o *DORAFailureRequestAttributes) HasServices() bool`

HasServices returns a boolean if a field has been set.

### GetSeverity

`func (o *DORAFailureRequestAttributes) GetSeverity() string`

GetSeverity returns the Severity field if non-nil, zero value otherwise.

### GetSeverityOk

`func (o *DORAFailureRequestAttributes) GetSeverityOk() (*string, bool)`

GetSeverityOk returns a tuple with the Severity field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSeverity

`func (o *DORAFailureRequestAttributes) SetSeverity(v string)`

SetSeverity sets Severity field to given value.

### HasSeverity

`func (o *DORAFailureRequestAttributes) HasSeverity() bool`

HasSeverity returns a boolean if a field has been set.

### GetStartedAt

`func (o *DORAFailureRequestAttributes) GetStartedAt() int64`

GetStartedAt returns the StartedAt field if non-nil, zero value otherwise.

### GetStartedAtOk

`func (o *DORAFailureRequestAttributes) GetStartedAtOk() (*int64, bool)`

GetStartedAtOk returns a tuple with the StartedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartedAt

`func (o *DORAFailureRequestAttributes) SetStartedAt(v int64)`

SetStartedAt sets StartedAt field to given value.


### GetTeam

`func (o *DORAFailureRequestAttributes) GetTeam() string`

GetTeam returns the Team field if non-nil, zero value otherwise.

### GetTeamOk

`func (o *DORAFailureRequestAttributes) GetTeamOk() (*string, bool)`

GetTeamOk returns a tuple with the Team field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTeam

`func (o *DORAFailureRequestAttributes) SetTeam(v string)`

SetTeam sets Team field to given value.

### HasTeam

`func (o *DORAFailureRequestAttributes) HasTeam() bool`

HasTeam returns a boolean if a field has been set.

### GetVersion

`func (o *DORAFailureRequestAttributes) GetVersion() string`

GetVersion returns the Version field if non-nil, zero value otherwise.

### GetVersionOk

`func (o *DORAFailureRequestAttributes) GetVersionOk() (*string, bool)`

GetVersionOk returns a tuple with the Version field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersion

`func (o *DORAFailureRequestAttributes) SetVersion(v string)`

SetVersion sets Version field to given value.

### HasVersion

`func (o *DORAFailureRequestAttributes) HasVersion() bool`

HasVersion returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


