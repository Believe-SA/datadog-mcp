# CIAppPipelineEventPipeline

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
**Status** | [**CIAppPipelineEventPipelineInProgressStatus**](CIAppPipelineEventPipelineInProgressStatus.md) |  | 
**Tags** | Pointer to **[]string** | A list of user-defined tags. The tags must follow the &#x60;key:value&#x60; pattern. | [optional] 
**UniqueId** | **string** | UUID of the pipeline run. The ID has to be the same as the finished pipeline. | 
**Url** | **string** | The URL to look at the pipeline in the CI provider UI. | 

## Methods

### NewCIAppPipelineEventPipeline

`func NewCIAppPipelineEventPipeline(end time.Time, level CIAppPipelineEventPipelineLevel, name string, partialRetry bool, start time.Time, status CIAppPipelineEventPipelineInProgressStatus, uniqueId string, url string, ) *CIAppPipelineEventPipeline`

NewCIAppPipelineEventPipeline instantiates a new CIAppPipelineEventPipeline object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCIAppPipelineEventPipelineWithDefaults

`func NewCIAppPipelineEventPipelineWithDefaults() *CIAppPipelineEventPipeline`

NewCIAppPipelineEventPipelineWithDefaults instantiates a new CIAppPipelineEventPipeline object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEnd

`func (o *CIAppPipelineEventPipeline) GetEnd() time.Time`

GetEnd returns the End field if non-nil, zero value otherwise.

### GetEndOk

`func (o *CIAppPipelineEventPipeline) GetEndOk() (*time.Time, bool)`

GetEndOk returns a tuple with the End field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnd

`func (o *CIAppPipelineEventPipeline) SetEnd(v time.Time)`

SetEnd sets End field to given value.


### GetError

`func (o *CIAppPipelineEventPipeline) GetError() CIAppCIError`

GetError returns the Error field if non-nil, zero value otherwise.

### GetErrorOk

`func (o *CIAppPipelineEventPipeline) GetErrorOk() (*CIAppCIError, bool)`

GetErrorOk returns a tuple with the Error field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetError

`func (o *CIAppPipelineEventPipeline) SetError(v CIAppCIError)`

SetError sets Error field to given value.

### HasError

`func (o *CIAppPipelineEventPipeline) HasError() bool`

HasError returns a boolean if a field has been set.

### SetErrorNil

`func (o *CIAppPipelineEventPipeline) SetErrorNil(b bool)`

 SetErrorNil sets the value for Error to be an explicit nil

### UnsetError
`func (o *CIAppPipelineEventPipeline) UnsetError()`

UnsetError ensures that no value is present for Error, not even an explicit nil
### GetGit

`func (o *CIAppPipelineEventPipeline) GetGit() CIAppGitInfo`

GetGit returns the Git field if non-nil, zero value otherwise.

### GetGitOk

`func (o *CIAppPipelineEventPipeline) GetGitOk() (*CIAppGitInfo, bool)`

GetGitOk returns a tuple with the Git field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGit

`func (o *CIAppPipelineEventPipeline) SetGit(v CIAppGitInfo)`

SetGit sets Git field to given value.

### HasGit

`func (o *CIAppPipelineEventPipeline) HasGit() bool`

HasGit returns a boolean if a field has been set.

### SetGitNil

`func (o *CIAppPipelineEventPipeline) SetGitNil(b bool)`

 SetGitNil sets the value for Git to be an explicit nil

### UnsetGit
`func (o *CIAppPipelineEventPipeline) UnsetGit()`

UnsetGit ensures that no value is present for Git, not even an explicit nil
### GetIsManual

`func (o *CIAppPipelineEventPipeline) GetIsManual() bool`

GetIsManual returns the IsManual field if non-nil, zero value otherwise.

### GetIsManualOk

`func (o *CIAppPipelineEventPipeline) GetIsManualOk() (*bool, bool)`

GetIsManualOk returns a tuple with the IsManual field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsManual

`func (o *CIAppPipelineEventPipeline) SetIsManual(v bool)`

SetIsManual sets IsManual field to given value.

### HasIsManual

`func (o *CIAppPipelineEventPipeline) HasIsManual() bool`

HasIsManual returns a boolean if a field has been set.

### SetIsManualNil

