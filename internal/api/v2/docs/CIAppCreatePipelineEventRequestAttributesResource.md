# CIAppCreatePipelineEventRequestAttributesResource

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**End** | **time.Time** | Time when the step run finished. The time format must be RFC3339. | 
**Error** | Pointer to [**NullableCIAppCIError**](CIAppCIError.md) |  | [optional] 
**Git** | Pointer to [**NullableCIAppGitInfo**](CIAppGitInfo.md) |  | [optional] 
**IsManual** | Pointer to **NullableBool** | Whether or not the pipeline was triggered manually by the user. | [optional] 
**IsResumed** | Pointer to **NullableBool** | Whether or not the pipeline was resumed after being blocked. | [optional] 
**Level** | [**CIAppPipelineEventStepLevel**](CIAppPipelineEventStepLevel.md) |  | [default to STEP]
**Metrics** | Pointer to **[]string** | A list of user-defined metrics. The metrics must follow the &#x60;key:value&#x60; pattern and the value must be numeric. | [optional] 
**Name** | **string** | The name for the step. | 
**Node** | Pointer to [**NullableCIAppHostInfo**](CIAppHostInfo.md) |  | [optional] 
**Parameters** | Pointer to **map[string]string** | A map of key-value parameters or environment variables that were defined for the pipeline. | [optional] 
**ParentPipeline** | Pointer to [**NullableCIAppPipelineEventParentPipeline**](CIAppPipelineEventParentPipeline.md) |  | [optional] 
**PartialRetry** | **bool** | Whether or not the pipeline was a partial retry of a previous attempt. A partial retry is one which only runs a subset of the original jobs. | 
**PipelineId** | Pointer to **string** | Any ID used in the provider to identify the pipeline run even if it is not unique across retries. If the &#x60;pipeline_id&#x60; is unique, then both &#x60;unique_id&#x60; and &#x60;pipeline_id&#x60; can be set to the same value. | [optional] 
**PreviousAttempt** | Pointer to [**NullableCIAppPipelineEventPreviousPipeline**](CIAppPipelineEventPreviousPipeline.md) |  | [optional] 
**QueueTime** | Pointer to **NullableInt64** | The queue time in milliseconds, if applicable. | [optional] 
**Start** | **time.Time** | Time when the step run started. The time format must be RFC3339. | 
**Status** | [**CIAppPipelineEventStepStatus**](CIAppPipelineEventStepStatus.md) |  | 
**Tags** | Pointer to **[]string** | A list of user-defined tags. The tags must follow the &#x60;key:value&#x60; pattern. | [optional] 
**UniqueId** | **string** | UUID of the pipeline run. The ID has to be the same as the finished pipeline. | 
**Url** | **NullableString** | The URL to look at the step in the CI provider UI. | 
**Dependencies** | Pointer to **[]string** | A list of job IDs that this job depends on. | [optional] 
**Id** | **string** | UUID for the step. It has to be unique within each pipeline execution. | 
**PipelineName** | **string** | The parent pipeline name. | 
**PipelineUniqueId** | **string** | The parent pipeline UUID. | 
**StageId** | Pointer to **NullableString** | The parent stage UUID (if applicable). | [optional] 
**StageName** | Pointer to **NullableString** | The parent stage name (if applicable). | [optional] 
**JobId** | Pointer to **NullableString** | The parent job UUID (if applicable). | [optional] 
**JobName** | Pointer to **NullableString** | The parent job name (if applicable). | [optional] 

## Methods

### NewCIAppCreatePipelineEventRequestAttributesResource

`func NewCIAppCreatePipelineEventRequestAttributesResource(end time.Time, level CIAppPipelineEventStepLevel, name string, partialRetry bool, start time.Time, status CIAppPipelineEventStepStatus, uniqueId string, url NullableString, id string, pipelineName string, pipelineUniqueId string, ) *CIAppCreatePipelineEventRequestAttributesResource`

NewCIAppCreatePipelineEventRequestAttributesResource instantiates a new CIAppCreatePipelineEventRequestAttributesResource object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCIAppCreatePipelineEventRequestAttributesResourceWithDefaults

