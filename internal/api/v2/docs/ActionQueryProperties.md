# ActionQueryProperties

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Condition** | Pointer to [**ActionQueryCondition**](ActionQueryCondition.md) |  | [optional] 
**DebounceInMs** | Pointer to [**ActionQueryDebounceInMs**](ActionQueryDebounceInMs.md) |  | [optional] 
**MockedOutputs** | Pointer to [**ActionQueryMockedOutputs**](ActionQueryMockedOutputs.md) |  | [optional] 
**OnlyTriggerManually** | Pointer to [**ActionQueryOnlyTriggerManually**](ActionQueryOnlyTriggerManually.md) |  | [optional] 
**Outputs** | Pointer to **string** | The post-query transformation function, which is a JavaScript function that changes the query&#39;s &#x60;.outputs&#x60; property after the query&#39;s execution. | [optional] 
**PollingIntervalInMs** | Pointer to [**ActionQueryPollingIntervalInMs**](ActionQueryPollingIntervalInMs.md) |  | [optional] 
**RequiresConfirmation** | Pointer to [**ActionQueryRequiresConfirmation**](ActionQueryRequiresConfirmation.md) |  | [optional] 
**ShowToastOnError** | Pointer to [**ActionQueryShowToastOnError**](ActionQueryShowToastOnError.md) |  | [optional] 
**Spec** | [**ActionQuerySpec**](ActionQuerySpec.md) |  | 

## Methods

### NewActionQueryProperties

`func NewActionQueryProperties(spec ActionQuerySpec, ) *ActionQueryProperties`

NewActionQueryProperties instantiates a new ActionQueryProperties object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewActionQueryPropertiesWithDefaults

`func NewActionQueryPropertiesWithDefaults() *ActionQueryProperties`

NewActionQueryPropertiesWithDefaults instantiates a new ActionQueryProperties object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCondition

`func (o *ActionQueryProperties) GetCondition() ActionQueryCondition`

GetCondition returns the Condition field if non-nil, zero value otherwise.

### GetConditionOk

`func (o *ActionQueryProperties) GetConditionOk() (*ActionQueryCondition, bool)`

GetConditionOk returns a tuple with the Condition field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCondition

`func (o *ActionQueryProperties) SetCondition(v ActionQueryCondition)`

SetCondition sets Condition field to given value.

### HasCondition

`func (o *ActionQueryProperties) HasCondition() bool`

HasCondition returns a boolean if a field has been set.

### GetDebounceInMs

`func (o *ActionQueryProperties) GetDebounceInMs() ActionQueryDebounceInMs`

GetDebounceInMs returns the DebounceInMs field if non-nil, zero value otherwise.

### GetDebounceInMsOk

`func (o *ActionQueryProperties) GetDebounceInMsOk() (*ActionQueryDebounceInMs, bool)`

GetDebounceInMsOk returns a tuple with the DebounceInMs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDebounceInMs

`func (o *ActionQueryProperties) SetDebounceInMs(v ActionQueryDebounceInMs)`

SetDebounceInMs sets DebounceInMs field to given value.

### HasDebounceInMs

`func (o *ActionQueryProperties) HasDebounceInMs() bool`

HasDebounceInMs returns a boolean if a field has been set.

### GetMockedOutputs

`func (o *ActionQueryProperties) GetMockedOutputs() ActionQueryMockedOutputs`

GetMockedOutputs returns the MockedOutputs field if non-nil, zero value otherwise.

### GetMockedOutputsOk

`func (o *ActionQueryProperties) GetMockedOutputsOk() (*ActionQueryMockedOutputs, bool)`

GetMockedOutputsOk returns a tuple with the MockedOutputs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMockedOutputs

`func (o *ActionQueryProperties) SetMockedOutputs(v ActionQueryMockedOutputs)`

SetMockedOutputs sets MockedOutputs field to given value.

### HasMockedOutputs

`func (o *ActionQueryProperties) HasMockedOutputs() bool`

HasMockedOutputs returns a boolean if a field has been set.

### GetOnlyTriggerManually

`func (o *ActionQueryProperties) GetOnlyTriggerManually() ActionQueryOnlyTriggerManually`

GetOnlyTriggerManually returns the OnlyTriggerManually field if non-nil, zero value otherwise.

### GetOnlyTriggerManuallyOk

