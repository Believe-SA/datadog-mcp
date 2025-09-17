# CIAppPipelineEventStage

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Dependencies** | Pointer to **[]string** | A list of stage IDs that this stage depends on. | [optional] 
**End** | **time.Time** | Time when the stage run finished. The time format must be RFC3339. | 
**Error** | Pointer to [**NullableCIAppCIError**](CIAppCIError.md) |  | [optional] 
**Git** | Pointer to [**NullableCIAppGitInfo**](CIAppGitInfo.md) |  | [optional] 
**Id** | **string** | UUID for the stage. It has to be unique at least in the pipeline scope. | 
**Level** | [**CIAppPipelineEventStageLevel**](CIAppPipelineEventStageLevel.md) |  | [default to STAGE]
**Metrics** | Pointer to **[]string** | A list of user-defined metrics. The metrics must follow the &#x60;key:value&#x60; pattern and the value must be numeric. | [optional] 
**Name** | **string** | The name for the stage. | 
**Node** | Pointer to [**NullableCIAppHostInfo**](CIAppHostInfo.md) |  | [optional] 
**Parameters** | Pointer to **map[string]string** | A map of key-value parameters or environment variables that were defined for the pipeline. | [optional] 
**PipelineName** | **string** | The parent pipeline name. | 
**PipelineUniqueId** | **string** | The parent pipeline UUID. | 
**QueueTime** | Pointer to **NullableInt64** | The queue time in milliseconds, if applicable. | [optional] 
**Start** | **time.Time** | Time when the stage run started (it should not include any queue time). The time format must be RFC3339. | 
**Status** | [**CIAppPipelineEventStageStatus**](CIAppPipelineEventStageStatus.md) |  | 
**Tags** | Pointer to **[]string** | A list of user-defined tags. The tags must follow the &#x60;key:value&#x60; pattern. | [optional] 

## Methods

### NewCIAppPipelineEventStage

`func NewCIAppPipelineEventStage(end time.Time, id string, level CIAppPipelineEventStageLevel, name string, pipelineName string, pipelineUniqueId string, start time.Time, status CIAppPipelineEventStageStatus, ) *CIAppPipelineEventStage`

NewCIAppPipelineEventStage instantiates a new CIAppPipelineEventStage object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCIAppPipelineEventStageWithDefaults

`func NewCIAppPipelineEventStageWithDefaults() *CIAppPipelineEventStage`

NewCIAppPipelineEventStageWithDefaults instantiates a new CIAppPipelineEventStage object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDependencies

`func (o *CIAppPipelineEventStage) GetDependencies() []string`

GetDependencies returns the Dependencies field if non-nil, zero value otherwise.

### GetDependenciesOk

`func (o *CIAppPipelineEventStage) GetDependenciesOk() (*[]string, bool)`

GetDependenciesOk returns a tuple with the Dependencies field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDependencies

`func (o *CIAppPipelineEventStage) SetDependencies(v []string)`

SetDependencies sets Dependencies field to given value.

### HasDependencies

`func (o *CIAppPipelineEventStage) HasDependencies() bool`

HasDependencies returns a boolean if a field has been set.

### SetDependenciesNil

`func (o *CIAppPipelineEventStage) SetDependenciesNil(b bool)`

 SetDependenciesNil sets the value for Dependencies to be an explicit nil

### UnsetDependencies
`func (o *CIAppPipelineEventStage) UnsetDependencies()`

UnsetDependencies ensures that no value is present for Dependencies, not even an explicit nil
### GetEnd

`func (o *CIAppPipelineEventStage) GetEnd() time.Time`

GetEnd returns the End field if non-nil, zero value otherwise.

### GetEndOk

`func (o *CIAppPipelineEventStage) GetEndOk() (*time.Time, bool)`

GetEndOk returns a tuple with the End field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnd

`func (o *CIAppPipelineEventStage) SetEnd(v time.Time)`

SetEnd sets End field to given value.


### GetError

`func (o *CIAppPipelineEventStage) GetError() CIAppCIError`

GetError returns the Error field if non-nil, zero value otherwise.

### GetErrorOk

`func (o *CIAppPipelineEventStage) GetErrorOk() (*CIAppCIError, bool)`

GetErrorOk returns a tuple with the Error field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetError

`func (o *CIAppPipelineEventStage) SetError(v CIAppCIError)`

SetError sets Error field to given value.

### HasError

`func (o *CIAppPipelineEventStage) HasError() bool`