`func NewCIAppCreatePipelineEventRequestAttributesResourceWithDefaults() *CIAppCreatePipelineEventRequestAttributesResource`

NewCIAppCreatePipelineEventRequestAttributesResourceWithDefaults instantiates a new CIAppCreatePipelineEventRequestAttributesResource object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEnd

`func (o *CIAppCreatePipelineEventRequestAttributesResource) GetEnd() time.Time`

GetEnd returns the End field if non-nil, zero value otherwise.

### GetEndOk

`func (o *CIAppCreatePipelineEventRequestAttributesResource) GetEndOk() (*time.Time, bool)`

GetEndOk returns a tuple with the End field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnd

`func (o *CIAppCreatePipelineEventRequestAttributesResource) SetEnd(v time.Time)`

SetEnd sets End field to given value.


### GetError

`func (o *CIAppCreatePipelineEventRequestAttributesResource) GetError() CIAppCIError`

GetError returns the Error field if non-nil, zero value otherwise.

### GetErrorOk

`func (o *CIAppCreatePipelineEventRequestAttributesResource) GetErrorOk() (*CIAppCIError, bool)`

GetErrorOk returns a tuple with the Error field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetError

`func (o *CIAppCreatePipelineEventRequestAttributesResource) SetError(v CIAppCIError)`

SetError sets Error field to given value.

### HasError

`func (o *CIAppCreatePipelineEventRequestAttributesResource) HasError() bool`

HasError returns a boolean if a field has been set.

### SetErrorNil

`func (o *CIAppCreatePipelineEventRequestAttributesResource) SetErrorNil(b bool)`

 SetErrorNil sets the value for Error to be an explicit nil

### UnsetError
`func (o *CIAppCreatePipelineEventRequestAttributesResource) UnsetError()`

UnsetError ensures that no value is present for Error, not even an explicit nil
### GetGit

`func (o *CIAppCreatePipelineEventRequestAttributesResource) GetGit() CIAppGitInfo`

GetGit returns the Git field if non-nil, zero value otherwise.

### GetGitOk

`func (o *CIAppCreatePipelineEventRequestAttributesResource) GetGitOk() (*CIAppGitInfo, bool)`

GetGitOk returns a tuple with the Git field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGit

`func (o *CIAppCreatePipelineEventRequestAttributesResource) SetGit(v CIAppGitInfo)`

SetGit sets Git field to given value.

### HasGit

`func (o *CIAppCreatePipelineEventRequestAttributesResource) HasGit() bool`

HasGit returns a boolean if a field has been set.

### SetGitNil

`func (o *CIAppCreatePipelineEventRequestAttributesResource) SetGitNil(b bool)`

 SetGitNil sets the value for Git to be an explicit nil

### UnsetGit
`func (o *CIAppCreatePipelineEventRequestAttributesResource) UnsetGit()`

UnsetGit ensures that no value is present for Git, not even an explicit nil
### GetIsManual

`func (o *CIAppCreatePipelineEventRequestAttributesResource) GetIsManual() bool`

GetIsManual returns the IsManual field if non-nil, zero value otherwise.

### GetIsManualOk

`func (o *CIAppCreatePipelineEventRequestAttributesResource) GetIsManualOk() (*bool, bool)`

GetIsManualOk returns a tuple with the IsManual field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsManual

`func (o *CIAppCreatePipelineEventRequestAttributesResource) SetIsManual(v bool)`

SetIsManual sets IsManual field to given value.

### HasIsManual

`func (o *CIAppCreatePipelineEventRequestAttributesResource) HasIsManual() bool`

HasIsManual returns a boolean if a field has been set.

### SetIsManualNil

`func (o *CIAppCreatePipelineEventRequestAttributesResource) SetIsManualNil(b bool)`

 SetIsManualNil sets the value for IsManual to be an explicit nil

### UnsetIsManual
`func (o *CIAppCreatePipelineEventRequestAttributesResource) UnsetIsManual()`

UnsetIsManual ensures that no value is present for IsManual, not even an explicit nil
### GetIsResumed

`func (o *CIAppCreatePipelineEventRequestAttributesResource) GetIsResumed() bool`

GetIsResumed returns the IsResumed field if non-nil, zero value otherwise.

### GetIsResumedOk

