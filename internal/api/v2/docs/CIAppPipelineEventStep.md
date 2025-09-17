# CIAppPipelineEventStep

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**End** | **time.Time** | Time when the step run finished. The time format must be RFC3339. | 
**Error** | Pointer to [**NullableCIAppCIError**](CIAppCIError.md) |  | [optional] 
**Git** | Pointer to [**NullableCIAppGitInfo**](CIAppGitInfo.md) |  | [optional] 
**Id** | **string** | UUID for the step. It has to be unique within each pipeline execution. | 
**JobId** | Pointer to **NullableString** | The parent job UUID (if applicable). | [optional] 
**JobName** | Pointer to **NullableString** | The parent job name (if applicable). | [optional] 
**Level** | [**CIAppPipelineEventStepLevel**](CIAppPipelineEventStepLevel.md) |  | [default to STEP]
**Metrics** | Pointer to **[]string** | A list of user-defined metrics. The metrics must follow the &#x60;key:value&#x60; pattern and the value must be numeric. | [optional] 
**Name** | **string** | The name for the step. | 
**Node** | Pointer to [**NullableCIAppHostInfo**](CIAppHostInfo.md) |  | [optional] 
**Parameters** | Pointer to **map[string]string** | A map of key-value parameters or environment variables that were defined for the pipeline. | [optional] 
**PipelineName** | **string** | The parent pipeline name. | 
**PipelineUniqueId** | **string** | The parent pipeline UUID. | 
**StageId** | Pointer to **NullableString** | The parent stage UUID (if applicable). | [optional] 
**StageName** | Pointer to **NullableString** | The parent stage name (if applicable). | [optional] 
**Start** | **time.Time** | Time when the step run started. The time format must be RFC3339. | 
**Status** | [**CIAppPipelineEventStepStatus**](CIAppPipelineEventStepStatus.md) |  | 
**Tags** | Pointer to **[]string** | A list of user-defined tags. The tags must follow the &#x60;key:value&#x60; pattern. | [optional] 
**Url** | Pointer to **NullableString** | The URL to look at the step in the CI provider UI. | [optional] 

## Methods

### NewCIAppPipelineEventStep

`func NewCIAppPipelineEventStep(end time.Time, id string, level CIAppPipelineEventStepLevel, name string, pipelineName string, pipelineUniqueId string, start time.Time, status CIAppPipelineEventStepStatus, ) *CIAppPipelineEventStep`

NewCIAppPipelineEventStep instantiates a new CIAppPipelineEventStep object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCIAppPipelineEventStepWithDefaults

`func NewCIAppPipelineEventStepWithDefaults() *CIAppPipelineEventStep`

NewCIAppPipelineEventStepWithDefaults instantiates a new CIAppPipelineEventStep object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEnd

`func (o *CIAppPipelineEventStep) GetEnd() time.Time`

GetEnd returns the End field if non-nil, zero value otherwise.

### GetEndOk

`func (o *CIAppPipelineEventStep) GetEndOk() (*time.Time, bool)`

GetEndOk returns a tuple with the End field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnd

`func (o *CIAppPipelineEventStep) SetEnd(v time.Time)`

SetEnd sets End field to given value.


### GetError

`func (o *CIAppPipelineEventStep) GetError() CIAppCIError`

GetError returns the Error field if non-nil, zero value otherwise.

### GetErrorOk

`func (o *CIAppPipelineEventStep) GetErrorOk() (*CIAppCIError, bool)`

GetErrorOk returns a tuple with the Error field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetError

`func (o *CIAppPipelineEventStep) SetError(v CIAppCIError)`

SetError sets Error field to given value.

### HasError

`func (o *CIAppPipelineEventStep) HasError() bool`

HasError returns a boolean if a field has been set.

### SetErrorNil

`func (o *CIAppPipelineEventStep) SetErrorNil(b bool)`

 SetErrorNil sets the value for Error to be an explicit nil

### UnsetError
`func (o *CIAppPipelineEventStep) UnsetError()`