HasError returns a boolean if a field has been set.

### SetErrorNil

`func (o *CIAppPipelineEventStage) SetErrorNil(b bool)`

 SetErrorNil sets the value for Error to be an explicit nil

### UnsetError
`func (o *CIAppPipelineEventStage) UnsetError()`

UnsetError ensures that no value is present for Error, not even an explicit nil
### GetGit

`func (o *CIAppPipelineEventStage) GetGit() CIAppGitInfo`

GetGit returns the Git field if non-nil, zero value otherwise.

### GetGitOk

`func (o *CIAppPipelineEventStage) GetGitOk() (*CIAppGitInfo, bool)`

GetGitOk returns a tuple with the Git field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGit

`func (o *CIAppPipelineEventStage) SetGit(v CIAppGitInfo)`

SetGit sets Git field to given value.

### HasGit

`func (o *CIAppPipelineEventStage) HasGit() bool`

HasGit returns a boolean if a field has been set.

### SetGitNil

`func (o *CIAppPipelineEventStage) SetGitNil(b bool)`

 SetGitNil sets the value for Git to be an explicit nil

### UnsetGit
`func (o *CIAppPipelineEventStage) UnsetGit()`

UnsetGit ensures that no value is present for Git, not even an explicit nil
### GetId

`func (o *CIAppPipelineEventStage) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *CIAppPipelineEventStage) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *CIAppPipelineEventStage) SetId(v string)`

SetId sets Id field to given value.


### GetLevel

`func (o *CIAppPipelineEventStage) GetLevel() CIAppPipelineEventStageLevel`

GetLevel returns the Level field if non-nil, zero value otherwise.

### GetLevelOk

`func (o *CIAppPipelineEventStage) GetLevelOk() (*CIAppPipelineEventStageLevel, bool)`

GetLevelOk returns a tuple with the Level field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLevel

`func (o *CIAppPipelineEventStage) SetLevel(v CIAppPipelineEventStageLevel)`

SetLevel sets Level field to given value.


### GetMetrics

`func (o *CIAppPipelineEventStage) GetMetrics() []string`

GetMetrics returns the Metrics field if non-nil, zero value otherwise.

### GetMetricsOk

`func (o *CIAppPipelineEventStage) GetMetricsOk() (*[]string, bool)`

GetMetricsOk returns a tuple with the Metrics field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetrics

`func (o *CIAppPipelineEventStage) SetMetrics(v []string)`

SetMetrics sets Metrics field to given value.

### HasMetrics

`func (o *CIAppPipelineEventStage) HasMetrics() bool`

HasMetrics returns a boolean if a field has been set.

### SetMetricsNil

`func (o *CIAppPipelineEventStage) SetMetricsNil(b bool)`

 SetMetricsNil sets the value for Metrics to be an explicit nil

### UnsetMetrics
`func (o *CIAppPipelineEventStage) UnsetMetrics()`

UnsetMetrics ensures that no value is present for Metrics, not even an explicit nil
### GetName

`func (o *CIAppPipelineEventStage) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *CIAppPipelineEventStage) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *CIAppPipelineEventStage) SetName(v string)`

SetName sets Name field to given value.


### GetNode

`func (o *CIAppPipelineEventStage) GetNode() CIAppHostInfo`

GetNode returns the Node field if non-nil, zero value otherwise.

### GetNodeOk

`func (o *CIAppPipelineEventStage) GetNodeOk() (*CIAppHostInfo, bool)`

GetNodeOk returns a tuple with the Node field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNode

`func (o *CIAppPipelineEventStage) SetNode(v CIAppHostInfo)`

SetNode sets Node field to given value.

### HasNode

`func (o *CIAppPipelineEventStage) HasNode() bool`

HasNode returns a boolean if a field has been set.

### SetNodeNil

`func (o *CIAppPipelineEventStage) SetNodeNil(b bool)`

 SetNodeNil sets the value for Node to be an explicit nil

### UnsetNode
`func (o *CIAppPipelineEventStage) UnsetNode()`

UnsetNode ensures that no value is present for Node, not even an explicit nil
### GetParameters

`func (o *CIAppPipelineEventStage) GetParameters() map[string]string`

GetParameters returns the Parameters field if non-nil, zero value otherwise.

### GetParametersOk

`func (o *CIAppPipelineEventStage) GetParametersOk() (*map[string]string, bool)`

GetParametersOk returns a tuple with the Parameters field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetParameters

