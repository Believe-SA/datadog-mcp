# HistoricalJobOptions

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**DetectionMethod** | Pointer to [**SecurityMonitoringRuleDetectionMethod**](SecurityMonitoringRuleDetectionMethod.md) |  | [optional] 
**EvaluationWindow** | Pointer to [**SecurityMonitoringRuleEvaluationWindow**](SecurityMonitoringRuleEvaluationWindow.md) |  | [optional] 
**ImpossibleTravelOptions** | Pointer to [**SecurityMonitoringRuleImpossibleTravelOptions**](SecurityMonitoringRuleImpossibleTravelOptions.md) |  | [optional] 
**KeepAlive** | Pointer to [**SecurityMonitoringRuleKeepAlive**](SecurityMonitoringRuleKeepAlive.md) |  | [optional] 
**MaxSignalDuration** | Pointer to [**SecurityMonitoringRuleMaxSignalDuration**](SecurityMonitoringRuleMaxSignalDuration.md) |  | [optional] 
**NewValueOptions** | Pointer to [**SecurityMonitoringRuleNewValueOptions**](SecurityMonitoringRuleNewValueOptions.md) |  | [optional] 
**ThirdPartyRuleOptions** | Pointer to [**SecurityMonitoringRuleThirdPartyOptions**](SecurityMonitoringRuleThirdPartyOptions.md) |  | [optional] 

## Methods

### NewHistoricalJobOptions

`func NewHistoricalJobOptions() *HistoricalJobOptions`

NewHistoricalJobOptions instantiates a new HistoricalJobOptions object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHistoricalJobOptionsWithDefaults

`func NewHistoricalJobOptionsWithDefaults() *HistoricalJobOptions`

NewHistoricalJobOptionsWithDefaults instantiates a new HistoricalJobOptions object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDetectionMethod

`func (o *HistoricalJobOptions) GetDetectionMethod() SecurityMonitoringRuleDetectionMethod`

GetDetectionMethod returns the DetectionMethod field if non-nil, zero value otherwise.

### GetDetectionMethodOk

`func (o *HistoricalJobOptions) GetDetectionMethodOk() (*SecurityMonitoringRuleDetectionMethod, bool)`

GetDetectionMethodOk returns a tuple with the DetectionMethod field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDetectionMethod

`func (o *HistoricalJobOptions) SetDetectionMethod(v SecurityMonitoringRuleDetectionMethod)`

SetDetectionMethod sets DetectionMethod field to given value.

### HasDetectionMethod

`func (o *HistoricalJobOptions) HasDetectionMethod() bool`

HasDetectionMethod returns a boolean if a field has been set.

### GetEvaluationWindow

`func (o *HistoricalJobOptions) GetEvaluationWindow() SecurityMonitoringRuleEvaluationWindow`

GetEvaluationWindow returns the EvaluationWindow field if non-nil, zero value otherwise.

### GetEvaluationWindowOk

`func (o *HistoricalJobOptions) GetEvaluationWindowOk() (*SecurityMonitoringRuleEvaluationWindow, bool)`

GetEvaluationWindowOk returns a tuple with the EvaluationWindow field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEvaluationWindow

`func (o *HistoricalJobOptions) SetEvaluationWindow(v SecurityMonitoringRuleEvaluationWindow)`

SetEvaluationWindow sets EvaluationWindow field to given value.

### HasEvaluationWindow

`func (o *HistoricalJobOptions) HasEvaluationWindow() bool`

HasEvaluationWindow returns a boolean if a field has been set.

### GetImpossibleTravelOptions

`func (o *HistoricalJobOptions) GetImpossibleTravelOptions() SecurityMonitoringRuleImpossibleTravelOptions`

GetImpossibleTravelOptions returns the ImpossibleTravelOptions field if non-nil, zero value otherwise.

### GetImpossibleTravelOptionsOk

`func (o *HistoricalJobOptions) GetImpossibleTravelOptionsOk() (*SecurityMonitoringRuleImpossibleTravelOptions, bool)`

GetImpossibleTravelOptionsOk returns a tuple with the ImpossibleTravelOptions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetImpossibleTravelOptions

