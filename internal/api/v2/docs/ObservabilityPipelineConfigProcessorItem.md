# ObservabilityPipelineConfigProcessorItem

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** | The unique identifier for this component. Used to reference this component in other parts of the pipeline (for example, as the &#x60;input&#x60; to downstream components). | 
**Include** | **string** | A Datadog search query used to determine which logs this processor targets. | 
**Inputs** | **[]string** | A list of component IDs whose output is used as the &#x60;input&#x60; for this component. | 
**Type** | [**ObservabilityPipelineDatadogTagsProcessorType**](ObservabilityPipelineDatadogTagsProcessorType.md) |  | [default to DATADOG_TAGS]
**Field** | **string** | The name of the log field that contains a JSON string. | 
**DropEvents** | **bool** | If set to &#x60;true&#x60;, logs that matched the quota filter and sent after the quota has been met are dropped; only logs that did not match the filter query continue through the pipeline. | 
**IgnoreWhenMissingPartitions** | Pointer to **bool** | If &#x60;true&#x60;, the processor skips quota checks when partition fields are missing from the logs. | [optional] 
**Limit** | [**ObservabilityPipelineQuotaProcessorLimit**](ObservabilityPipelineQuotaProcessorLimit.md) |  | 
**Name** | **string** | Name of the quota. | 
**OverflowAction** | Pointer to [**ObservabilityPipelineQuotaProcessorOverflowAction**](ObservabilityPipelineQuotaProcessorOverflowAction.md) |  | [optional] 
**Overrides** | Pointer to [**[]ObservabilityPipelineQuotaProcessorOverride**](ObservabilityPipelineQuotaProcessorOverride.md) | A list of alternate quota rules that apply to specific sets of events, identified by matching field values. Each override can define a custom limit. | [optional] 
**PartitionFields** | Pointer to **[]string** | A list of fields used to segment log traffic for quota enforcement. Quotas are tracked independently by unique combinations of these field values. | [optional] 
**Fields** | **[]string** | A list of log field paths to check for duplicates. | 
**Metrics** | [**[]ObservabilityPipelineGeneratedMetric**](ObservabilityPipelineGeneratedMetric.md) | Configuration for generating individual metrics. | 
**Percentage** | Pointer to **float64** | The percentage of logs to sample. | [optional] 
**Rate** | Pointer to **int64** | Number of events to sample (1 in N). | [optional] 
**DisableLibraryRules** | Pointer to **bool** | If set to &#x60;true&#x60;, disables the default Grok rules provided by Datadog. | [optional] [default to false]
**Rules** | [**[]ObservabilityPipelineSensitiveDataScannerProcessorRule**](ObservabilityPipelineSensitiveDataScannerProcessorRule.md) | A list of rules for identifying and acting on sensitive data patterns. | 
**Mappings** | [**[]ObservabilityPipelineOcsfMapperProcessorMapping**](ObservabilityPipelineOcsfMapperProcessorMapping.md) | A list of mapping rules to convert events to the OCSF format. | 
**Variables** | [**[]ObservabilityPipelineAddEnvVarsProcessorVariable**](ObservabilityPipelineAddEnvVarsProcessorVariable.md) | A list of environment variable mappings to apply to log fields. | 
**Mode** | [**ObservabilityPipelineDatadogTagsProcessorMode**](ObservabilityPipelineDatadogTagsProcessorMode.md) |  | 
**File** | Pointer to [**ObservabilityPipelineEnrichmentTableFile**](ObservabilityPipelineEnrichmentTableFile.md) |  | [optional] 
**Geoip** | Pointer to [**ObservabilityPipelineEnrichmentTableGeoIp**](ObservabilityPipelineEnrichmentTableGeoIp.md) |  | [optional] 
**Target** | **string** | Path where enrichment results should be stored in the log. | 
**GroupBy** | **[]string** | Optional list of fields used to group events before the threshold has been reached. | 
**MergeStrategies** | [**[]ObservabilityPipelineReduceProcessorMergeStrategy**](ObservabilityPipelineReduceProcessorMergeStrategy.md) | List of merge strategies defining how values from grouped events should be combined. | 
**Threshold** | **int64** | the number of events allowed in a given time window. Events sent after the threshold has been reached, are dropped. | 
**Window** | **float64** | The time window in seconds over which the threshold applies. | 
**Remaps** | [**[]ObservabilityPipelineCustomProcessorRemap**](ObservabilityPipelineCustomProcessorRemap.md) | Array of VRL remap rules. | 
**Action** | [**ObservabilityPipelineDatadogTagsProcessorAction**](ObservabilityPipelineDatadogTagsProcessorAction.md) |  | 
**Keys** | **[]string** | A list of tag keys. | 

## Methods

### NewObservabilityPipelineConfigProcessorItem

`func NewObservabilityPipelineConfigProcessorItem(id string, include string, inputs []string, type_ ObservabilityPipelineDatadogTagsProcessorType, field string, dropEvents bool, limit ObservabilityPipelineQuotaProcessorLimit, name string, fields []string, metrics []ObservabilityPipelineGeneratedMetric, rules []ObservabilityPipelineSensitiveDataScannerProcessorRule, mappings []ObservabilityPipelineOcsfMapperProcessorMapping, variables []ObservabilityPipelineAddEnvVarsProcessorVariable, mode ObservabilityPipelineDatadogTagsProcessorMode, target string, groupBy []string, mergeStrategies []ObservabilityPipelineReduceProcessorMergeStrategy, threshold int64, window float64, remaps []ObservabilityPipelineCustomProcessorRemap, action ObservabilityPipelineDatadogTagsProcessorAction, keys []string, ) *ObservabilityPipelineConfigProcessorItem`

NewObservabilityPipelineConfigProcessorItem instantiates a new ObservabilityPipelineConfigProcessorItem object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewObservabilityPipelineConfigProcessorItemWithDefaults

`func NewObservabilityPipelineConfigProcessorItemWithDefaults() *ObservabilityPipelineConfigProcessorItem`

NewObservabilityPipelineConfigProcessorItemWithDefaults instantiates a new ObservabilityPipelineConfigProcessorItem object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *ObservabilityPipelineConfigProcessorItem) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ObservabilityPipelineConfigProcessorItem) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ObservabilityPipelineConfigProcessorItem) SetId(v string)`

SetId sets Id field to given value.


### GetInclude

`func (o *ObservabilityPipelineConfigProcessorItem) GetInclude() string`

GetInclude returns the Include field if non-nil, zero value otherwise.

### GetIncludeOk

`func (o *ObservabilityPipelineConfigProcessorItem) GetIncludeOk() (*string, bool)`

GetIncludeOk returns a tuple with the Include field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInclude

`func (o *ObservabilityPipelineConfigProcessorItem) SetInclude(v string)`

SetInclude sets Include field to given value.


### GetInputs

`func (o *ObservabilityPipelineConfigProcessorItem) GetInputs() []string`

GetInputs returns the Inputs field if non-nil, zero value otherwise.

### GetInputsOk

`func (o *ObservabilityPipelineConfigProcessorItem) GetInputsOk() (*[]string, bool)`

GetInputsOk returns a tuple with the Inputs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInputs

`func (o *ObservabilityPipelineConfigProcessorItem) SetInputs(v []string)`

SetInputs sets Inputs field to given value.


### GetType

`func (o *ObservabilityPipelineConfigProcessorItem) GetType() ObservabilityPipelineDatadogTagsProcessorType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ObservabilityPipelineConfigProcessorItem) GetTypeOk() (*ObservabilityPipelineDatadogTagsProcessorType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ObservabilityPipelineConfigProcessorItem) SetType(v ObservabilityPipelineDatadogTagsProcessorType)`

SetType sets Type field to given value.


### GetField

`func (o *ObservabilityPipelineConfigProcessorItem) GetField() string`

GetField returns the Field field if non-nil, zero value otherwise.

### GetFieldOk

`func (o *ObservabilityPipelineConfigProcessorItem) GetFieldOk() (*string, bool)`

GetFieldOk returns a tuple with the Field field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetField

`func (o *ObservabilityPipelineConfigProcessorItem) SetField(v string)`

SetField sets Field field to given value.


### GetDropEvents

`func (o *ObservabilityPipelineConfigProcessorItem) GetDropEvents() bool`

GetDropEvents returns the DropEvents field if non-nil, zero value otherwise.

### GetDropEventsOk

`func (o *ObservabilityPipelineConfigProcessorItem) GetDropEventsOk() (*bool, bool)`

GetDropEventsOk returns a tuple with the DropEvents field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDropEvents

`func (o *ObservabilityPipelineConfigProcessorItem) SetDropEvents(v bool)`

SetDropEvents sets DropEvents field to given value.


### GetIgnoreWhenMissingPartitions

`func (o *ObservabilityPipelineConfigProcessorItem) GetIgnoreWhenMissingPartitions() bool`

GetIgnoreWhenMissingPartitions returns the IgnoreWhenMissingPartitions field if non-nil, zero value otherwise.

### GetIgnoreWhenMissingPartitionsOk

`func (o *ObservabilityPipelineConfigProcessorItem) GetIgnoreWhenMissingPartitionsOk() (*bool, bool)`

GetIgnoreWhenMissingPartitionsOk returns a tuple with the IgnoreWhenMissingPartitions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIgnoreWhenMissingPartitions

`func (o *ObservabilityPipelineConfigProcessorItem) SetIgnoreWhenMissingPartitions(v bool)`

SetIgnoreWhenMissingPartitions sets IgnoreWhenMissingPartitions field to given value.

### HasIgnoreWhenMissingPartitions

`func (o *ObservabilityPipelineConfigProcessorItem) HasIgnoreWhenMissingPartitions() bool`

HasIgnoreWhenMissingPartitions returns a boolean if a field has been set.

### GetLimit

`func (o *ObservabilityPipelineConfigProcessorItem) GetLimit() ObservabilityPipelineQuotaProcessorLimit`

GetLimit returns the Limit field if non-nil, zero value otherwise.

### GetLimitOk

`func (o *ObservabilityPipelineConfigProcessorItem) GetLimitOk() (*ObservabilityPipelineQuotaProcessorLimit, bool)`

GetLimitOk returns a tuple with the Limit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLimit

`func (o *ObservabilityPipelineConfigProcessorItem) SetLimit(v ObservabilityPipelineQuotaProcessorLimit)`

SetLimit sets Limit field to given value.


### GetName

`func (o *ObservabilityPipelineConfigProcessorItem) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *ObservabilityPipelineConfigProcessorItem) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *ObservabilityPipelineConfigProcessorItem) SetName(v string)`

SetName sets Name field to given value.


### GetOverflowAction

`func (o *ObservabilityPipelineConfigProcessorItem) GetOverflowAction() ObservabilityPipelineQuotaProcessorOverflowAction`

GetOverflowAction returns the OverflowAction field if non-nil, zero value otherwise.

### GetOverflowActionOk

`func (o *ObservabilityPipelineConfigProcessorItem) GetOverflowActionOk() (*ObservabilityPipelineQuotaProcessorOverflowAction, bool)`

GetOverflowActionOk returns a tuple with the OverflowAction field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOverflowAction

`func (o *ObservabilityPipelineConfigProcessorItem) SetOverflowAction(v ObservabilityPipelineQuotaProcessorOverflowAction)`

SetOverflowAction sets OverflowAction field to given value.

### HasOverflowAction

`func (o *ObservabilityPipelineConfigProcessorItem) HasOverflowAction() bool`

HasOverflowAction returns a boolean if a field has been set.

### GetOverrides

`func (o *ObservabilityPipelineConfigProcessorItem) GetOverrides() []ObservabilityPipelineQuotaProcessorOverride`

GetOverrides returns the Overrides field if non-nil, zero value otherwise.

### GetOverridesOk

`func (o *ObservabilityPipelineConfigProcessorItem) GetOverridesOk() (*[]ObservabilityPipelineQuotaProcessorOverride, bool)`

GetOverridesOk returns a tuple with the Overrides field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOverrides

`func (o *ObservabilityPipelineConfigProcessorItem) SetOverrides(v []ObservabilityPipelineQuotaProcessorOverride)`

SetOverrides sets Overrides field to given value.

### HasOverrides

`func (o *ObservabilityPipelineConfigProcessorItem) HasOverrides() bool`

HasOverrides returns a boolean if a field has been set.

### GetPartitionFields

`func (o *ObservabilityPipelineConfigProcessorItem) GetPartitionFields() []string`

GetPartitionFields returns the PartitionFields field if non-nil, zero value otherwise.

### GetPartitionFieldsOk

`func (o *ObservabilityPipelineConfigProcessorItem) GetPartitionFieldsOk() (*[]string, bool)`

GetPartitionFieldsOk returns a tuple with the PartitionFields field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPartitionFields

`func (o *ObservabilityPipelineConfigProcessorItem) SetPartitionFields(v []string)`

SetPartitionFields sets PartitionFields field to given value.

### HasPartitionFields

`func (o *ObservabilityPipelineConfigProcessorItem) HasPartitionFields() bool`

HasPartitionFields returns a boolean if a field has been set.

### GetFields

`func (o *ObservabilityPipelineConfigProcessorItem) GetFields() []string`

GetFields returns the Fields field if non-nil, zero value otherwise.

### GetFieldsOk

`func (o *ObservabilityPipelineConfigProcessorItem) GetFieldsOk() (*[]string, bool)`

GetFieldsOk returns a tuple with the Fields field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFields

`func (o *ObservabilityPipelineConfigProcessorItem) SetFields(v []string)`

SetFields sets Fields field to given value.


### GetMetrics

`func (o *ObservabilityPipelineConfigProcessorItem) GetMetrics() []ObservabilityPipelineGeneratedMetric`

GetMetrics returns the Metrics field if non-nil, zero value otherwise.

### GetMetricsOk

`func (o *ObservabilityPipelineConfigProcessorItem) GetMetricsOk() (*[]ObservabilityPipelineGeneratedMetric, bool)`

GetMetricsOk returns a tuple with the Metrics field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetrics

`func (o *ObservabilityPipelineConfigProcessorItem) SetMetrics(v []ObservabilityPipelineGeneratedMetric)`

SetMetrics sets Metrics field to given value.


### GetPercentage

`func (o *ObservabilityPipelineConfigProcessorItem) GetPercentage() float64`

GetPercentage returns the Percentage field if non-nil, zero value otherwise.

### GetPercentageOk

`func (o *ObservabilityPipelineConfigProcessorItem) GetPercentageOk() (*float64, bool)`

GetPercentageOk returns a tuple with the Percentage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPercentage

`func (o *ObservabilityPipelineConfigProcessorItem) SetPercentage(v float64)`

SetPercentage sets Percentage field to given value.

### HasPercentage

`func (o *ObservabilityPipelineConfigProcessorItem) HasPercentage() bool`

HasPercentage returns a boolean if a field has been set.

### GetRate

`func (o *ObservabilityPipelineConfigProcessorItem) GetRate() int64`

GetRate returns the Rate field if non-nil, zero value otherwise.

### GetRateOk

`func (o *ObservabilityPipelineConfigProcessorItem) GetRateOk() (*int64, bool)`

GetRateOk returns a tuple with the Rate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRate

`func (o *ObservabilityPipelineConfigProcessorItem) SetRate(v int64)`

SetRate sets Rate field to given value.

### HasRate

`func (o *ObservabilityPipelineConfigProcessorItem) HasRate() bool`

HasRate returns a boolean if a field has been set.

### GetDisableLibraryRules

`func (o *ObservabilityPipelineConfigProcessorItem) GetDisableLibraryRules() bool`

GetDisableLibraryRules returns the DisableLibraryRules field if non-nil, zero value otherwise.

### GetDisableLibraryRulesOk

`func (o *ObservabilityPipelineConfigProcessorItem) GetDisableLibraryRulesOk() (*bool, bool)`

GetDisableLibraryRulesOk returns a tuple with the DisableLibraryRules field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisableLibraryRules

`func (o *ObservabilityPipelineConfigProcessorItem) SetDisableLibraryRules(v bool)`

SetDisableLibraryRules sets DisableLibraryRules field to given value.

### HasDisableLibraryRules

`func (o *ObservabilityPipelineConfigProcessorItem) HasDisableLibraryRules() bool`

HasDisableLibraryRules returns a boolean if a field has been set.

### GetRules

`func (o *ObservabilityPipelineConfigProcessorItem) GetRules() []ObservabilityPipelineSensitiveDataScannerProcessorRule`

GetRules returns the Rules field if non-nil, zero value otherwise.

### GetRulesOk

`func (o *ObservabilityPipelineConfigProcessorItem) GetRulesOk() (*[]ObservabilityPipelineSensitiveDataScannerProcessorRule, bool)`

GetRulesOk returns a tuple with the Rules field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRules

`func (o *ObservabilityPipelineConfigProcessorItem) SetRules(v []ObservabilityPipelineSensitiveDataScannerProcessorRule)`

SetRules sets Rules field to given value.


### GetMappings

`func (o *ObservabilityPipelineConfigProcessorItem) GetMappings() []ObservabilityPipelineOcsfMapperProcessorMapping`

GetMappings returns the Mappings field if non-nil, zero value otherwise.

### GetMappingsOk

`func (o *ObservabilityPipelineConfigProcessorItem) GetMappingsOk() (*[]ObservabilityPipelineOcsfMapperProcessorMapping, bool)`

GetMappingsOk returns a tuple with the Mappings field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMappings

`func (o *ObservabilityPipelineConfigProcessorItem) SetMappings(v []ObservabilityPipelineOcsfMapperProcessorMapping)`

SetMappings sets Mappings field to given value.


### GetVariables

`func (o *ObservabilityPipelineConfigProcessorItem) GetVariables() []ObservabilityPipelineAddEnvVarsProcessorVariable`

GetVariables returns the Variables field if non-nil, zero value otherwise.

### GetVariablesOk

`func (o *ObservabilityPipelineConfigProcessorItem) GetVariablesOk() (*[]ObservabilityPipelineAddEnvVarsProcessorVariable, bool)`

GetVariablesOk returns a tuple with the Variables field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVariables

`func (o *ObservabilityPipelineConfigProcessorItem) SetVariables(v []ObservabilityPipelineAddEnvVarsProcessorVariable)`

SetVariables sets Variables field to given value.


### GetMode

`func (o *ObservabilityPipelineConfigProcessorItem) GetMode() ObservabilityPipelineDatadogTagsProcessorMode`

GetMode returns the Mode field if non-nil, zero value otherwise.

### GetModeOk

`func (o *ObservabilityPipelineConfigProcessorItem) GetModeOk() (*ObservabilityPipelineDatadogTagsProcessorMode, bool)`

GetModeOk returns a tuple with the Mode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMode

`func (o *ObservabilityPipelineConfigProcessorItem) SetMode(v ObservabilityPipelineDatadogTagsProcessorMode)`

SetMode sets Mode field to given value.


### GetFile

`func (o *ObservabilityPipelineConfigProcessorItem) GetFile() ObservabilityPipelineEnrichmentTableFile`

GetFile returns the File field if non-nil, zero value otherwise.

### GetFileOk

`func (o *ObservabilityPipelineConfigProcessorItem) GetFileOk() (*ObservabilityPipelineEnrichmentTableFile, bool)`

GetFileOk returns a tuple with the File field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFile

`func (o *ObservabilityPipelineConfigProcessorItem) SetFile(v ObservabilityPipelineEnrichmentTableFile)`

SetFile sets File field to given value.

### HasFile

`func (o *ObservabilityPipelineConfigProcessorItem) HasFile() bool`

HasFile returns a boolean if a field has been set.

### GetGeoip

`func (o *ObservabilityPipelineConfigProcessorItem) GetGeoip() ObservabilityPipelineEnrichmentTableGeoIp`

GetGeoip returns the Geoip field if non-nil, zero value otherwise.

### GetGeoipOk

`func (o *ObservabilityPipelineConfigProcessorItem) GetGeoipOk() (*ObservabilityPipelineEnrichmentTableGeoIp, bool)`

GetGeoipOk returns a tuple with the Geoip field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGeoip

`func (o *ObservabilityPipelineConfigProcessorItem) SetGeoip(v ObservabilityPipelineEnrichmentTableGeoIp)`

SetGeoip sets Geoip field to given value.

### HasGeoip

`func (o *ObservabilityPipelineConfigProcessorItem) HasGeoip() bool`

HasGeoip returns a boolean if a field has been set.

### GetTarget

`func (o *ObservabilityPipelineConfigProcessorItem) GetTarget() string`

GetTarget returns the Target field if non-nil, zero value otherwise.

### GetTargetOk

`func (o *ObservabilityPipelineConfigProcessorItem) GetTargetOk() (*string, bool)`

GetTargetOk returns a tuple with the Target field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTarget

`func (o *ObservabilityPipelineConfigProcessorItem) SetTarget(v string)`

SetTarget sets Target field to given value.


### GetGroupBy

`func (o *ObservabilityPipelineConfigProcessorItem) GetGroupBy() []string`

GetGroupBy returns the GroupBy field if non-nil, zero value otherwise.

### GetGroupByOk

`func (o *ObservabilityPipelineConfigProcessorItem) GetGroupByOk() (*[]string, bool)`

GetGroupByOk returns a tuple with the GroupBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGroupBy

`func (o *ObservabilityPipelineConfigProcessorItem) SetGroupBy(v []string)`

SetGroupBy sets GroupBy field to given value.


### GetMergeStrategies

`func (o *ObservabilityPipelineConfigProcessorItem) GetMergeStrategies() []ObservabilityPipelineReduceProcessorMergeStrategy`

GetMergeStrategies returns the MergeStrategies field if non-nil, zero value otherwise.

### GetMergeStrategiesOk

`func (o *ObservabilityPipelineConfigProcessorItem) GetMergeStrategiesOk() (*[]ObservabilityPipelineReduceProcessorMergeStrategy, bool)`

GetMergeStrategiesOk returns a tuple with the MergeStrategies field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMergeStrategies

`func (o *ObservabilityPipelineConfigProcessorItem) SetMergeStrategies(v []ObservabilityPipelineReduceProcessorMergeStrategy)`

SetMergeStrategies sets MergeStrategies field to given value.


### GetThreshold

`func (o *ObservabilityPipelineConfigProcessorItem) GetThreshold() int64`

GetThreshold returns the Threshold field if non-nil, zero value otherwise.

### GetThresholdOk

`func (o *ObservabilityPipelineConfigProcessorItem) GetThresholdOk() (*int64, bool)`

GetThresholdOk returns a tuple with the Threshold field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetThreshold

`func (o *ObservabilityPipelineConfigProcessorItem) SetThreshold(v int64)`

SetThreshold sets Threshold field to given value.


### GetWindow

`func (o *ObservabilityPipelineConfigProcessorItem) GetWindow() float64`

GetWindow returns the Window field if non-nil, zero value otherwise.

### GetWindowOk

`func (o *ObservabilityPipelineConfigProcessorItem) GetWindowOk() (*float64, bool)`

GetWindowOk returns a tuple with the Window field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWindow

`func (o *ObservabilityPipelineConfigProcessorItem) SetWindow(v float64)`

SetWindow sets Window field to given value.


### GetRemaps

`func (o *ObservabilityPipelineConfigProcessorItem) GetRemaps() []ObservabilityPipelineCustomProcessorRemap`

GetRemaps returns the Remaps field if non-nil, zero value otherwise.

### GetRemapsOk

`func (o *ObservabilityPipelineConfigProcessorItem) GetRemapsOk() (*[]ObservabilityPipelineCustomProcessorRemap, bool)`

GetRemapsOk returns a tuple with the Remaps field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRemaps

`func (o *ObservabilityPipelineConfigProcessorItem) SetRemaps(v []ObservabilityPipelineCustomProcessorRemap)`

SetRemaps sets Remaps field to given value.


### GetAction

`func (o *ObservabilityPipelineConfigProcessorItem) GetAction() ObservabilityPipelineDatadogTagsProcessorAction`

GetAction returns the Action field if non-nil, zero value otherwise.

### GetActionOk

`func (o *ObservabilityPipelineConfigProcessorItem) GetActionOk() (*ObservabilityPipelineDatadogTagsProcessorAction, bool)`

GetActionOk returns a tuple with the Action field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAction

`func (o *ObservabilityPipelineConfigProcessorItem) SetAction(v ObservabilityPipelineDatadogTagsProcessorAction)`

SetAction sets Action field to given value.


### GetKeys

`func (o *ObservabilityPipelineConfigProcessorItem) GetKeys() []string`

GetKeys returns the Keys field if non-nil, zero value otherwise.

### GetKeysOk

`func (o *ObservabilityPipelineConfigProcessorItem) GetKeysOk() (*[]string, bool)`

GetKeysOk returns a tuple with the Keys field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKeys

`func (o *ObservabilityPipelineConfigProcessorItem) SetKeys(v []string)`

SetKeys sets Keys field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