`func (o *CIAppPipelineEventPipeline) SetIsManualNil(b bool)`

 SetIsManualNil sets the value for IsManual to be an explicit nil

### UnsetIsManual
`func (o *CIAppPipelineEventPipeline) UnsetIsManual()`

UnsetIsManual ensures that no value is present for IsManual, not even an explicit nil
### GetIsResumed

`func (o *CIAppPipelineEventPipeline) GetIsResumed() bool`

GetIsResumed returns the IsResumed field if non-nil, zero value otherwise.

### GetIsResumedOk

`func (o *CIAppPipelineEventPipeline) GetIsResumedOk() (*bool, bool)`

GetIsResumedOk returns a tuple with the IsResumed field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsResumed

`func (o *CIAppPipelineEventPipeline) SetIsResumed(v bool)`

SetIsResumed sets IsResumed field to given value.

### HasIsResumed

`func (o *CIAppPipelineEventPipeline) HasIsResumed() bool`

HasIsResumed returns a boolean if a field has been set.

### SetIsResumedNil

`func (o *CIAppPipelineEventPipeline) SetIsResumedNil(b bool)`

 SetIsResumedNil sets the value for IsResumed to be an explicit nil

### UnsetIsResumed
`func (o *CIAppPipelineEventPipeline) UnsetIsResumed()`

UnsetIsResumed ensures that no value is present for IsResumed, not even an explicit nil
### GetLevel

`func (o *CIAppPipelineEventPipeline) GetLevel() CIAppPipelineEventPipelineLevel`

GetLevel returns the Level field if non-nil, zero value otherwise.

### GetLevelOk

`func (o *CIAppPipelineEventPipeline) GetLevelOk() (*CIAppPipelineEventPipelineLevel, bool)`

GetLevelOk returns a tuple with the Level field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLevel

`func (o *CIAppPipelineEventPipeline) SetLevel(v CIAppPipelineEventPipelineLevel)`

SetLevel sets Level field to given value.


### GetMetrics

`func (o *CIAppPipelineEventPipeline) GetMetrics() []string`

GetMetrics returns the Metrics field if non-nil, zero value otherwise.

### GetMetricsOk

`func (o *CIAppPipelineEventPipeline) GetMetricsOk() (*[]string, bool)`

GetMetricsOk returns a tuple with the Metrics field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetrics

`func (o *CIAppPipelineEventPipeline) SetMetrics(v []string)`

SetMetrics sets Metrics field to given value.

### HasMetrics

`func (o *CIAppPipelineEventPipeline) HasMetrics() bool`

HasMetrics returns a boolean if a field has been set.

### SetMetricsNil

`func (o *CIAppPipelineEventPipeline) SetMetricsNil(b bool)`

 SetMetricsNil sets the value for Metrics to be an explicit nil

### UnsetMetrics
`func (o *CIAppPipelineEventPipeline) UnsetMetrics()`

UnsetMetrics ensures that no value is present for Metrics, not even an explicit nil
### GetName

`func (o *CIAppPipelineEventPipeline) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *CIAppPipelineEventPipeline) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *CIAppPipelineEventPipeline) SetName(v string)`

SetName sets Name field to given value.


### GetNode

`func (o *CIAppPipelineEventPipeline) GetNode() CIAppHostInfo`

GetNode returns the Node field if non-nil, zero value otherwise.

### GetNodeOk

`func (o *CIAppPipelineEventPipeline) GetNodeOk() (*CIAppHostInfo, bool)`

GetNodeOk returns a tuple with the Node field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNode

`func (o *CIAppPipelineEventPipeline) SetNode(v CIAppHostInfo)`

SetNode sets Node field to given value.

### HasNode

`func (o *CIAppPipelineEventPipeline) HasNode() bool`

HasNode returns a boolean if a field has been set.

### SetNodeNil

`func (o *CIAppPipelineEventPipeline) SetNodeNil(b bool)`

 SetNodeNil sets the value for Node to be an explicit nil

### UnsetNode
`func (o *CIAppPipelineEventPipeline) UnsetNode()`

UnsetNode ensures that no value is present for Node, not even an explicit nil
### GetParameters

`func (o *CIAppPipelineEventPipeline) GetParameters() map[string]string`

