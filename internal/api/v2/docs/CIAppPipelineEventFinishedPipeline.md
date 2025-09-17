# CIAppPipelineEventFinishedPipeline

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**End** | **time.Time** | Time when the pipeline run finished. It cannot be older than 18 hours in the past from the current time. The time format must be RFC3339. | 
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
**Status** | [**CIAppPipelineEventPipelineStatus**](CIAppPipelineEventPipelineStatus.md) |  | 
**Tags** | Pointer to **[]string** | A list of user-defined tags. The tags must follow the &#x60;key:value&#x60; pattern. | [optional] 
**UniqueId** | **string** | UUID of the pipeline run. The ID has to be unique across retries and pipelines, including partial retries. | 
**Url** | **string** | The URL to look at the pipeline in the CI provider UI. | 

## Methods

### NewCIAppPipelineEventFinishedPipeline

`func NewCIAppPipelineEventFinishedPipeline(end time.Time, level CIAppPipelineEventPipelineLevel, name string, partialRetry bool, start time.Time, status CIAppPipelineEventPipelineStatus, uniqueId string, url string, ) *CIAppPipelineEventFinishedPipeline`

NewCIAppPipelineEventFinishedPipeline instantiates a new CIAppPipelineEventFinishedPipeline object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCIAppPipelineEventFinishedPipelineWithDefaults

`func NewCIAppPipelineEventFinishedPipelineWithDefaults() *CIAppPipelineEventFinishedPipeline`

NewCIAppPipelineEventFinishedPipelineWithDefaults instantiates a new CIAppPipelineEventFinishedPipeline object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEnd

`func (o *CIAppPipelineEventFinishedPipeline) GetEnd() time.Time`

GetEnd returns the End field if non-nil, zero value otherwise.

### GetEndOk

`func (o *CIAppPipelineEventFinishedPipeline) GetEndOk() (*time.Time, bool)`

GetEndOk returns a tuple with the End field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnd

`func (o *CIAppPipelineEventFinishedPipeline) SetEnd(v time.Time)`

SetEnd sets End field to given value.


### GetError

`func (o *CIAppPipelineEventFinishedPipeline) GetError() CIAppCIError`

GetError returns the Error field if non-nil, zero value otherwise.

### GetErrorOk

`func (o *CIAppPipelineEventFinishedPipeline) GetErrorOk() (*CIAppCIError, bool)`

GetErrorOk returns a tuple with the Error field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetError

`func (o *CIAppPipelineEventFinishedPipeline) SetError(v CIAppCIError)`

SetError sets Error field to given value.

### HasError

`func (o *CIAppPipelineEventFinishedPipeline) HasError() bool`

HasError returns a boolean if a field has been set.

### SetErrorNil

`func (o *CIAppPipelineEventFinishedPipeline) SetErrorNil(b bool)`

 SetErrorNil sets the value for Error to be an explicit nil

### UnsetError
`func (o *CIAppPipelineEventFinishedPipeline) UnsetError()`

UnsetError ensures that no value is present for Error, not even an explicit nil
### GetGit

`func (o *CIAppPipelineEventFinishedPipeline) GetGit() CIAppGitInfo`

GetGit returns the Git field if non-nil, zero value otherwise.

### GetGitOk

`func (o *CIAppPipelineEventFinishedPipeline) GetGitOk() (*CIAppGitInfo, bool)`

GetGitOk returns a tuple with the Git field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGit

`func (o *CIAppPipelineEventFinishedPipeline) SetGit(v CIAppGitInfo)`

SetGit sets Git field to given value.

### HasGit

`func (o *CIAppPipelineEventFinishedPipeline) HasGit() bool`

HasGit returns a boolean if a field has been set.

### SetGitNil

`func (o *CIAppPipelineEventFinishedPipeline) SetGitNil(b bool)`

 SetGitNil sets the value for Git to be an explicit nil

### UnsetGit
`func (o *CIAppPipelineEventFinishedPipeline) UnsetGit()`

UnsetGit ensures that no value is present for Git, not even an explicit nil
### GetIsManual

`func (o *CIAppPipelineEventFinishedPipeline) GetIsManual() bool`

GetIsManual returns the IsManual field if non-nil, zero value otherwise.

### GetIsManualOk

`func (o *CIAppPipelineEventFinishedPipeline) GetIsManualOk() (*bool, bool)`

GetIsManualOk returns a tuple with the IsManual field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsManual

`func (o *CIAppPipelineEventFinishedPipeline) SetIsManual(v bool)`

SetIsManual sets IsManual field to given value.