`func (o *CIAppCreatePipelineEventRequestAttributesResource) GetIsResumedOk() (*bool, bool)`

GetIsResumedOk returns a tuple with the IsResumed field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsResumed

`func (o *CIAppCreatePipelineEventRequestAttributesResource) SetIsResumed(v bool)`

SetIsResumed sets IsResumed field to given value.

### HasIsResumed

`func (o *CIAppCreatePipelineEventRequestAttributesResource) HasIsResumed() bool`

HasIsResumed returns a boolean if a field has been set.

### SetIsResumedNil

`func (o *CIAppCreatePipelineEventRequestAttributesResource) SetIsResumedNil(b bool)`

 SetIsResumedNil sets the value for IsResumed to be an explicit nil

### UnsetIsResumed
`func (o *CIAppCreatePipelineEventRequestAttributesResource) UnsetIsResumed()`

UnsetIsResumed ensures that no value is present for IsResumed, not even an explicit nil
### GetLevel

`func (o *CIAppCreatePipelineEventRequestAttributesResource) GetLevel() CIAppPipelineEventStepLevel`

GetLevel returns the Level field if non-nil, zero value otherwise.

### GetLevelOk

`func (o *CIAppCreatePipelineEventRequestAttributesResource) GetLevelOk() (*CIAppPipelineEventStepLevel, bool)`

GetLevelOk returns a tuple with the Level field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLevel

`func (o *CIAppCreatePipelineEventRequestAttributesResource) SetLevel(v CIAppPipelineEventStepLevel)`

SetLevel sets Level field to given value.


### GetMetrics

`func (o *CIAppCreatePipelineEventRequestAttributesResource) GetMetrics() []string`

GetMetrics returns the Metrics field if non-nil, zero value otherwise.

### GetMetricsOk

`func (o *CIAppCreatePipelineEventRequestAttributesResource) GetMetricsOk() (*[]string, bool)`

GetMetricsOk returns a tuple with the Metrics field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetrics

`func (o *CIAppCreatePipelineEventRequestAttributesResource) SetMetrics(v []string)`

SetMetrics sets Metrics field to given value.

### HasMetrics

`func (o *CIAppCreatePipelineEventRequestAttributesResource) HasMetrics() bool`

HasMetrics returns a boolean if a field has been set.

### SetMetricsNil

`func (o *CIAppCreatePipelineEventRequestAttributesResource) SetMetricsNil(b bool)`

 SetMetricsNil sets the value for Metrics to be an explicit nil

### UnsetMetrics
`func (o *CIAppCreatePipelineEventRequestAttributesResource) UnsetMetrics()`

UnsetMetrics ensures that no value is present for Metrics, not even an explicit nil
### GetName

`func (o *CIAppCreatePipelineEventRequestAttributesResource) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *CIAppCreatePipelineEventRequestAttributesResource) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *CIAppCreatePipelineEventRequestAttributesResource) SetName(v string)`

SetName sets Name field to given value.


### GetNode

`func (o *CIAppCreatePipelineEventRequestAttributesResource) GetNode() CIAppHostInfo`

GetNode returns the Node field if non-nil, zero value otherwise.

### GetNodeOk

`func (o *CIAppCreatePipelineEventRequestAttributesResource) GetNodeOk() (*CIAppHostInfo, bool)`

GetNodeOk returns a tuple with the Node field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNode

`func (o *CIAppCreatePipelineEventRequestAttributesResource) SetNode(v CIAppHostInfo)`

SetNode sets Node field to given value.

### HasNode

`func (o *CIAppCreatePipelineEventRequestAttributesResource) HasNode() bool`

HasNode returns a boolean if a field has been set.

### SetNodeNil

`func (o *CIAppCreatePipelineEventRequestAttributesResource) SetNodeNil(b bool)`

 SetNodeNil sets the value for Node to be an explicit nil

### UnsetNode
`func (o *CIAppCreatePipelineEventRequestAttributesResource) UnsetNode()`

UnsetNode ensures that no value is present for Node, not even an explicit nil
### GetParameters

`func (o *CIAppCreatePipelineEventRequestAttributesResource) GetParameters() map[string]string`

GetParameters returns the Parameters field if non-nil, zero value otherwise.

