# SecurityMonitoringRuleCaseActionOptions

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Duration** | Pointer to **int64** | Duration of the action in seconds. 0 indicates no expiration. | [optional] 
**FlaggedIPType** | Pointer to [**SecurityMonitoringRuleCaseActionOptionsFlaggedIPType**](SecurityMonitoringRuleCaseActionOptionsFlaggedIPType.md) |  | [optional] 
**UserBehaviorName** | Pointer to **string** | Used with the case action of type &#39;user_behavior&#39;. The value specified in this field is applied as a risk tag to all users affected by the rule. | [optional] 

## Methods

### NewSecurityMonitoringRuleCaseActionOptions

`func NewSecurityMonitoringRuleCaseActionOptions() *SecurityMonitoringRuleCaseActionOptions`

NewSecurityMonitoringRuleCaseActionOptions instantiates a new SecurityMonitoringRuleCaseActionOptions object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSecurityMonitoringRuleCaseActionOptionsWithDefaults

`func NewSecurityMonitoringRuleCaseActionOptionsWithDefaults() *SecurityMonitoringRuleCaseActionOptions`

NewSecurityMonitoringRuleCaseActionOptionsWithDefaults instantiates a new SecurityMonitoringRuleCaseActionOptions object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDuration

`func (o *SecurityMonitoringRuleCaseActionOptions) GetDuration() int64`

GetDuration returns the Duration field if non-nil, zero value otherwise.

### GetDurationOk

`func (o *SecurityMonitoringRuleCaseActionOptions) GetDurationOk() (*int64, bool)`

GetDurationOk returns a tuple with the Duration field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDuration

`func (o *SecurityMonitoringRuleCaseActionOptions) SetDuration(v int64)`

SetDuration sets Duration field to given value.

### HasDuration

`func (o *SecurityMonitoringRuleCaseActionOptions) HasDuration() bool`

HasDuration returns a boolean if a field has been set.

### GetFlaggedIPType

`func (o *SecurityMonitoringRuleCaseActionOptions) GetFlaggedIPType() SecurityMonitoringRuleCaseActionOptionsFlaggedIPType`

GetFlaggedIPType returns the FlaggedIPType field if non-nil, zero value otherwise.

### GetFlaggedIPTypeOk

`func (o *SecurityMonitoringRuleCaseActionOptions) GetFlaggedIPTypeOk() (*SecurityMonitoringRuleCaseActionOptionsFlaggedIPType, bool)`

GetFlaggedIPTypeOk returns a tuple with the FlaggedIPType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFlaggedIPType

`func (o *SecurityMonitoringRuleCaseActionOptions) SetFlaggedIPType(v SecurityMonitoringRuleCaseActionOptionsFlaggedIPType)`

SetFlaggedIPType sets FlaggedIPType field to given value.

### HasFlaggedIPType

`func (o *SecurityMonitoringRuleCaseActionOptions) HasFlaggedIPType() bool`

HasFlaggedIPType returns a boolean if a field has been set.

### GetUserBehaviorName

`func (o *SecurityMonitoringRuleCaseActionOptions) GetUserBehaviorName() string`

GetUserBehaviorName returns the UserBehaviorName field if non-nil, zero value otherwise.

### GetUserBehaviorNameOk

`func (o *SecurityMonitoringRuleCaseActionOptions) GetUserBehaviorNameOk() (*string, bool)`

GetUserBehaviorNameOk returns a tuple with the UserBehaviorName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUserBehaviorName

`func (o *SecurityMonitoringRuleCaseActionOptions) SetUserBehaviorName(v string)`

SetUserBehaviorName sets UserBehaviorName field to given value.

### HasUserBehaviorName

`func (o *SecurityMonitoringRuleCaseActionOptions) HasUserBehaviorName() bool`

HasUserBehaviorName returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


