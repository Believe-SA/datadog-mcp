# SecurityMonitoringRuleNewValueOptions

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ForgetAfter** | Pointer to [**SecurityMonitoringRuleNewValueOptionsForgetAfter**](SecurityMonitoringRuleNewValueOptionsForgetAfter.md) |  | [optional] 
**LearningDuration** | Pointer to [**SecurityMonitoringRuleNewValueOptionsLearningDuration**](SecurityMonitoringRuleNewValueOptionsLearningDuration.md) |  | [optional] [default to ZERO_DAYS]
**LearningMethod** | Pointer to [**SecurityMonitoringRuleNewValueOptionsLearningMethod**](SecurityMonitoringRuleNewValueOptionsLearningMethod.md) |  | [optional] [default to DURATION]
**LearningThreshold** | Pointer to [**SecurityMonitoringRuleNewValueOptionsLearningThreshold**](SecurityMonitoringRuleNewValueOptionsLearningThreshold.md) |  | [optional] [default to ZERO_OCCURRENCES]

## Methods

### NewSecurityMonitoringRuleNewValueOptions

`func NewSecurityMonitoringRuleNewValueOptions() *SecurityMonitoringRuleNewValueOptions`

NewSecurityMonitoringRuleNewValueOptions instantiates a new SecurityMonitoringRuleNewValueOptions object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSecurityMonitoringRuleNewValueOptionsWithDefaults

`func NewSecurityMonitoringRuleNewValueOptionsWithDefaults() *SecurityMonitoringRuleNewValueOptions`

NewSecurityMonitoringRuleNewValueOptionsWithDefaults instantiates a new SecurityMonitoringRuleNewValueOptions object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetForgetAfter

`func (o *SecurityMonitoringRuleNewValueOptions) GetForgetAfter() SecurityMonitoringRuleNewValueOptionsForgetAfter`

GetForgetAfter returns the ForgetAfter field if non-nil, zero value otherwise.

### GetForgetAfterOk

`func (o *SecurityMonitoringRuleNewValueOptions) GetForgetAfterOk() (*SecurityMonitoringRuleNewValueOptionsForgetAfter, bool)`

GetForgetAfterOk returns a tuple with the ForgetAfter field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetForgetAfter

`func (o *SecurityMonitoringRuleNewValueOptions) SetForgetAfter(v SecurityMonitoringRuleNewValueOptionsForgetAfter)`

SetForgetAfter sets ForgetAfter field to given value.

### HasForgetAfter

`func (o *SecurityMonitoringRuleNewValueOptions) HasForgetAfter() bool`

HasForgetAfter returns a boolean if a field has been set.

### GetLearningDuration

`func (o *SecurityMonitoringRuleNewValueOptions) GetLearningDuration() SecurityMonitoringRuleNewValueOptionsLearningDuration`

GetLearningDuration returns the LearningDuration field if non-nil, zero value otherwise.

### GetLearningDurationOk

`func (o *SecurityMonitoringRuleNewValueOptions) GetLearningDurationOk() (*SecurityMonitoringRuleNewValueOptionsLearningDuration, bool)`

GetLearningDurationOk returns a tuple with the LearningDuration field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLearningDuration

`func (o *SecurityMonitoringRuleNewValueOptions) SetLearningDuration(v SecurityMonitoringRuleNewValueOptionsLearningDuration)`

SetLearningDuration sets LearningDuration field to given value.

### HasLearningDuration

`func (o *SecurityMonitoringRuleNewValueOptions) HasLearningDuration() bool`

HasLearningDuration returns a boolean if a field has been set.

### GetLearningMethod

`func (o *SecurityMonitoringRuleNewValueOptions) GetLearningMethod() SecurityMonitoringRuleNewValueOptionsLearningMethod`

GetLearningMethod returns the LearningMethod field if non-nil, zero value otherwise.

### GetLearningMethodOk

`func (o *SecurityMonitoringRuleNewValueOptions) GetLearningMethodOk() (*SecurityMonitoringRuleNewValueOptionsLearningMethod, bool)`

GetLearningMethodOk returns a tuple with the LearningMethod field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLearningMethod

`func (o *SecurityMonitoringRuleNewValueOptions) SetLearningMethod(v SecurityMonitoringRuleNewValueOptionsLearningMethod)`

SetLearningMethod sets LearningMethod field to given value.

### HasLearningMethod

`func (o *SecurityMonitoringRuleNewValueOptions) HasLearningMethod() bool`

HasLearningMethod returns a boolean if a field has been set.

### GetLearningThreshold

`func (o *SecurityMonitoringRuleNewValueOptions) GetLearningThreshold() SecurityMonitoringRuleNewValueOptionsLearningThreshold`

GetLearningThreshold returns the LearningThreshold field if non-nil, zero value otherwise.

### GetLearningThresholdOk

`func (o *SecurityMonitoringRuleNewValueOptions) GetLearningThresholdOk() (*SecurityMonitoringRuleNewValueOptionsLearningThreshold, bool)`

GetLearningThresholdOk returns a tuple with the LearningThreshold field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLearningThreshold

`func (o *SecurityMonitoringRuleNewValueOptions) SetLearningThreshold(v SecurityMonitoringRuleNewValueOptionsLearningThreshold)`

SetLearningThreshold sets LearningThreshold field to given value.

### HasLearningThreshold

`func (o *SecurityMonitoringRuleNewValueOptions) HasLearningThreshold() bool`

HasLearningThreshold returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