UnsetError ensures that no value is present for Error, not even an explicit nil
### GetGit

`func (o *CIAppPipelineEventStep) GetGit() CIAppGitInfo`

GetGit returns the Git field if non-nil, zero value otherwise.

### GetGitOk

`func (o *CIAppPipelineEventStep) GetGitOk() (*CIAppGitInfo, bool)`

GetGitOk returns a tuple with the Git field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGit

`func (o *CIAppPipelineEventStep) SetGit(v CIAppGitInfo)`

SetGit sets Git field to given value.

### HasGit

`func (o *CIAppPipelineEventStep) HasGit() bool`

HasGit returns a boolean if a field has been set.

### SetGitNil

`func (o *CIAppPipelineEventStep) SetGitNil(b bool)`

 SetGitNil sets the value for Git to be an explicit nil

### UnsetGit
`func (o *CIAppPipelineEventStep) UnsetGit()`

UnsetGit ensures that no value is present for Git, not even an explicit nil
### GetId

`func (o *CIAppPipelineEventStep) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *CIAppPipelineEventStep) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *CIAppPipelineEventStep) SetId(v string)`

SetId sets Id field to given value.


### GetJobId

`func (o *CIAppPipelineEventStep) GetJobId() string`

GetJobId returns the JobId field if non-nil, zero value otherwise.

### GetJobIdOk

`func (o *CIAppPipelineEventStep) GetJobIdOk() (*string, bool)`

GetJobIdOk returns a tuple with the JobId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetJobId

`func (o *CIAppPipelineEventStep) SetJobId(v string)`

SetJobId sets JobId field to given value.

### HasJobId

`func (o *CIAppPipelineEventStep) HasJobId() bool`

HasJobId returns a boolean if a field has been set.

### SetJobIdNil

`func (o *CIAppPipelineEventStep) SetJobIdNil(b bool)`

 SetJobIdNil sets the value for JobId to be an explicit nil

### UnsetJobId
`func (o *CIAppPipelineEventStep) UnsetJobId()`

UnsetJobId ensures that no value is present for JobId, not even an explicit nil
### GetJobName

`func (o *CIAppPipelineEventStep) GetJobName() string`

GetJobName returns the JobName field if non-nil, zero value otherwise.

### GetJobNameOk

`func (o *CIAppPipelineEventStep) GetJobNameOk() (*string, bool)`

GetJobNameOk returns a tuple with the JobName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetJobName

`func (o *CIAppPipelineEventStep) SetJobName(v string)`

SetJobName sets JobName field to given value.

### HasJobName

`func (o *CIAppPipelineEventStep) HasJobName() bool`

HasJobName returns a boolean if a field has been set.

### SetJobNameNil

`func (o *CIAppPipelineEventStep) SetJobNameNil(b bool)`

 SetJobNameNil sets the value for JobName to be an explicit nil

### UnsetJobName
`func (o *CIAppPipelineEventStep) UnsetJobName()`

UnsetJobName ensures that no value is present for JobName, not even an explicit nil
### GetLevel

`func (o *CIAppPipelineEventStep) GetLevel() CIAppPipelineEventStepLevel`

GetLevel returns the Level field if non-nil, zero value otherwise.

### GetLevelOk

`func (o *CIAppPipelineEventStep) GetLevelOk() (*CIAppPipelineEventStepLevel, bool)`

GetLevelOk returns a tuple with the Level field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLevel

`func (o *CIAppPipelineEventStep) SetLevel(v CIAppPipelineEventStepLevel)`

SetLevel sets Level field to given value.


### GetMetrics

`func (o *CIAppPipelineEventStep) GetMetrics() []string`

GetMetrics returns the Metrics field if non-nil, zero value otherwise.

### GetMetricsOk

`func (o *CIAppPipelineEventStep) GetMetricsOk() (*[]string, bool)`

GetMetricsOk returns a tuple with the Metrics field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetrics

`func (o *CIAppPipelineEventStep) SetMetrics(v []string)`

SetMetrics sets Metrics field to given value.

### HasMetrics