### HasIsManual

`func (o *CIAppPipelineEventFinishedPipeline) HasIsManual() bool`

HasIsManual returns a boolean if a field has been set.

### SetIsManualNil

`func (o *CIAppPipelineEventFinishedPipeline) SetIsManualNil(b bool)`

 SetIsManualNil sets the value for IsManual to be an explicit nil

### UnsetIsManual
`func (o *CIAppPipelineEventFinishedPipeline) UnsetIsManual()`

UnsetIsManual ensures that no value is present for IsManual, not even an explicit nil
### GetIsResumed

`func (o *CIAppPipelineEventFinishedPipeline) GetIsResumed() bool`

GetIsResumed returns the IsResumed field if non-nil, zero value otherwise.

### GetIsResumedOk

`func (o *CIAppPipelineEventFinishedPipeline) GetIsResumedOk() (*bool, bool)`

GetIsResumedOk returns a tuple with the IsResumed field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsResumed

`func (o *CIAppPipelineEventFinishedPipeline) SetIsResumed(v bool)`

SetIsResumed sets IsResumed field to given value.

### HasIsResumed

`func (o *CIAppPipelineEventFinishedPipeline) HasIsResumed() bool`

HasIsResumed returns a boolean if a field has been set.

### SetIsResumedNil

`func (o *CIAppPipelineEventFinishedPipeline) SetIsResumedNil(b bool)`

 SetIsResumedNil sets the value for IsResumed to be an explicit nil

### UnsetIsResumed
`func (o *CIAppPipelineEventFinishedPipeline) UnsetIsResumed()`

UnsetIsResumed ensures that no value is present for IsResumed, not even an explicit nil
### GetLevel

`func (o *CIAppPipelineEventFinishedPipeline) GetLevel() CIAppPipelineEventPipelineLevel`

GetLevel returns the Level field if non-nil, zero value otherwise.

### GetLevelOk

`func (o *CIAppPipelineEventFinishedPipeline) GetLevelOk() (*CIAppPipelineEventPipelineLevel, bool)`

GetLevelOk returns a tuple with the Level field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLevel

`func (o *CIAppPipelineEventFinishedPipeline) SetLevel(v CIAppPipelineEventPipelineLevel)`

SetLevel sets Level field to given value.


### GetMetrics

`func (o *CIAppPipelineEventFinishedPipeline) GetMetrics() []string`

GetMetrics returns the Metrics field if non-nil, zero value otherwise.

### GetMetricsOk

`func (o *CIAppPipelineEventFinishedPipeline) GetMetricsOk() (*[]string, bool)`

GetMetricsOk returns a tuple with the Metrics field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetrics

`func (o *CIAppPipelineEventFinishedPipeline) SetMetrics(v []string)`

SetMetrics sets Metrics field to given value.

### HasMetrics

`func (o *CIAppPipelineEventFinishedPipeline) HasMetrics() bool`

HasMetrics returns a boolean if a field has been set.

### SetMetricsNil

`func (o *CIAppPipelineEventFinishedPipeline) SetMetricsNil(b bool)`

 SetMetricsNil sets the value for Metrics to be an explicit nil

### UnsetMetrics
`func (o *CIAppPipelineEventFinishedPipeline) UnsetMetrics()`

UnsetMetrics ensures that no value is present for Metrics, not even an explicit nil
### GetName

`func (o *CIAppPipelineEventFinishedPipeline) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *CIAppPipelineEventFinishedPipeline) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *CIAppPipelineEventFinishedPipeline) SetName(v string)`

SetName sets Name field to given value.


### GetNode

`func (o *CIAppPipelineEventFinishedPipeline) GetNode() CIAppHostInfo`

GetNode returns the Node field if non-nil, zero value otherwise.

### GetNodeOk

`func (o *CIAppPipelineEventFinishedPipeline) GetNodeOk() (*CIAppHostInfo, bool)`

GetNodeOk returns a tuple with the Node field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNode

`func (o *CIAppPipelineEventFinishedPipeline) SetNode(v CIAppHostInfo)`

SetNode sets Node field to given value.

### HasNode

`func (o *CIAppPipelineEventFinishedPipeline) HasNode() bool`

HasNode returns a boolean if a field has been set.

### SetNodeNil

`func (o *CIAppPipelineEventFinishedPipeline) SetNodeNil(b bool)`

 SetNodeNil sets the value for Node to be an explicit nil

### UnsetNode
`func (o *CIAppPipelineEventFinishedPipeline) UnsetNode()`

UnsetNode ensures that no value is present for Node, not even an explicit nil
### GetParameters

