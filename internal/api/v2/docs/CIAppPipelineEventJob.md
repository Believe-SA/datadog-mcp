# CIAppPipelineEventJob

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Dependencies** | Pointer to **[]string** | A list of job IDs that this job depends on. | [optional] 
**End** | **time.Time** | Time when the job run finished. The time format must be RFC3339. | 
**Error** | Pointer to [**NullableCIAppCIError**](CIAppCIError.md) |  | [optional] 
**Git** | Pointer to [**NullableCIAppGitInfo**](CIAppGitInfo.md) |  | [optional] 
**Id** | **string** | The UUID for the job. It has to be unique within each pipeline execution. | 
**Level** | [**CIAppPipelineEventJobLevel**](CIAppPipelineEventJobLevel.md) |  | [default to JOB]
**Metrics** | Pointer to **[]string** | A list of user-defined metrics. The metrics must follow the &#x60;key:value&#x60; pattern and the value must be numeric. | [optional] 
**Name** | **string** | The name for the job. | 
**Node** | Pointer to [**NullableCIAppHostInfo**](CIAppHostInfo.md) |  | [optional] 
**Parameters** | Pointer to **map[string]string** | A map of key-value parameters or environment variables that were defined for the pipeline. | [optional] 
**PipelineName** | **string** | The parent pipeline name. | 
**PipelineUniqueId** | **string** | The parent pipeline UUID. | 
**QueueTime** | Pointer to **NullableInt64** | The queue time in milliseconds, if applicable. | [optional] 
**StageId** | Pointer to **NullableString** | The parent stage UUID (if applicable). | [optional] 
**StageName** | Pointer to **NullableString** | The parent stage name (if applicable). | [optional] 
**Start** | **time.Time** | Time when the job run instance started (it should not include any queue time). The time format must be RFC3339. | 
**Status** | [**CIAppPipelineEventJobStatus**](CIAppPipelineEventJobStatus.md) |  | 
**Tags** | Pointer to **[]string** | A list of user-defined tags. The tags must follow the &#x60;key:value&#x60; pattern. | [optional] 
**Url** | **string** | The URL to look at the job in the CI provider UI. | 

## Methods

### NewCIAppPipelineEventJob

`func NewCIAppPipelineEventJob(end time.Time, id string, level CIAppPipelineEventJobLevel, name string, pipelineName string, pipelineUniqueId string, start time.Time, status CIAppPipelineEventJobStatus, url string, ) *CIAppPipelineEventJob`

NewCIAppPipelineEventJob instantiates a new CIAppPipelineEventJob object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCIAppPipelineEventJobWithDefaults

`func NewCIAppPipelineEventJobWithDefaults() *CIAppPipelineEventJob`

NewCIAppPipelineEventJobWithDefaults instantiates a new CIAppPipelineEventJob object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDependencies

`func (o *CIAppPipelineEventJob) GetDependencies() []string`

GetDependencies returns the Dependencies field if non-nil, zero value otherwise.

### GetDependenciesOk

`func (o *CIAppPipelineEventJob) GetDependenciesOk() (*[]string, bool)`

GetDependenciesOk returns a tuple with the Dependencies field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDependencies

`func (o *CIAppPipelineEventJob) SetDependencies(v []string)`

SetDependencies sets Dependencies field to given value.

### HasDependencies

`func (o *CIAppPipelineEventJob) HasDependencies() bool`

HasDependencies returns a boolean if a field has been set.

### SetDependenciesNil

`func (o *CIAppPipelineEventJob) SetDependenciesNil(b bool)`

 SetDependenciesNil sets the value for Dependencies to be an explicit nil

### UnsetDependencies
`func (o *CIAppPipelineEventJob) UnsetDependencies()`

UnsetDependencies ensures that no value is present for Dependencies, not even an explicit nil
### GetEnd

`func (o *CIAppPipelineEventJob) GetEnd() time.Time`

GetEnd returns the End field if non-nil, zero value otherwise.

### GetEndOk