### GetParametersOk

`func (o *CIAppCreatePipelineEventRequestAttributesResource) GetParametersOk() (*map[string]string, bool)`

GetParametersOk returns a tuple with the Parameters field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetParameters

`func (o *CIAppCreatePipelineEventRequestAttributesResource) SetParameters(v map[string]string)`

SetParameters sets Parameters field to given value.

### HasParameters

`func (o *CIAppCreatePipelineEventRequestAttributesResource) HasParameters() bool`

HasParameters returns a boolean if a field has been set.

### SetParametersNil

`func (o *CIAppCreatePipelineEventRequestAttributesResource) SetParametersNil(b bool)`

 SetParametersNil sets the value for Parameters to be an explicit nil

### UnsetParameters
`func (o *CIAppCreatePipelineEventRequestAttributesResource) UnsetParameters()`

UnsetParameters ensures that no value is present for Parameters, not even an explicit nil
### GetParentPipeline

`func (o *CIAppCreatePipelineEventRequestAttributesResource) GetParentPipeline() CIAppPipelineEventParentPipeline`

GetParentPipeline returns the ParentPipeline field if non-nil, zero value otherwise.

### GetParentPipelineOk

`func (o *CIAppCreatePipelineEventRequestAttributesResource) GetParentPipelineOk() (*CIAppPipelineEventParentPipeline, bool)`

GetParentPipelineOk returns a tuple with the ParentPipeline field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetParentPipeline

`func (o *CIAppCreatePipelineEventRequestAttributesResource) SetParentPipeline(v CIAppPipelineEventParentPipeline)`

SetParentPipeline sets ParentPipeline field to given value.

### HasParentPipeline

`func (o *CIAppCreatePipelineEventRequestAttributesResource) HasParentPipeline() bool`

HasParentPipeline returns a boolean if a field has been set.

### SetParentPipelineNil

`func (o *CIAppCreatePipelineEventRequestAttributesResource) SetParentPipelineNil(b bool)`

 SetParentPipelineNil sets the value for ParentPipeline to be an explicit nil

### UnsetParentPipeline
`func (o *CIAppCreatePipelineEventRequestAttributesResource) UnsetParentPipeline()`

UnsetParentPipeline ensures that no value is present for ParentPipeline, not even an explicit nil
### GetPartialRetry

`func (o *CIAppCreatePipelineEventRequestAttributesResource) GetPartialRetry() bool`

GetPartialRetry returns the PartialRetry field if non-nil, zero value otherwise.

### GetPartialRetryOk

`func (o *CIAppCreatePipelineEventRequestAttributesResource) GetPartialRetryOk() (*bool, bool)`

GetPartialRetryOk returns a tuple with the PartialRetry field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPartialRetry

`func (o *CIAppCreatePipelineEventRequestAttributesResource) SetPartialRetry(v bool)`

SetPartialRetry sets PartialRetry field to given value.


### GetPipelineId

`func (o *CIAppCreatePipelineEventRequestAttributesResource) GetPipelineId() string`

GetPipelineId returns the PipelineId field if non-nil, zero value otherwise.

### GetPipelineIdOk

`func (o *CIAppCreatePipelineEventRequestAttributesResource) GetPipelineIdOk() (*string, bool)`

GetPipelineIdOk returns a tuple with the PipelineId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPipelineId

`func (o *CIAppCreatePipelineEventRequestAttributesResource) SetPipelineId(v string)`

SetPipelineId sets PipelineId field to given value.

### HasPipelineId

`func (o *CIAppCreatePipelineEventRequestAttributesResource) HasPipelineId() bool`

HasPipelineId returns a boolean if a field has been set.

### GetPreviousAttempt

`func (o *CIAppCreatePipelineEventRequestAttributesResource) GetPreviousAttempt() CIAppPipelineEventPreviousPipeline`

GetPreviousAttempt returns the PreviousAttempt field if non-nil, zero value otherwise.

### GetPreviousAttemptOk

`func (o *CIAppCreatePipelineEventRequestAttributesResource) GetPreviousAttemptOk() (*CIAppPipelineEventPreviousPipeline, bool)`