`func (o *CIAppPipelineEventStep) HasMetrics() bool`

HasMetrics returns a boolean if a field has been set.

### SetMetricsNil

`func (o *CIAppPipelineEventStep) SetMetricsNil(b bool)`

 SetMetricsNil sets the value for Metrics to be an explicit nil

### UnsetMetrics
`func (o *CIAppPipelineEventStep) UnsetMetrics()`

UnsetMetrics ensures that no value is present for Metrics, not even an explicit nil
### GetName

`func (o *CIAppPipelineEventStep) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *CIAppPipelineEventStep) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *CIAppPipelineEventStep) SetName(v string)`

SetName sets Name field to given value.


### GetNode

`func (o *CIAppPipelineEventStep) GetNode() CIAppHostInfo`

GetNode returns the Node field if non-nil, zero value otherwise.

### GetNodeOk

`func (o *CIAppPipelineEventStep) GetNodeOk() (*CIAppHostInfo, bool)`

GetNodeOk returns a tuple with the Node field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNode

`func (o *CIAppPipelineEventStep) SetNode(v CIAppHostInfo)`

SetNode sets Node field to given value.

### HasNode

`func (o *CIAppPipelineEventStep) HasNode() bool`

HasNode returns a boolean if a field has been set.

### SetNodeNil

`func (o *CIAppPipelineEventStep) SetNodeNil(b bool)`

 SetNodeNil sets the value for Node to be an explicit nil

### UnsetNode
`func (o *CIAppPipelineEventStep) UnsetNode()`

UnsetNode ensures that no value is present for Node, not even an explicit nil
### GetParameters

`func (o *CIAppPipelineEventStep) GetParameters() map[string]string`

GetParameters returns the Parameters field if non-nil, zero value otherwise.

### GetParametersOk

`func (o *CIAppPipelineEventStep) GetParametersOk() (*map[string]string, bool)`

GetParametersOk returns a tuple with the Parameters field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetParameters

`func (o *CIAppPipelineEventStep) SetParameters(v map[string]string)`

SetParameters sets Parameters field to given value.

### HasParameters

`func (o *CIAppPipelineEventStep) HasParameters() bool`

HasParameters returns a boolean if a field has been set.

### SetParametersNil

`func (o *CIAppPipelineEventStep) SetParametersNil(b bool)`

 SetParametersNil sets the value for Parameters to be an explicit nil

### UnsetParameters
`func (o *CIAppPipelineEventStep) UnsetParameters()`

UnsetParameters ensures that no value is present for Parameters, not even an explicit nil
### GetPipelineName

`func (o *CIAppPipelineEventStep) GetPipelineName() string`

GetPipelineName returns the PipelineName field if non-nil, zero value otherwise.

### GetPipelineNameOk

`func (o *CIAppPipelineEventStep) GetPipelineNameOk() (*string, bool)`

GetPipelineNameOk returns a tuple with the PipelineName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPipelineName

`func (o *CIAppPipelineEventStep) SetPipelineName(v string)`

SetPipelineName sets PipelineName field to given value.


### GetPipelineUniqueId

`func (o *CIAppPipelineEventStep) GetPipelineUniqueId() string`

GetPipelineUniqueId returns the PipelineUniqueId field if non-nil, zero value otherwise.

### GetPipelineUniqueIdOk

`func (o *CIAppPipelineEventStep) GetPipelineUniqueIdOk() (*string, bool)`

GetPipelineUniqueIdOk returns a tuple with the PipelineUniqueId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPipelineUniqueId

`func (o *CIAppPipelineEventStep) SetPipelineUniqueId(v string)`

SetPipelineUniqueId sets PipelineUniqueId field to given value.


### GetStageId

`func (o *CIAppPipelineEventStep) GetStageId() string`

GetStageId returns the StageId field if non-nil, zero value otherwise.

### GetStageIdOk

`func (o *CIAppPipelineEventStep) GetStageIdOk() (*string, bool)`

GetStageIdOk returns a tuple with the StageId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStageId

`func (o *CIAppPipelineEventStep) SetStageId(v string)`