GetParameters returns the Parameters field if non-nil, zero value otherwise.

### GetParametersOk

`func (o *CIAppPipelineEventPipeline) GetParametersOk() (*map[string]string, bool)`

GetParametersOk returns a tuple with the Parameters field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetParameters

`func (o *CIAppPipelineEventPipeline) SetParameters(v map[string]string)`

SetParameters sets Parameters field to given value.

### HasParameters

`func (o *CIAppPipelineEventPipeline) HasParameters() bool`

HasParameters returns a boolean if a field has been set.

### SetParametersNil

`func (o *CIAppPipelineEventPipeline) SetParametersNil(b bool)`

 SetParametersNil sets the value for Parameters to be an explicit nil

### UnsetParameters
`func (o *CIAppPipelineEventPipeline) UnsetParameters()`

UnsetParameters ensures that no value is present for Parameters, not even an explicit nil
### GetParentPipeline

`func (o *CIAppPipelineEventPipeline) GetParentPipeline() CIAppPipelineEventParentPipeline`

GetParentPipeline returns the ParentPipeline field if non-nil, zero value otherwise.

### GetParentPipelineOk

`func (o *CIAppPipelineEventPipeline) GetParentPipelineOk() (*CIAppPipelineEventParentPipeline, bool)`

GetParentPipelineOk returns a tuple with the ParentPipeline field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetParentPipeline

`func (o *CIAppPipelineEventPipeline) SetParentPipeline(v CIAppPipelineEventParentPipeline)`

SetParentPipeline sets ParentPipeline field to given value.

### HasParentPipeline

`func (o *CIAppPipelineEventPipeline) HasParentPipeline() bool`

HasParentPipeline returns a boolean if a field has been set.

### SetParentPipelineNil

`func (o *CIAppPipelineEventPipeline) SetParentPipelineNil(b bool)`

 SetParentPipelineNil sets the value for ParentPipeline to be an explicit nil

### UnsetParentPipeline
`func (o *CIAppPipelineEventPipeline) UnsetParentPipeline()`

UnsetParentPipeline ensures that no value is present for ParentPipeline, not even an explicit nil
### GetPartialRetry

`func (o *CIAppPipelineEventPipeline) GetPartialRetry() bool`

GetPartialRetry returns the PartialRetry field if non-nil, zero value otherwise.

### GetPartialRetryOk

`func (o *CIAppPipelineEventPipeline) GetPartialRetryOk() (*bool, bool)`

GetPartialRetryOk returns a tuple with the PartialRetry field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPartialRetry

`func (o *CIAppPipelineEventPipeline) SetPartialRetry(v bool)`

SetPartialRetry sets PartialRetry field to given value.


### GetPipelineId

`func (o *CIAppPipelineEventPipeline) GetPipelineId() string`

GetPipelineId returns the PipelineId field if non-nil, zero value otherwise.

### GetPipelineIdOk

`func (o *CIAppPipelineEventPipeline) GetPipelineIdOk() (*string, bool)`

GetPipelineIdOk returns a tuple with the PipelineId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPipelineId

`func (o *CIAppPipelineEventPipeline) SetPipelineId(v string)`

SetPipelineId sets PipelineId field to given value.

### HasPipelineId

`func (o *CIAppPipelineEventPipeline) HasPipelineId() bool`

HasPipelineId returns a boolean if a field has been set.

### GetPreviousAttempt

`func (o *CIAppPipelineEventPipeline) GetPreviousAttempt() CIAppPipelineEventPreviousPipeline`

GetPreviousAttempt returns the PreviousAttempt field if non-nil, zero value otherwise.

### GetPreviousAttemptOk

`func (o *CIAppPipelineEventPipeline) GetPreviousAttemptOk() (*CIAppPipelineEventPreviousPipeline, bool)`

GetPreviousAttemptOk returns a tuple with the PreviousAttempt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPreviousAttempt

`func (o *CIAppPipelineEventPipeline) SetPreviousAttempt(v CIAppPipelineEventPreviousPipeline)`

SetPreviousAttempt sets PreviousAttempt field to given value.

### HasPreviousAttempt

`func (o *CIAppPipelineEventPipeline) HasPreviousAttempt() bool`

HasPreviousAttempt returns a boolean if a field has been set.