`func (o *ActionQueryProperties) GetOnlyTriggerManuallyOk() (*ActionQueryOnlyTriggerManually, bool)`

GetOnlyTriggerManuallyOk returns a tuple with the OnlyTriggerManually field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOnlyTriggerManually

`func (o *ActionQueryProperties) SetOnlyTriggerManually(v ActionQueryOnlyTriggerManually)`

SetOnlyTriggerManually sets OnlyTriggerManually field to given value.

### HasOnlyTriggerManually

`func (o *ActionQueryProperties) HasOnlyTriggerManually() bool`

HasOnlyTriggerManually returns a boolean if a field has been set.

### GetOutputs

`func (o *ActionQueryProperties) GetOutputs() string`

GetOutputs returns the Outputs field if non-nil, zero value otherwise.

### GetOutputsOk

`func (o *ActionQueryProperties) GetOutputsOk() (*string, bool)`

GetOutputsOk returns a tuple with the Outputs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOutputs

`func (o *ActionQueryProperties) SetOutputs(v string)`

SetOutputs sets Outputs field to given value.

### HasOutputs

`func (o *ActionQueryProperties) HasOutputs() bool`

HasOutputs returns a boolean if a field has been set.

### GetPollingIntervalInMs

`func (o *ActionQueryProperties) GetPollingIntervalInMs() ActionQueryPollingIntervalInMs`

GetPollingIntervalInMs returns the PollingIntervalInMs field if non-nil, zero value otherwise.

### GetPollingIntervalInMsOk

`func (o *ActionQueryProperties) GetPollingIntervalInMsOk() (*ActionQueryPollingIntervalInMs, bool)`

GetPollingIntervalInMsOk returns a tuple with the PollingIntervalInMs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPollingIntervalInMs

`func (o *ActionQueryProperties) SetPollingIntervalInMs(v ActionQueryPollingIntervalInMs)`

SetPollingIntervalInMs sets PollingIntervalInMs field to given value.

### HasPollingIntervalInMs

`func (o *ActionQueryProperties) HasPollingIntervalInMs() bool`

HasPollingIntervalInMs returns a boolean if a field has been set.

### GetRequiresConfirmation

`func (o *ActionQueryProperties) GetRequiresConfirmation() ActionQueryRequiresConfirmation`

GetRequiresConfirmation returns the RequiresConfirmation field if non-nil, zero value otherwise.

### GetRequiresConfirmationOk

`func (o *ActionQueryProperties) GetRequiresConfirmationOk() (*ActionQueryRequiresConfirmation, bool)`

GetRequiresConfirmationOk returns a tuple with the RequiresConfirmation field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRequiresConfirmation

`func (o *ActionQueryProperties) SetRequiresConfirmation(v ActionQueryRequiresConfirmation)`

SetRequiresConfirmation sets RequiresConfirmation field to given value.

### HasRequiresConfirmation

`func (o *ActionQueryProperties) HasRequiresConfirmation() bool`

HasRequiresConfirmation returns a boolean if a field has been set.

### GetShowToastOnError

`func (o *ActionQueryProperties) GetShowToastOnError() ActionQueryShowToastOnError`

GetShowToastOnError returns the ShowToastOnError field if non-nil, zero value otherwise.

### GetShowToastOnErrorOk

`func (o *ActionQueryProperties) GetShowToastOnErrorOk() (*ActionQueryShowToastOnError, bool)`

GetShowToastOnErrorOk returns a tuple with the ShowToastOnError field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetShowToastOnError

`func (o *ActionQueryProperties) SetShowToastOnError(v ActionQueryShowToastOnError)`

SetShowToastOnError sets ShowToastOnError field to given value.

### HasShowToastOnError

`func (o *ActionQueryProperties) HasShowToastOnError() bool`

HasShowToastOnError returns a boolean if a field has been set.

### GetSpec

`func (o *ActionQueryProperties) GetSpec() ActionQuerySpec`

GetSpec returns the Spec field if non-nil, zero value otherwise.

### GetSpecOk

`func (o *ActionQueryProperties) GetSpecOk() (*ActionQuerySpec, bool)`

GetSpecOk returns a tuple with the Spec field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSpec

`func (o *ActionQueryProperties) SetSpec(v ActionQuerySpec)`

SetSpec sets Spec field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


