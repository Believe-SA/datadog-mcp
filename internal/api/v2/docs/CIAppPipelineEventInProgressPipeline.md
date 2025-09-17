# CIAppPipelineEventInProgressPipeline

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Error** | Pointer to [**NullableCIAppCIError**](CIAppCIError.md) |  | [optional] 
**Git** | Pointer to [**NullableCIAppGitInfo**](CIAppGitInfo.md) |  | [optional] 
**IsManual** | Pointer to **NullableBool** | Whether or not the pipeline was triggered manually by the user. | [optional] 
**IsResumed** | Pointer to **NullableBool** | Whether or not the pipeline was resumed after being blocked. | [optional] 
**Level** | [**CIAppPipelineEventPipelineLevel**](CIAppPipelineEventPipelineLevel.md) |  | [default to PIPELINE]
**Metrics** | Pointer to **[]string** | A list of user-defined metrics. The metrics must follow the &#x60;key:value&#x60; pattern and the value must be numeric. | [optional] 
**Name** | **string** | Name of the pipeline. All pipeline runs for the builds should have the same name. | 
**Node** | Pointer to [**NullableCIAppHostInfo**](CIAppHostInfo.md) |  | [optional] 
**Parameters** | Pointer to **map[string]string** | A map of key-value parameters or environment variables that were defined for the pipeline. | [optional] 
**ParentPipeline** | Pointer to [**NullableCIAppPipelineEventParentPipeline**](CIAppPipelineEventParentPipeline.md) |  | [optional] 
**PartialRetry** | **bool** | Whether or not the pipeline was a partial retry of a previous attempt. A partial retry is one which only runs a subset of the original jobs. | 
**PipelineId** | Pointer to **string** | Any ID used in the provider to identify the pipeline run even if it is not unique across retries. If the &#x60;pipeline_id&#x60; is unique, then both &#x60;unique_id&#x60; and &#x60;pipeline_id&#x60; can be set to the same value. | [optional] 
**PreviousAttempt** | Pointer to [**NullableCIAppPipelineEventPreviousPipeline**](CIAppPipelineEventPreviousPipeline.md) |  | [optional] 
**QueueTime** | Pointer to **NullableInt64** | The queue time in milliseconds, if applicable. | [optional] 
**Start** | **time.Time** | Time when the pipeline run started (it should not include any queue time). The time format must be RFC3339. | 
**Status** | [**CIAppPipelineEventPipelineInProgressStatus**](CIAppPipelineEventPipelineInProgressStatus.md) |  | 
**Tags** | Pointer to **[]string** | A list of user-defined tags. The tags must follow the &#x60;key:value&#x60; pattern. | [optional] 
**UniqueId** | **string** | UUID of the pipeline run. The ID has to be the same as the finished pipeline. | 
**Url** | **string** | The URL to look at the pipeline in the CI provider UI. | 

## Methods

### NewCIAppPipelineEventInProgressPipeline

`func NewCIAppPipelineEventInProgressPipeline(level CIAppPipelineEventPipelineLevel, name string, partialRetry bool, start time.Time, status CIAppPipelineEventPipelineInProgressStatus, uniqueId string, url string, ) *CIAppPipelineEventInProgressPipeline`

NewCIAppPipelineEventInProgressPipeline instantiates a new CIAppPipelineEventInProgressPipeline object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCIAppPipelineEventInProgressPipelineWithDefaults

`func NewCIAppPipelineEventInProgressPipelineWithDefaults() *CIAppPipelineEventInProgressPipeline`

NewCIAppPipelineEventInProgressPipelineWithDefaults instantiates a new CIAppPipelineEventInProgressPipeline object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetError

`func (o *CIAppPipelineEventInProgressPipeline) GetError() CIAppCIError`

GetError returns the Error field if non-nil, zero value otherwise.

### GetErrorOk

`func (o *CIAppPipelineEventInProgressPipeline) GetErrorOk() (*CIAppCIError, bool)`