`func (o *CIAppPipelineEventJob) GetEndOk() (*time.Time, bool)`

GetEndOk returns a tuple with the End field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnd

`func (o *CIAppPipelineEventJob) SetEnd(v time.Time)`

SetEnd sets End field to given value.


### GetError

`func (o *CIAppPipelineEventJob) GetError() CIAppCIError`

GetError returns the Error field if non-nil, zero value otherwise.

### GetErrorOk

`func (o *CIAppPipelineEventJob) GetErrorOk() (*CIAppCIError, bool)`

GetErrorOk returns a tuple with the Error field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetError

`func (o *CIAppPipelineEventJob) SetError(v CIAppCIError)`

SetError sets Error field to given value.

### HasError

`func (o *CIAppPipelineEventJob) HasError() bool`

HasError returns a boolean if a field has been set.

### SetErrorNil

`func (o *CIAppPipelineEventJob) SetErrorNil(b bool)`

 SetErrorNil sets the value for Error to be an explicit nil

### UnsetError
`func (o *CIAppPipelineEventJob) UnsetError()`

UnsetError ensures that no value is present for Error, not even an explicit nil
### GetGit

`func (o *CIAppPipelineEventJob) GetGit() CIAppGitInfo`

GetGit returns the Git field if non-nil, zero value otherwise.

### GetGitOk

`func (o *CIAppPipelineEventJob) GetGitOk() (*CIAppGitInfo, bool)`

GetGitOk returns a tuple with the Git field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGit

`func (o *CIAppPipelineEventJob) SetGit(v CIAppGitInfo)`

SetGit sets Git field to given value.

### HasGit

`func (o *CIAppPipelineEventJob) HasGit() bool`

HasGit returns a boolean if a field has been set.

### SetGitNil

`func (o *CIAppPipelineEventJob) SetGitNil(b bool)`

 SetGitNil sets the value for Git to be an explicit nil

### UnsetGit
`func (o *CIAppPipelineEventJob) UnsetGit()`

UnsetGit ensures that no value is present for Git, not even an explicit nil
### GetId

`func (o *CIAppPipelineEventJob) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *CIAppPipelineEventJob) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *CIAppPipelineEventJob) SetId(v string)`

SetId sets Id field to given value.


### GetLevel

`func (o *CIAppPipelineEventJob) GetLevel() CIAppPipelineEventJobLevel`

GetLevel returns the Level field if non-nil, zero value otherwise.

### GetLevelOk

`func (o *CIAppPipelineEventJob) GetLevelOk() (*CIAppPipelineEventJobLevel, bool)`

GetLevelOk returns a tuple with the Level field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLevel

`func (o *CIAppPipelineEventJob) SetLevel(v CIAppPipelineEventJobLevel)`

SetLevel sets Level field to given value.


### GetMetrics

`func (o *CIAppPipelineEventJob) GetMetrics() []string`

GetMetrics returns the Metrics field if non-nil, zero value otherwise.

### GetMetricsOk

`func (o *CIAppPipelineEventJob) GetMetricsOk() (*[]string, bool)`

GetMetricsOk returns a tuple with the Metrics field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetrics

`func (o *CIAppPipelineEventJob) SetMetrics(v []string)`

SetMetrics sets Metrics field to given value.

### HasMetrics

`func (o *CIAppPipelineEventJob) HasMetrics() bool`

HasMetrics returns a boolean if a field has been set.

### SetMetricsNil

`func (o *CIAppPipelineEventJob) SetMetricsNil(b bool)`

 SetMetricsNil sets the value for Metrics to be an explicit nil

### UnsetMetrics
`func (o *CIAppPipelineEventJob) UnsetMetrics()`

UnsetMetrics ensures that no value is present for Metrics, not even an explicit nil
### GetName

`func (o *CIAppPipelineEventJob) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *CIAppPipelineEventJob) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *CIAppPipelineEventJob) SetName(v string)`

SetName sets Name field to given value.


### GetNode