`func (o *CIAppPipelineEventStage) SetParameters(v map[string]string)`

SetParameters sets Parameters field to given value.

### HasParameters

`func (o *CIAppPipelineEventStage) HasParameters() bool`

HasParameters returns a boolean if a field has been set.

### SetParametersNil

`func (o *CIAppPipelineEventStage) SetParametersNil(b bool)`

 SetParametersNil sets the value for Parameters to be an explicit nil

### UnsetParameters
`func (o *CIAppPipelineEventStage) UnsetParameters()`

UnsetParameters ensures that no value is present for Parameters, not even an explicit nil
### GetPipelineName

`func (o *CIAppPipelineEventStage) GetPipelineName() string`

GetPipelineName returns the PipelineName field if non-nil, zero value otherwise.

### GetPipelineNameOk

`func (o *CIAppPipelineEventStage) GetPipelineNameOk() (*string, bool)`

GetPipelineNameOk returns a tuple with the PipelineName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPipelineName

`func (o *CIAppPipelineEventStage) SetPipelineName(v string)`

SetPipelineName sets PipelineName field to given value.


### GetPipelineUniqueId

`func (o *CIAppPipelineEventStage) GetPipelineUniqueId() string`

GetPipelineUniqueId returns the PipelineUniqueId field if non-nil, zero value otherwise.

### GetPipelineUniqueIdOk

`func (o *CIAppPipelineEventStage) GetPipelineUniqueIdOk() (*string, bool)`

GetPipelineUniqueIdOk returns a tuple with the PipelineUniqueId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPipelineUniqueId

`func (o *CIAppPipelineEventStage) SetPipelineUniqueId(v string)`

SetPipelineUniqueId sets PipelineUniqueId field to given value.


### GetQueueTime

`func (o *CIAppPipelineEventStage) GetQueueTime() int64`

GetQueueTime returns the QueueTime field if non-nil, zero value otherwise.

### GetQueueTimeOk

`func (o *CIAppPipelineEventStage) GetQueueTimeOk() (*int64, bool)`

GetQueueTimeOk returns a tuple with the QueueTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQueueTime

`func (o *CIAppPipelineEventStage) SetQueueTime(v int64)`

SetQueueTime sets QueueTime field to given value.

### HasQueueTime

`func (o *CIAppPipelineEventStage) HasQueueTime() bool`

HasQueueTime returns a boolean if a field has been set.

### SetQueueTimeNil

`func (o *CIAppPipelineEventStage) SetQueueTimeNil(b bool)`

 SetQueueTimeNil sets the value for QueueTime to be an explicit nil

### UnsetQueueTime
`func (o *CIAppPipelineEventStage) UnsetQueueTime()`

UnsetQueueTime ensures that no value is present for QueueTime, not even an explicit nil
### GetStart

`func (o *CIAppPipelineEventStage) GetStart() time.Time`

GetStart returns the Start field if non-nil, zero value otherwise.

### GetStartOk

`func (o *CIAppPipelineEventStage) GetStartOk() (*time.Time, bool)`

GetStartOk returns a tuple with the Start field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStart

`func (o *CIAppPipelineEventStage) SetStart(v time.Time)`

SetStart sets Start field to given value.


### GetStatus

`func (o *CIAppPipelineEventStage) GetStatus() CIAppPipelineEventStageStatus`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *CIAppPipelineEventStage) GetStatusOk() (*CIAppPipelineEventStageStatus, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *CIAppPipelineEventStage) SetStatus(v CIAppPipelineEventStageStatus)`

SetStatus sets Status field to given value.


### GetTags

`func (o *CIAppPipelineEventStage) GetTags() []string`

GetTags returns the Tags field if non-nil, zero value otherwise.

### GetTagsOk

`func (o *CIAppPipelineEventStage) GetTagsOk() (*[]string, bool)`

GetTagsOk returns a tuple with the Tags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTags

`func (o *CIAppPipelineEventStage) SetTags(v []string)`

SetTags sets Tags field to given value.

### HasTags

`func (o *CIAppPipelineEventStage) HasTags() bool`

HasTags returns a boolean if a field has been set.

### SetTagsNil

`func (o *CIAppPipelineEventStage) SetTagsNil(b bool)`

 SetTagsNil sets the value for Tags to be an explicit nil

### UnsetTags
`func (o *CIAppPipelineEventStage) UnsetTags()`

UnsetTags ensures that no value is present for Tags, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