GetPreviousAttemptOk returns a tuple with the PreviousAttempt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPreviousAttempt

`func (o *CIAppCreatePipelineEventRequestAttributesResource) SetPreviousAttempt(v CIAppPipelineEventPreviousPipeline)`

SetPreviousAttempt sets PreviousAttempt field to given value.

### HasPreviousAttempt

`func (o *CIAppCreatePipelineEventRequestAttributesResource) HasPreviousAttempt() bool`

HasPreviousAttempt returns a boolean if a field has been set.

### SetPreviousAttemptNil

`func (o *CIAppCreatePipelineEventRequestAttributesResource) SetPreviousAttemptNil(b bool)`

 SetPreviousAttemptNil sets the value for PreviousAttempt to be an explicit nil

### UnsetPreviousAttempt
`func (o *CIAppCreatePipelineEventRequestAttributesResource) UnsetPreviousAttempt()`

UnsetPreviousAttempt ensures that no value is present for PreviousAttempt, not even an explicit nil
### GetQueueTime

`func (o *CIAppCreatePipelineEventRequestAttributesResource) GetQueueTime() int64`

GetQueueTime returns the QueueTime field if non-nil, zero value otherwise.

### GetQueueTimeOk

`func (o *CIAppCreatePipelineEventRequestAttributesResource) GetQueueTimeOk() (*int64, bool)`

GetQueueTimeOk returns a tuple with the QueueTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQueueTime

`func (o *CIAppCreatePipelineEventRequestAttributesResource) SetQueueTime(v int64)`

SetQueueTime sets QueueTime field to given value.

### HasQueueTime

`func (o *CIAppCreatePipelineEventRequestAttributesResource) HasQueueTime() bool`

HasQueueTime returns a boolean if a field has been set.

### SetQueueTimeNil

`func (o *CIAppCreatePipelineEventRequestAttributesResource) SetQueueTimeNil(b bool)`

 SetQueueTimeNil sets the value for QueueTime to be an explicit nil

### UnsetQueueTime
`func (o *CIAppCreatePipelineEventRequestAttributesResource) UnsetQueueTime()`

UnsetQueueTime ensures that no value is present for QueueTime, not even an explicit nil
### GetStart

`func (o *CIAppCreatePipelineEventRequestAttributesResource) GetStart() time.Time`

GetStart returns the Start field if non-nil, zero value otherwise.

### GetStartOk

`func (o *CIAppCreatePipelineEventRequestAttributesResource) GetStartOk() (*time.Time, bool)`

GetStartOk returns a tuple with the Start field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStart

`func (o *CIAppCreatePipelineEventRequestAttributesResource) SetStart(v time.Time)`

SetStart sets Start field to given value.


### GetStatus