### SetPreviousAttemptNil

`func (o *CIAppPipelineEventPipeline) SetPreviousAttemptNil(b bool)`

 SetPreviousAttemptNil sets the value for PreviousAttempt to be an explicit nil

### UnsetPreviousAttempt
`func (o *CIAppPipelineEventPipeline) UnsetPreviousAttempt()`

UnsetPreviousAttempt ensures that no value is present for PreviousAttempt, not even an explicit nil
### GetQueueTime

`func (o *CIAppPipelineEventPipeline) GetQueueTime() int64`

GetQueueTime returns the QueueTime field if non-nil, zero value otherwise.

### GetQueueTimeOk

`func (o *CIAppPipelineEventPipeline) GetQueueTimeOk() (*int64, bool)`

GetQueueTimeOk returns a tuple with the QueueTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQueueTime

`func (o *CIAppPipelineEventPipeline) SetQueueTime(v int64)`

SetQueueTime sets QueueTime field to given value.

### HasQueueTime

`func (o *CIAppPipelineEventPipeline) HasQueueTime() bool`

HasQueueTime returns a boolean if a field has been set.

### SetQueueTimeNil

`func (o *CIAppPipelineEventPipeline) SetQueueTimeNil(b bool)`

 SetQueueTimeNil sets the value for QueueTime to be an explicit nil

### UnsetQueueTime
`func (o *CIAppPipelineEventPipeline) UnsetQueueTime()`

UnsetQueueTime ensures that no value is present for QueueTime, not even an explicit nil
### GetStart

`func (o *CIAppPipelineEventPipeline) GetStart() time.Time`

GetStart returns the Start field if non-nil, zero value otherwise.

### GetStartOk

`func (o *CIAppPipelineEventPipeline) GetStartOk() (*time.Time, bool)`

GetStartOk returns a tuple with the Start field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStart

`func (o *CIAppPipelineEventPipeline) SetStart(v time.Time)`

SetStart sets Start field to given value.


### GetStatus

`func (o *CIAppPipelineEventPipeline) GetStatus() CIAppPipelineEventPipelineInProgressStatus`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *CIAppPipelineEventPipeline) GetStatusOk() (*CIAppPipelineEventPipelineInProgressStatus, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *CIAppPipelineEventPipeline) SetStatus(v CIAppPipelineEventPipelineInProgressStatus)`

SetStatus sets Status field to given value.


### GetTags

`func (o *CIAppPipelineEventPipeline) GetTags() []string`

GetTags returns the Tags field if non-nil, zero value otherwise.

### GetTagsOk

`func (o *CIAppPipelineEventPipeline) GetTagsOk() (*[]string, bool)`

GetTagsOk returns a tuple with the Tags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTags

`func (o *CIAppPipelineEventPipeline) SetTags(v []string)`

SetTags sets Tags field to given value.

### HasTags

`func (o *CIAppPipelineEventPipeline) HasTags() bool`

HasTags returns a boolean if a field has been set.

### SetTagsNil

`func (o *CIAppPipelineEventPipeline) SetTagsNil(b bool)`

 SetTagsNil sets the value for Tags to be an explicit nil

### UnsetTags
`func (o *CIAppPipelineEventPipeline) UnsetTags()`

UnsetTags ensures that no value is present for Tags, not even an explicit nil
### GetUniqueId

`func (o *CIAppPipelineEventPipeline) GetUniqueId() string`

GetUniqueId returns the UniqueId field if non-nil, zero value otherwise.

### GetUniqueIdOk

`func (o *CIAppPipelineEventPipeline) GetUniqueIdOk() (*string, bool)`

GetUniqueIdOk returns a tuple with the UniqueId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUniqueId

`func (o *CIAppPipelineEventPipeline) SetUniqueId(v string)`

SetUniqueId sets UniqueId field to given value.


### GetUrl

`func (o *CIAppPipelineEventPipeline) GetUrl() string`

GetUrl returns the Url field if non-nil, zero value otherwise.

### GetUrlOk

`func (o *CIAppPipelineEventPipeline) GetUrlOk() (*string, bool)`

GetUrlOk returns a tuple with the Url field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrl

`func (o *CIAppPipelineEventPipeline) SetUrl(v string)`

SetUrl sets Url field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