`func (o *CIAppPipelineEventJob) GetNode() CIAppHostInfo`

GetNode returns the Node field if non-nil, zero value otherwise.

### GetNodeOk

`func (o *CIAppPipelineEventJob) GetNodeOk() (*CIAppHostInfo, bool)`

GetNodeOk returns a tuple with the Node field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNode

`func (o *CIAppPipelineEventJob) SetNode(v CIAppHostInfo)`

SetNode sets Node field to given value.

### HasNode

`func (o *CIAppPipelineEventJob) HasNode() bool`

HasNode returns a boolean if a field has been set.

### SetNodeNil

`func (o *CIAppPipelineEventJob) SetNodeNil(b bool)`

 SetNodeNil sets the value for Node to be an explicit nil

### UnsetNode
`func (o *CIAppPipelineEventJob) UnsetNode()`

UnsetNode ensures that no value is present for Node, not even an explicit nil
### GetParameters

`func (o *CIAppPipelineEventJob) GetParameters() map[string]string`

GetParameters returns the Parameters field if non-nil, zero value otherwise.

### GetParametersOk

`func (o *CIAppPipelineEventJob) GetParametersOk() (*map[string]string, bool)`

GetParametersOk returns a tuple with the Parameters field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetParameters

`func (o *CIAppPipelineEventJob) SetParameters(v map[string]string)`

SetParameters sets Parameters field to given value.

### HasParameters

`func (o *CIAppPipelineEventJob) HasParameters() bool`

HasParameters returns a boolean if a field has been set.

### SetParametersNil

`func (o *CIAppPipelineEventJob) SetParametersNil(b bool)`

 SetParametersNil sets the value for Parameters to be an explicit nil

### UnsetParameters
`func (o *CIAppPipelineEventJob) UnsetParameters()`

UnsetParameters ensures that no value is present for Parameters, not even an explicit nil
### GetPipelineName

`func (o *CIAppPipelineEventJob) GetPipelineName() string`

GetPipelineName returns the PipelineName field if non-nil, zero value otherwise.

### GetPipelineNameOk

`func (o *CIAppPipelineEventJob) GetPipelineNameOk() (*string, bool)`

GetPipelineNameOk returns a tuple with the PipelineName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPipelineName

`func (o *CIAppPipelineEventJob) SetPipelineName(v string)`

SetPipelineName sets PipelineName field to given value.


### GetPipelineUniqueId

`func (o *CIAppPipelineEventJob) GetPipelineUniqueId() string`

GetPipelineUniqueId returns the PipelineUniqueId field if non-nil, zero value otherwise.

### GetPipelineUniqueIdOk

`func (o *CIAppPipelineEventJob) GetPipelineUniqueIdOk() (*string, bool)`

GetPipelineUniqueIdOk returns a tuple with the PipelineUniqueId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPipelineUniqueId

`func (o *CIAppPipelineEventJob) SetPipelineUniqueId(v string)`

SetPipelineUniqueId sets PipelineUniqueId field to given value.


### GetQueueTime

`func (o *CIAppPipelineEventJob) GetQueueTime() int64`

GetQueueTime returns the QueueTime field if non-nil, zero value otherwise.

### GetQueueTimeOk

`func (o *CIAppPipelineEventJob) GetQueueTimeOk() (*int64, bool)`

GetQueueTimeOk returns a tuple with the QueueTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQueueTime

`func (o *CIAppPipelineEventJob) SetQueueTime(v int64)`

SetQueueTime sets QueueTime field to given value.

### HasQueueTime

`func (o *CIAppPipelineEventJob) HasQueueTime() bool`

HasQueueTime returns a boolean if a field has been set.

### SetQueueTimeNil

`func (o *CIAppPipelineEventJob) SetQueueTimeNil(b bool)`

 SetQueueTimeNil sets the value for QueueTime to be an explicit nil

### UnsetQueueTime
`func (o *CIAppPipelineEventJob) UnsetQueueTime()`