`func (o *HistoricalJobOptions) SetImpossibleTravelOptions(v SecurityMonitoringRuleImpossibleTravelOptions)`

SetImpossibleTravelOptions sets ImpossibleTravelOptions field to given value.

### HasImpossibleTravelOptions

`func (o *HistoricalJobOptions) HasImpossibleTravelOptions() bool`

HasImpossibleTravelOptions returns a boolean if a field has been set.

### GetKeepAlive

`func (o *HistoricalJobOptions) GetKeepAlive() SecurityMonitoringRuleKeepAlive`

GetKeepAlive returns the KeepAlive field if non-nil, zero value otherwise.

### GetKeepAliveOk

`func (o *HistoricalJobOptions) GetKeepAliveOk() (*SecurityMonitoringRuleKeepAlive, bool)`

GetKeepAliveOk returns a tuple with the KeepAlive field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKeepAlive

`func (o *HistoricalJobOptions) SetKeepAlive(v SecurityMonitoringRuleKeepAlive)`

SetKeepAlive sets KeepAlive field to given value.

### HasKeepAlive

`func (o *HistoricalJobOptions) HasKeepAlive() bool`

HasKeepAlive returns a boolean if a field has been set.

### GetMaxSignalDuration

`func (o *HistoricalJobOptions) GetMaxSignalDuration() SecurityMonitoringRuleMaxSignalDuration`

GetMaxSignalDuration returns the MaxSignalDuration field if non-nil, zero value otherwise.

### GetMaxSignalDurationOk

`func (o *HistoricalJobOptions) GetMaxSignalDurationOk() (*SecurityMonitoringRuleMaxSignalDuration, bool)`

GetMaxSignalDurationOk returns a tuple with the MaxSignalDuration field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxSignalDuration

`func (o *HistoricalJobOptions) SetMaxSignalDuration(v SecurityMonitoringRuleMaxSignalDuration)`

SetMaxSignalDuration sets MaxSignalDuration field to given value.

### HasMaxSignalDuration

`func (o *HistoricalJobOptions) HasMaxSignalDuration() bool`

HasMaxSignalDuration returns a boolean if a field has been set.

### GetNewValueOptions

`func (o *HistoricalJobOptions) GetNewValueOptions() SecurityMonitoringRuleNewValueOptions`

GetNewValueOptions returns the NewValueOptions field if non-nil, zero value otherwise.

### GetNewValueOptionsOk

`func (o *HistoricalJobOptions) GetNewValueOptionsOk() (*SecurityMonitoringRuleNewValueOptions, bool)`

GetNewValueOptionsOk returns a tuple with the NewValueOptions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNewValueOptions

`func (o *HistoricalJobOptions) SetNewValueOptions(v SecurityMonitoringRuleNewValueOptions)`

SetNewValueOptions sets NewValueOptions field to given value.

### HasNewValueOptions

`func (o *HistoricalJobOptions) HasNewValueOptions() bool`

HasNewValueOptions returns a boolean if a field has been set.

### GetThirdPartyRuleOptions

`func (o *HistoricalJobOptions) GetThirdPartyRuleOptions() SecurityMonitoringRuleThirdPartyOptions`

GetThirdPartyRuleOptions returns the ThirdPartyRuleOptions field if non-nil, zero value otherwise.

### GetThirdPartyRuleOptionsOk

`func (o *HistoricalJobOptions) GetThirdPartyRuleOptionsOk() (*SecurityMonitoringRuleThirdPartyOptions, bool)`

GetThirdPartyRuleOptionsOk returns a tuple with the ThirdPartyRuleOptions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetThirdPartyRuleOptions

`func (o *HistoricalJobOptions) SetThirdPartyRuleOptions(v SecurityMonitoringRuleThirdPartyOptions)`

SetThirdPartyRuleOptions sets ThirdPartyRuleOptions field to given value.

### HasThirdPartyRuleOptions

`func (o *HistoricalJobOptions) HasThirdPartyRuleOptions() bool`

HasThirdPartyRuleOptions returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