SetStageId sets StageId field to given value.

### HasStageId

`func (o *CIAppPipelineEventStep) HasStageId() bool`

HasStageId returns a boolean if a field has been set.

### SetStageIdNil

`func (o *CIAppPipelineEventStep) SetStageIdNil(b bool)`

 SetStageIdNil sets the value for StageId to be an explicit nil

### UnsetStageId
`func (o *CIAppPipelineEventStep) UnsetStageId()`

UnsetStageId ensures that no value is present for StageId, not even an explicit nil
### GetStageName

`func (o *CIAppPipelineEventStep) GetStageName() string`

GetStageName returns the StageName field if non-nil, zero value otherwise.

### GetStageNameOk

`func (o *CIAppPipelineEventStep) GetStageNameOk() (*string, bool)`

GetStageNameOk returns a tuple with the StageName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStageName

`func (o *CIAppPipelineEventStep) SetStageName(v string)`

SetStageName sets StageName field to given value.

### HasStageName

`func (o *CIAppPipelineEventStep) HasStageName() bool`

HasStageName returns a boolean if a field has been set.

### SetStageNameNil

`func (o *CIAppPipelineEventStep) SetStageNameNil(b bool)`

 SetStageNameNil sets the value for StageName to be an explicit nil

### UnsetStageName
`func (o *CIAppPipelineEventStep) UnsetStageName()`

UnsetStageName ensures that no value is present for StageName, not even an explicit nil
### GetStart

`func (o *CIAppPipelineEventStep) GetStart() time.Time`

GetStart returns the Start field if non-nil, zero value otherwise.

### GetStartOk

`func (o *CIAppPipelineEventStep) GetStartOk() (*time.Time, bool)`

GetStartOk returns a tuple with the Start field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStart

`func (o *CIAppPipelineEventStep) SetStart(v time.Time)`

SetStart sets Start field to given value.


### GetStatus

`func (o *CIAppPipelineEventStep) GetStatus() CIAppPipelineEventStepStatus`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *CIAppPipelineEventStep) GetStatusOk() (*CIAppPipelineEventStepStatus, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *CIAppPipelineEventStep) SetStatus(v CIAppPipelineEventStepStatus)`

SetStatus sets Status field to given value.


### GetTags

`func (o *CIAppPipelineEventStep) GetTags() []string`

GetTags returns the Tags field if non-nil, zero value otherwise.

### GetTagsOk

`func (o *CIAppPipelineEventStep) GetTagsOk() (*[]string, bool)`

GetTagsOk returns a tuple with the Tags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTags

`func (o *CIAppPipelineEventStep) SetTags(v []string)`

SetTags sets Tags field to given value.

### HasTags

`func (o *CIAppPipelineEventStep) HasTags() bool`

HasTags returns a boolean if a field has been set.

### SetTagsNil

`func (o *CIAppPipelineEventStep) SetTagsNil(b bool)`

 SetTagsNil sets the value for Tags to be an explicit nil

### UnsetTags
`func (o *CIAppPipelineEventStep) UnsetTags()`

UnsetTags ensures that no value is present for Tags, not even an explicit nil
### GetUrl

`func (o *CIAppPipelineEventStep) GetUrl() string`

GetUrl returns the Url field if non-nil, zero value otherwise.

### GetUrlOk

`func (o *CIAppPipelineEventStep) GetUrlOk() (*string, bool)`

GetUrlOk returns a tuple with the Url field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrl

`func (o *CIAppPipelineEventStep) SetUrl(v string)`

SetUrl sets Url field to given value.

### HasUrl

`func (o *CIAppPipelineEventStep) HasUrl() bool`

HasUrl returns a boolean if a field has been set.

### SetUrlNil

`func (o *CIAppPipelineEventStep) SetUrlNil(b bool)`

 SetUrlNil sets the value for Url to be an explicit nil

### UnsetUrl
`func (o *CIAppPipelineEventStep) UnsetUrl()`

UnsetUrl ensures that no value is present for Url, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