`func (o *CIAppPipelineEventFinishedPipeline) GetParameters() map[string]string`

GetParameters returns the Parameters field if non-nil, zero value otherwise.

### GetParametersOk

`func (o *CIAppPipelineEventFinishedPipeline) GetParametersOk() (*map[string]string, bool)`

GetParametersOk returns a tuple with the Parameters field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetParameters

`func (o *CIAppPipelineEventFinishedPipeline) SetParameters(v map[string]string)`

SetParameters sets Parameters field to given value.

### HasParameters

`func (o *CIAppPipelineEventFinishedPipeline) HasParameters() bool`

HasParameters returns a boolean if a field has been set.

### SetParametersNil

`func (o *CIAppPipelineEventFinishedPipeline) SetParametersNil(b bool)`

 SetParametersNil sets the value for Parameters to be an explicit nil

### UnsetParameters
`func (o *CIAppPipelineEventFinishedPipeline) UnsetParameters()`

UnsetParameters ensures that no value is present for Parameters, not even an explicit nil
### GetParentPipeline

`func (o *CIAppPipelineEventFinishedPipeline) GetParentPipeline() CIAppPipelineEventParentPipeline`

GetParentPipeline returns the ParentPipeline field if non-nil, zero value otherwise.

### GetParentPipelineOk

`func (o *CIAppPipelineEventFinishedPipeline) GetParentPipelineOk() (*CIAppPipelineEventParentPipeline, bool)`

GetParentPipelineOk returns a tuple with the ParentPipeline field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetParentPipeline

`func (o *CIAppPipelineEventFinishedPipeline) SetParentPipeline(v CIAppPipelineEventParentPipeline)`

SetParentPipeline sets ParentPipeline field to given value.

### HasParentPipeline

`func (o *CIAppPipelineEventFinishedPipeline) HasParentPipeline() bool`

HasParentPipeline returns a boolean if a field has been set.

### SetParentPipelineNil

`func (o *CIAppPipelineEventFinishedPipeline) SetParentPipelineNil(b bool)`

 SetParentPipelineNil sets the value for ParentPipeline to be an explicit nil

### UnsetParentPipeline
`func (o *CIAppPipelineEventFinishedPipeline) UnsetParentPipeline()`

UnsetParentPipeline ensures that no value is present for ParentPipeline, not even an explicit nil
### GetPartialRetry

`func (o *CIAppPipelineEventFinishedPipeline) GetPartialRetry() bool`

GetPartialRetry returns the PartialRetry field if non-nil, zero value otherwise.

### GetPartialRetryOk

`func (o *CIAppPipelineEventFinishedPipeline) GetPartialRetryOk() (*bool, bool)`

GetPartialRetryOk returns a tuple with the PartialRetry field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPartialRetry

`func (o *CIAppPipelineEventFinishedPipeline) SetPartialRetry(v bool)`

SetPartialRetry sets PartialRetry field to given value.


### GetPipelineId

`func (o *CIAppPipelineEventFinishedPipeline) GetPipelineId() string`

GetPipelineId returns the PipelineId field if non-nil, zero value otherwise.

### GetPipelineIdOk

`func (o *CIAppPipelineEventFinishedPipeline) GetPipelineIdOk() (*string, bool)`

GetPipelineIdOk returns a tuple with the PipelineId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPipelineId

`func (o *CIAppPipelineEventFinishedPipeline) SetPipelineId(v string)`

SetPipelineId sets PipelineId field to given value.

### HasPipelineId

`func (o *CIAppPipelineEventFinishedPipeline) HasPipelineId() bool`

HasPipelineId returns a boolean if a field has been set.

### GetPreviousAttempt

`func (o *CIAppPipelineEventFinishedPipeline) GetPreviousAttempt() CIAppPipelineEventPreviousPipeline`

GetPreviousAttempt returns the PreviousAttempt field if non-nil, zero value otherwise.

### GetPreviousAttemptOk

`func (o *CIAppPipelineEventFinishedPipeline) GetPreviousAttemptOk() (*CIAppPipelineEventPreviousPipeline, bool)`

GetPreviousAttemptOk returns a tuple with the PreviousAttempt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPreviousAttempt

`func (o *CIAppPipelineEventFinishedPipeline) SetPreviousAttempt(v CIAppPipelineEventPreviousPipeline)`

SetPreviousAttempt sets PreviousAttempt field to given value.

### HasPreviousAttempt

`func (o *CIAppPipelineEventFinishedPipeline) HasPreviousAttempt() bool`