UnsetQueueTime ensures that no value is present for QueueTime, not even an explicit nil
### GetStageId

`func (o *CIAppPipelineEventJob) GetStageId() string`

GetStageId returns the StageId field if non-nil, zero value otherwise.

### GetStageIdOk

`func (o *CIAppPipelineEventJob) GetStageIdOk() (*string, bool)`

GetStageIdOk returns a tuple with the StageId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStageId

`func (o *CIAppPipelineEventJob) SetStageId(v string)`

SetStageId sets StageId field to given value.

### HasStageId

`func (o *CIAppPipelineEventJob) HasStageId() bool`

HasStageId returns a boolean if a field has been set.

### SetStageIdNil

`func (o *CIAppPipelineEventJob) SetStageIdNil(b bool)`

 SetStageIdNil sets the value for StageId to be an explicit nil

### UnsetStageId
`func (o *CIAppPipelineEventJob) UnsetStageId()`

UnsetStageId ensures that no value is present for StageId, not even an explicit nil
### GetStageName

`func (o *CIAppPipelineEventJob) GetStageName() string`

GetStageName returns the StageName field if non-nil, zero value otherwise.

### GetStageNameOk

`func (o *CIAppPipelineEventJob) GetStageNameOk() (*string, bool)`

GetStageNameOk returns a tuple with the StageName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStageName

`func (o *CIAppPipelineEventJob) SetStageName(v string)`

SetStageName sets StageName field to given value.

### HasStageName

`func (o *CIAppPipelineEventJob) HasStageName() bool`

HasStageName returns a boolean if a field has been set.

### SetStageNameNil

`func (o *CIAppPipelineEventJob) SetStageNameNil(b bool)`

 SetStageNameNil sets the value for StageName to be an explicit nil

### UnsetStageName
`func (o *CIAppPipelineEventJob) UnsetStageName()`

UnsetStageName ensures that no value is present for StageName, not even an explicit nil
### GetStart

`func (o *CIAppPipelineEventJob) GetStart() time.Time`

GetStart returns the Start field if non-nil, zero value otherwise.

### GetStartOk

`func (o *CIAppPipelineEventJob) GetStartOk() (*time.Time, bool)`

GetStartOk returns a tuple with the Start field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStart

`func (o *CIAppPipelineEventJob) SetStart(v time.Time)`

SetStart sets Start field to given value.


### GetStatus

`func (o *CIAppPipelineEventJob) GetStatus() CIAppPipelineEventJobStatus`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *CIAppPipelineEventJob) GetStatusOk() (*CIAppPipelineEventJobStatus, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *CIAppPipelineEventJob) SetStatus(v CIAppPipelineEventJobStatus)`

SetStatus sets Status field to given value.


### GetTags

`func (o *CIAppPipelineEventJob) GetTags() []string`

GetTags returns the Tags field if non-nil, zero value otherwise.

### GetTagsOk

`func (o *CIAppPipelineEventJob) GetTagsOk() (*[]string, bool)`

GetTagsOk returns a tuple with the Tags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTags

`func (o *CIAppPipelineEventJob) SetTags(v []string)`

SetTags sets Tags field to given value.

### HasTags

`func (o *CIAppPipelineEventJob) HasTags() bool`

HasTags returns a boolean if a field has been set.

### SetTagsNil

`func (o *CIAppPipelineEventJob) SetTagsNil(b bool)`

 SetTagsNil sets the value for Tags to be an explicit nil

### UnsetTags
`func (o *CIAppPipelineEventJob) UnsetTags()`

UnsetTags ensures that no value is present for Tags, not even an explicit nil
### GetUrl

`func (o *CIAppPipelineEventJob) GetUrl() string`

GetUrl returns the Url field if non-nil, zero value otherwise.

### GetUrlOk

`func (o *CIAppPipelineEventJob) GetUrlOk() (*string, bool)`

GetUrlOk returns a tuple with the Url field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrl

`func (o *CIAppPipelineEventJob) SetUrl(v string)`

SetUrl sets Url field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