GetErrorOk returns a tuple with the Error field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetError

`func (o *CIAppPipelineEventInProgressPipeline) SetError(v CIAppCIError)`

SetError sets Error field to given value.

### HasError

`func (o *CIAppPipelineEventInProgressPipeline) HasError() bool`

HasError returns a boolean if a field has been set.

### SetErrorNil

`func (o *CIAppPipelineEventInProgressPipeline) SetErrorNil(b bool)`

 SetErrorNil sets the value for Error to be an explicit nil

### UnsetError
`func (o *CIAppPipelineEventInProgressPipeline) UnsetError()`

UnsetError ensures that no value is present for Error, not even an explicit nil
### GetGit

`func (o *CIAppPipelineEventInProgressPipeline) GetGit() CIAppGitInfo`

GetGit returns the Git field if non-nil, zero value otherwise.

### GetGitOk

`func (o *CIAppPipelineEventInProgressPipeline) GetGitOk() (*CIAppGitInfo, bool)`

GetGitOk returns a tuple with the Git field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGit

`func (o *CIAppPipelineEventInProgressPipeline) SetGit(v CIAppGitInfo)`

SetGit sets Git field to given value.

### HasGit

`func (o *CIAppPipelineEventInProgressPipeline) HasGit() bool`

HasGit returns a boolean if a field has been set.

### SetGitNil

`func (o *CIAppPipelineEventInProgressPipeline) SetGitNil(b bool)`

 SetGitNil sets the value for Git to be an explicit nil

### UnsetGit
`func (o *CIAppPipelineEventInProgressPipeline) UnsetGit()`

UnsetGit ensures that no value is present for Git, not even an explicit nil
### GetIsManual

`func (o *CIAppPipelineEventInProgressPipeline) GetIsManual() bool`

GetIsManual returns the IsManual field if non-nil, zero value otherwise.

### GetIsManualOk

`func (o *CIAppPipelineEventInProgressPipeline) GetIsManualOk() (*bool, bool)`

GetIsManualOk returns a tuple with the IsManual field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsManual

`func (o *CIAppPipelineEventInProgressPipeline) SetIsManual(v bool)`

SetIsManual sets IsManual field to given value.

### HasIsManual

`func (o *CIAppPipelineEventInProgressPipeline) HasIsManual() bool`

HasIsManual returns a boolean if a field has been set.

### SetIsManualNil

`func (o *CIAppPipelineEventInProgressPipeline) SetIsManualNil(b bool)`

 SetIsManualNil sets the value for IsManual to be an explicit nil

### UnsetIsManual
`func (o *CIAppPipelineEventInProgressPipeline) UnsetIsManual()`

UnsetIsManual ensures that no value is present for IsManual, not even an explicit nil
### GetIsResumed

`func (o *CIAppPipelineEventInProgressPipeline) GetIsResumed() bool`

GetIsResumed returns the IsResumed field if non-nil, zero value otherwise.

### GetIsResumedOk

`func (o *CIAppPipelineEventInProgressPipeline) GetIsResumedOk() (*bool, bool)`

GetIsResumedOk returns a tuple with the IsResumed field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsResumed

`func (o *CIAppPipelineEventInProgressPipeline) SetIsResumed(v bool)`

SetIsResumed sets IsResumed field to given value.

### HasIsResumed

`func (o *CIAppPipelineEventInProgressPipeline) HasIsResumed() bool`

HasIsResumed returns a boolean if a field has been set.

### SetIsResumedNil

`func (o *CIAppPipelineEventInProgressPipeline) SetIsResumedNil(b bool)`

 SetIsResumedNil sets the value for IsResumed to be an explicit nil

### UnsetIsResumed
`func (o *CIAppPipelineEventInProgressPipeline) UnsetIsResumed()`

UnsetIsResumed ensures that no value is present for IsResumed, not even an explicit nil
### GetLevel

`func (o *CIAppPipelineEventInProgressPipeline) GetLevel() CIAppPipelineEventPipelineLevel`