`func (o *CIAppCreatePipelineEventRequestAttributesResource) GetStatus() CIAppPipelineEventStepStatus`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *CIAppCreatePipelineEventRequestAttributesResource) GetStatusOk() (*CIAppPipelineEventStepStatus, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *CIAppCreatePipelineEventRequestAttributesResource) SetStatus(v CIAppPipelineEventStepStatus)`

SetStatus sets Status field to given value.


### GetTags

`func (o *CIAppCreatePipelineEventRequestAttributesResource) GetTags() []string`

GetTags returns the Tags field if non-nil, zero value otherwise.

### GetTagsOk

`func (o *CIAppCreatePipelineEventRequestAttributesResource) GetTagsOk() (*[]string, bool)`

GetTagsOk returns a tuple with the Tags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTags

`func (o *CIAppCreatePipelineEventRequestAttributesResource) SetTags(v []string)`

SetTags sets Tags field to given value.

### HasTags

`func (o *CIAppCreatePipelineEventRequestAttributesResource) HasTags() bool`

HasTags returns a boolean if a field has been set.

### SetTagsNil

`func (o *CIAppCreatePipelineEventRequestAttributesResource) SetTagsNil(b bool)`

 SetTagsNil sets the value for Tags to be an explicit nil

### UnsetTags
`func (o *CIAppCreatePipelineEventRequestAttributesResource) UnsetTags()`

UnsetTags ensures that no value is present for Tags, not even an explicit nil
### GetUniqueId

`func (o *CIAppCreatePipelineEventRequestAttributesResource) GetUniqueId() string`

GetUniqueId returns the UniqueId field if non-nil, zero value otherwise.

### GetUniqueIdOk

`func (o *CIAppCreatePipelineEventRequestAttributesResource) GetUniqueIdOk() (*string, bool)`

GetUniqueIdOk returns a tuple with the UniqueId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUniqueId

`func (o *CIAppCreatePipelineEventRequestAttributesResource) SetUniqueId(v string)`

SetUniqueId sets UniqueId field to given value.


### GetUrl

`func (o *CIAppCreatePipelineEventRequestAttributesResource) GetUrl() string`

GetUrl returns the Url field if non-nil, zero value otherwise.

### GetUrlOk

`func (o *CIAppCreatePipelineEventRequestAttributesResource) GetUrlOk() (*string, bool)`

GetUrlOk returns a tuple with the Url field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrl

`func (o *CIAppCreatePipelineEventRequestAttributesResource) SetUrl(v string)`

SetUrl sets Url field to given value.


### SetUrlNil

`func (o *CIAppCreatePipelineEventRequestAttributesResource) SetUrlNil(b bool)`

 SetUrlNil sets the value for Url to be an explicit nil

### UnsetUrl
`func (o *CIAppCreatePipelineEventRequestAttributesResource) UnsetUrl()`

UnsetUrl ensures that no value is present for Url, not even an explicit nil
### GetDependencies

`func (o *CIAppCreatePipelineEventRequestAttributesResource) GetDependencies() []string`

GetDependencies returns the Dependencies field if non-nil, zero value otherwise.

### GetDependenciesOk

`func (o *CIAppCreatePipelineEventRequestAttributesResource) GetDependenciesOk() (*[]string, bool)`

GetDependenciesOk returns a tuple with the Dependencies field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDependencies

`func (o *CIAppCreatePipelineEventRequestAttributesResource) SetDependencies(v []string)`

SetDependencies sets Dependencies field to given value.

### HasDependencies

`func (o *CIAppCreatePipelineEventRequestAttributesResource) HasDependencies() bool`

HasDependencies returns a boolean if a field has been set.

### SetDependenciesNil

`func (o *CIAppCreatePipelineEventRequestAttributesResource) SetDependenciesNil(b bool)`

 SetDependenciesNil sets the value for Dependencies to be an explicit nil

### UnsetDependencies
`func (o *CIAppCreatePipelineEventRequestAttributesResource) UnsetDependencies()`

UnsetDependencies ensures that no value is present for Dependencies, not even an explicit nil
### GetId

`func (o *CIAppCreatePipelineEventRequestAttributesResource) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *CIAppCreatePipelineEventRequestAttributesResource) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *CIAppCreatePipelineEventRequestAttributesResource) SetId(v string)`

SetId sets Id field to given value.


### GetPipelineName

`func (o *CIAppCreatePipelineEventRequestAttributesResource) GetPipelineName() string`

GetPipelineName returns the PipelineName field if non-nil, zero value otherwise.

### GetPipelineNameOk

`func (o *CIAppCreatePipelineEventRequestAttributesResource) GetPipelineNameOk() (*string, bool)`

GetPipelineNameOk returns a tuple with the PipelineName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPipelineName

`func (o *CIAppCreatePipelineEventRequestAttributesResource) SetPipelineName(v string)`

SetPipelineName sets PipelineName field to given value.


### GetPipelineUniqueId

`func (o *CIAppCreatePipelineEventRequestAttributesResource) GetPipelineUniqueId() string`

GetPipelineUniqueId returns the PipelineUniqueId field if non-nil, zero value otherwise.

### GetPipelineUniqueIdOk

`func (o *CIAppCreatePipelineEventRequestAttributesResource) GetPipelineUniqueIdOk() (*string, bool)`

GetPipelineUniqueIdOk returns a tuple with the PipelineUniqueId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPipelineUniqueId

`func (o *CIAppCreatePipelineEventRequestAttributesResource) SetPipelineUniqueId(v string)`

SetPipelineUniqueId sets PipelineUniqueId field to given value.


### GetStageId

`func (o *CIAppCreatePipelineEventRequestAttributesResource) GetStageId() string`

GetStageId returns the StageId field if non-nil, zero value otherwise.

### GetStageIdOk

`func (o *CIAppCreatePipelineEventRequestAttributesResource) GetStageIdOk() (*string, bool)`

GetStageIdOk returns a tuple with the StageId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStageId

`func (o *CIAppCreatePipelineEventRequestAttributesResource) SetStageId(v string)`

SetStageId sets StageId field to given value.

### HasStageId

`func (o *CIAppCreatePipelineEventRequestAttributesResource) HasStageId() bool`

HasStageId returns a boolean if a field has been set.

### SetStageIdNil

`func (o *CIAppCreatePipelineEventRequestAttributesResource) SetStageIdNil(b bool)`

 SetStageIdNil sets the value for StageId to be an explicit nil

### UnsetStageId
`func (o *CIAppCreatePipelineEventRequestAttributesResource) UnsetStageId()`

UnsetStageId ensures that no value is present for StageId, not even an explicit nil
### GetStageName

`func (o *CIAppCreatePipelineEventRequestAttributesResource) GetStageName() string`

GetStageName returns the StageName field if non-nil, zero value otherwise.

### GetStageNameOk

`func (o *CIAppCreatePipelineEventRequestAttributesResource) GetStageNameOk() (*string, bool)`

GetStageNameOk returns a tuple with the StageName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStageName

`func (o *CIAppCreatePipelineEventRequestAttributesResource) SetStageName(v string)`

SetStageName sets StageName field to given value.

### HasStageName

`func (o *CIAppCreatePipelineEventRequestAttributesResource) HasStageName() bool`

HasStageName returns a boolean if a field has been set.

### SetStageNameNil

`func (o *CIAppCreatePipelineEventRequestAttributesResource) SetStageNameNil(b bool)`

 SetStageNameNil sets the value for StageName to be an explicit nil

### UnsetStageName
`func (o *CIAppCreatePipelineEventRequestAttributesResource) UnsetStageName()`

UnsetStageName ensures that no value is present for StageName, not even an explicit nil
### GetJobId

`func (o *CIAppCreatePipelineEventRequestAttributesResource) GetJobId() string`

GetJobId returns the JobId field if non-nil, zero value otherwise.

### GetJobIdOk

`func (o *CIAppCreatePipelineEventRequestAttributesResource) GetJobIdOk() (*string, bool)`

GetJobIdOk returns a tuple with the JobId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetJobId

`func (o *CIAppCreatePipelineEventRequestAttributesResource) SetJobId(v string)`

SetJobId sets JobId field to given value.

### HasJobId

`func (o *CIAppCreatePipelineEventRequestAttributesResource) HasJobId() bool`

HasJobId returns a boolean if a field has been set.

### SetJobIdNil

`func (o *CIAppCreatePipelineEventRequestAttributesResource) SetJobIdNil(b bool)`

 SetJobIdNil sets the value for JobId to be an explicit nil

### UnsetJobId
`func (o *CIAppCreatePipelineEventRequestAttributesResource) UnsetJobId()`

UnsetJobId ensures that no value is present for JobId, not even an explicit nil
### GetJobName

`func (o *CIAppCreatePipelineEventRequestAttributesResource) GetJobName() string`

GetJobName returns the JobName field if non-nil, zero value otherwise.

### GetJobNameOk

`func (o *CIAppCreatePipelineEventRequestAttributesResource) GetJobNameOk() (*string, bool)`

GetJobNameOk returns a tuple with the JobName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetJobName

`func (o *CIAppCreatePipelineEventRequestAttributesResource) SetJobName(v string)`

SetJobName sets JobName field to given value.

### HasJobName

`func (o *CIAppCreatePipelineEventRequestAttributesResource) HasJobName() bool`

HasJobName returns a boolean if a field has been set.

### SetJobNameNil

`func (o *CIAppCreatePipelineEventRequestAttributesResource) SetJobNameNil(b bool)`

 SetJobNameNil sets the value for JobName to be an explicit nil

### UnsetJobName
`func (o *CIAppCreatePipelineEventRequestAttributesResource) UnsetJobName()`

UnsetJobName ensures that no value is present for JobName, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