HasPreviousAttempt returns a boolean if a field has been set.

### SetPreviousAttemptNil

`func (o *CIAppPipelineEventFinishedPipeline) SetPreviousAttemptNil(b bool)`

 SetPreviousAttemptNil sets the value for PreviousAttempt to be an explicit nil

### UnsetPreviousAttempt
`func (o *CIAppPipelineEventFinishedPipeline) UnsetPreviousAttempt()`

UnsetPreviousAttempt ensures that no value is present for PreviousAttempt, not even an explicit nil
### GetQueueTime

`func (o *CIAppPipelineEventFinishedPipeline) GetQueueTime() int64`

GetQueueTime returns the QueueTime field if non-nil, zero value otherwise.

### GetQueueTimeOk

`func (o *CIAppPipelineEventFinishedPipeline) GetQueueTimeOk() (*int64, bool)`

GetQueueTimeOk returns a tuple with the QueueTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQueueTime

`func (o *CIAppPipelineEventFinishedPipeline) SetQueueTime(v int64)`

SetQueueTime sets QueueTime field to given value.

### HasQueueTime

`func (o *CIAppPipelineEventFinishedPipeline) HasQueueTime() bool`

HasQueueTime returns a boolean if a field has been set.

### SetQueueTimeNil

`func (o *CIAppPipelineEventFinishedPipeline) SetQueueTimeNil(b bool)`

 SetQueueTimeNil sets the value for QueueTime to be an explicit nil

### UnsetQueueTime
`func (o *CIAppPipelineEventFinishedPipeline) UnsetQueueTime()`

UnsetQueueTime ensures that no value is present for QueueTime, not even an explicit nil
### GetStart

`func (o *CIAppPipelineEventFinishedPipeline) GetStart() time.Time`

GetStart returns the Start field if non-nil, zero value otherwise.

### GetStartOk

`func (o *CIAppPipelineEventFinishedPipeline) GetStartOk() (*time.Time, bool)`

GetStartOk returns a tuple with the Start field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStart

`func (o *CIAppPipelineEventFinishedPipeline) SetStart(v time.Time)`

SetStart sets Start field to given value.


### GetStatus

`func (o *CIAppPipelineEventFinishedPipeline) GetStatus() CIAppPipelineEventPipelineStatus`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *CIAppPipelineEventFinishedPipeline) GetStatusOk() (*CIAppPipelineEventPipelineStatus, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *CIAppPipelineEventFinishedPipeline) SetStatus(v CIAppPipelineEventPipelineStatus)`

SetStatus sets Status field to given value.


### GetTags

`func (o *CIAppPipelineEventFinishedPipeline) GetTags() []string`

GetTags returns the Tags field if non-nil, zero value otherwise.

### GetTagsOk

`func (o *CIAppPipelineEventFinishedPipeline) GetTagsOk() (*[]string, bool)`

GetTagsOk returns a tuple with the Tags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTags

`func (o *CIAppPipelineEventFinishedPipeline) SetTags(v []string)`

SetTags sets Tags field to given value.

### HasTags

`func (o *CIAppPipelineEventFinishedPipeline) HasTags() bool`

HasTags returns a boolean if a field has been set.

### SetTagsNil

`func (o *CIAppPipelineEventFinishedPipeline) SetTagsNil(b bool)`

 SetTagsNil sets the value for Tags to be an explicit nil

### UnsetTags
`func (o *CIAppPipelineEventFinishedPipeline) UnsetTags()`

UnsetTags ensures that no value is present for Tags, not even an explicit nil
### GetUniqueId

`func (o *CIAppPipelineEventFinishedPipeline) GetUniqueId() string`

GetUniqueId returns the UniqueId field if non-nil, zero value otherwise.

### GetUniqueIdOk

`func (o *CIAppPipelineEventFinishedPipeline) GetUniqueIdOk() (*string, bool)`

GetUniqueIdOk returns a tuple with the UniqueId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUniqueId

`func (o *CIAppPipelineEventFinishedPipeline) SetUniqueId(v string)`

SetUniqueId sets UniqueId field to given value.


### GetUrl

`func (o *CIAppPipelineEventFinishedPipeline) GetUrl() string`

GetUrl returns the Url field if non-nil, zero value otherwise.

### GetUrlOk

`func (o *CIAppPipelineEventFinishedPipeline) GetUrlOk() (*string, bool)`

GetUrlOk returns a tuple with the Url field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrl

`func (o *CIAppPipelineEventFinishedPipeline) SetUrl(v string)`

SetUrl sets Url field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