GetLevel returns the Level field if non-nil, zero value otherwise.

### GetLevelOk

`func (o *CIAppPipelineEventInProgressPipeline) GetLevelOk() (*CIAppPipelineEventPipelineLevel, bool)`

GetLevelOk returns a tuple with the Level field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLevel

`func (o *CIAppPipelineEventInProgressPipeline) SetLevel(v CIAppPipelineEventPipelineLevel)`

SetLevel sets Level field to given value.


### GetMetrics

`func (o *CIAppPipelineEventInProgressPipeline) GetMetrics() []string`

GetMetrics returns the Metrics field if non-nil, zero value otherwise.

### GetMetricsOk

`func (o *CIAppPipelineEventInProgressPipeline) GetMetricsOk() (*[]string, bool)`

GetMetricsOk returns a tuple with the Metrics field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetrics

`func (o *CIAppPipelineEventInProgressPipeline) SetMetrics(v []string)`

SetMetrics sets Metrics field to given value.

### HasMetrics

`func (o *CIAppPipelineEventInProgressPipeline) HasMetrics() bool`

HasMetrics returns a boolean if a field has been set.

### SetMetricsNil

`func (o *CIAppPipelineEventInProgressPipeline) SetMetricsNil(b bool)`

 SetMetricsNil sets the value for Metrics to be an explicit nil

### UnsetMetrics
`func (o *CIAppPipelineEventInProgressPipeline) UnsetMetrics()`

UnsetMetrics ensures that no value is present for Metrics, not even an explicit nil
### GetName

`func (o *CIAppPipelineEventInProgressPipeline) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *CIAppPipelineEventInProgressPipeline) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *CIAppPipelineEventInProgressPipeline) SetName(v string)`

SetName sets Name field to given value.


### GetNode

`func (o *CIAppPipelineEventInProgressPipeline) GetNode() CIAppHostInfo`

GetNode returns the Node field if non-nil, zero value otherwise.

### GetNodeOk

`func (o *CIAppPipelineEventInProgressPipeline) GetNodeOk() (*CIAppHostInfo, bool)`

GetNodeOk returns a tuple with the Node field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNode

`func (o *CIAppPipelineEventInProgressPipeline) SetNode(v CIAppHostInfo)`

SetNode sets Node field to given value.

### HasNode

`func (o *CIAppPipelineEventInProgressPipeline) HasNode() bool`

HasNode returns a boolean if a field has been set.

### SetNodeNil

`func (o *CIAppPipelineEventInProgressPipeline) SetNodeNil(b bool)`

 SetNodeNil sets the value for Node to be an explicit nil

### UnsetNode
`func (o *CIAppPipelineEventInProgressPipeline) UnsetNode()`

UnsetNode ensures that no value is present for Node, not even an explicit nil
### GetParameters

`func (o *CIAppPipelineEventInProgressPipeline) GetParameters() map[string]string`

GetParameters returns the Parameters field if non-nil, zero value otherwise.

### GetParametersOk

`func (o *CIAppPipelineEventInProgressPipeline) GetParametersOk() (*map[string]string, bool)`

GetParametersOk returns a tuple with the Parameters field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetParameters

`func (o *CIAppPipelineEventInProgressPipeline) SetParameters(v map[string]string)`

SetParameters sets Parameters field to given value.

### HasParameters

`func (o *CIAppPipelineEventInProgressPipeline) HasParameters() bool`

HasParameters returns a boolean if a field has been set.

### SetParametersNil

`func (o *CIAppPipelineEventInProgressPipeline) SetParametersNil(b bool)`

 SetParametersNil sets the value for Parameters to be an explicit nil

### UnsetParameters
`func (o *CIAppPipelineEventInProgressPipeline) UnsetParameters()`

UnsetParameters ensures that no value is present for Parameters, not even an explicit nil
### GetParentPipeline

`func (o *CIAppPipelineEventInProgressPipeline) GetParentPipeline() CIAppPipelineEventParentPipeline`

GetParentPipeline returns the ParentPipeline field if non-nil, zero value otherwise.

### GetParentPipelineOk

`func (o *CIAppPipelineEventInProgressPipeline) GetParentPipelineOk() (*CIAppPipelineEventParentPipeline, bool)`

GetParentPipelineOk returns a tuple with the ParentPipeline field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetParentPipeline

`func (o *CIAppPipelineEventInProgressPipeline) SetParentPipeline(v CIAppPipelineEventParentPipeline)`

SetParentPipeline sets ParentPipeline field to given value.

### HasParentPipeline

`func (o *CIAppPipelineEventInProgressPipeline) HasParentPipeline() bool`

HasParentPipeline returns a boolean if a field has been set.

### SetParentPipelineNil

`func (o *CIAppPipelineEventInProgressPipeline) SetParentPipelineNil(b bool)`

 SetParentPipelineNil sets the value for ParentPipeline to be an explicit nil

### UnsetParentPipeline
`func (o *CIAppPipelineEventInProgressPipeline) UnsetParentPipeline()`

UnsetParentPipeline ensures that no value is present for ParentPipeline, not even an explicit nil
### GetPartialRetry

`func (o *CIAppPipelineEventInProgressPipeline) GetPartialRetry() bool`

GetPartialRetry returns the PartialRetry field if non-nil, zero value otherwise.

### GetPartialRetryOk

`func (o *CIAppPipelineEventInProgressPipeline) GetPartialRetryOk() (*bool, bool)`

GetPartialRetryOk returns a tuple with the PartialRetry field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPartialRetry

`func (o *CIAppPipelineEventInProgressPipeline) SetPartialRetry(v bool)`

SetPartialRetry sets PartialRetry field to given value.


### GetPipelineId

`func (o *CIAppPipelineEventInProgressPipeline) GetPipelineId() string`

GetPipelineId returns the PipelineId field if non-nil, zero value otherwise.

### GetPipelineIdOk

`func (o *CIAppPipelineEventInProgressPipeline) GetPipelineIdOk() (*string, bool)`

GetPipelineIdOk returns a tuple with the PipelineId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPipelineId

`func (o *CIAppPipelineEventInProgressPipeline) SetPipelineId(v string)`

SetPipelineId sets PipelineId field to given value.

### HasPipelineId

`func (o *CIAppPipelineEventInProgressPipeline) HasPipelineId() bool`

HasPipelineId returns a boolean if a field has been set.

### GetPreviousAttempt

`func (o *CIAppPipelineEventInProgressPipeline) GetPreviousAttempt() CIAppPipelineEventPreviousPipeline`

GetPreviousAttempt returns the PreviousAttempt field if non-nil, zero value otherwise.

### GetPreviousAttemptOk

`func (o *CIAppPipelineEventInProgressPipeline) GetPreviousAttemptOk() (*CIAppPipelineEventPreviousPipeline, bool)`

GetPreviousAttemptOk returns a tuple with the PreviousAttempt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPreviousAttempt

`func (o *CIAppPipelineEventInProgressPipeline) SetPreviousAttempt(v CIAppPipelineEventPreviousPipeline)`

SetPreviousAttempt sets PreviousAttempt field to given value.

### HasPreviousAttempt

`func (o *CIAppPipelineEventInProgressPipeline) HasPreviousAttempt() bool`

HasPreviousAttempt returns a boolean if a field has been set.

### SetPreviousAttemptNil

`func (o *CIAppPipelineEventInProgressPipeline) SetPreviousAttemptNil(b bool)`

 SetPreviousAttemptNil sets the value for PreviousAttempt to be an explicit nil

### UnsetPreviousAttempt
`func (o *CIAppPipelineEventInProgressPipeline) UnsetPreviousAttempt()`

UnsetPreviousAttempt ensures that no value is present for PreviousAttempt, not even an explicit nil
### GetQueueTime

`func (o *CIAppPipelineEventInProgressPipeline) GetQueueTime() int64`

GetQueueTime returns the QueueTime field if non-nil, zero value otherwise.

### GetQueueTimeOk

`func (o *CIAppPipelineEventInProgressPipeline) GetQueueTimeOk() (*int64, bool)`

GetQueueTimeOk returns a tuple with the QueueTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQueueTime

`func (o *CIAppPipelineEventInProgressPipeline) SetQueueTime(v int64)`

SetQueueTime sets QueueTime field to given value.

### HasQueueTime

`func (o *CIAppPipelineEventInProgressPipeline) HasQueueTime() bool`

HasQueueTime returns a boolean if a field has been set.

### SetQueueTimeNil

`func (o *CIAppPipelineEventInProgressPipeline) SetQueueTimeNil(b bool)`

 SetQueueTimeNil sets the value for QueueTime to be an explicit nil

### UnsetQueueTime
`func (o *CIAppPipelineEventInProgressPipeline) UnsetQueueTime()`

UnsetQueueTime ensures that no value is present for QueueTime, not even an explicit nil
### GetStart

`func (o *CIAppPipelineEventInProgressPipeline) GetStart() time.Time`

GetStart returns the Start field if non-nil, zero value otherwise.

### GetStartOk

`func (o *CIAppPipelineEventInProgressPipeline) GetStartOk() (*time.Time, bool)`

GetStartOk returns a tuple with the Start field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStart

`func (o *CIAppPipelineEventInProgressPipeline) SetStart(v time.Time)`

SetStart sets Start field to given value.


### GetStatus

`func (o *CIAppPipelineEventInProgressPipeline) GetStatus() CIAppPipelineEventPipelineInProgressStatus`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *CIAppPipelineEventInProgressPipeline) GetStatusOk() (*CIAppPipelineEventPipelineInProgressStatus, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *CIAppPipelineEventInProgressPipeline) SetStatus(v CIAppPipelineEventPipelineInProgressStatus)`

SetStatus sets Status field to given value.


### GetTags

`func (o *CIAppPipelineEventInProgressPipeline) GetTags() []string`

GetTags returns the Tags field if non-nil, zero value otherwise.

### GetTagsOk

`func (o *CIAppPipelineEventInProgressPipeline) GetTagsOk() (*[]string, bool)`

GetTagsOk returns a tuple with the Tags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTags

`func (o *CIAppPipelineEventInProgressPipeline) SetTags(v []string)`

SetTags sets Tags field to given value.

### HasTags

`func (o *CIAppPipelineEventInProgressPipeline) HasTags() bool`

HasTags returns a boolean if a field has been set.

### SetTagsNil

`func (o *CIAppPipelineEventInProgressPipeline) SetTagsNil(b bool)`

 SetTagsNil sets the value for Tags to be an explicit nil

### UnsetTags
`func (o *CIAppPipelineEventInProgressPipeline) UnsetTags()`

UnsetTags ensures that no value is present for Tags, not even an explicit nil
### GetUniqueId

`func (o *CIAppPipelineEventInProgressPipeline) GetUniqueId() string`

GetUniqueId returns the UniqueId field if non-nil, zero value otherwise.

### GetUniqueIdOk

`func (o *CIAppPipelineEventInProgressPipeline) GetUniqueIdOk() (*string, bool)`

GetUniqueIdOk returns a tuple with the UniqueId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUniqueId

`func (o *CIAppPipelineEventInProgressPipeline) SetUniqueId(v string)`

SetUniqueId sets UniqueId field to given value.


### GetUrl

`func (o *CIAppPipelineEventInProgressPipeline) GetUrl() string`

GetUrl returns the Url field if non-nil, zero value otherwise.

### GetUrlOk

`func (o *CIAppPipelineEventInProgressPipeline) GetUrlOk() (*string, bool)`

GetUrlOk returns a tuple with the Url field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrl

`func (o *CIAppPipelineEventInProgressPipeline) SetUrl(v string)`

SetUrl sets Url field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


