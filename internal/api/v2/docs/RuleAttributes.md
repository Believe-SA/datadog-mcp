# RuleAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Category** | Pointer to **string** | The scorecard name to which this rule must belong. | [optional] 
**CreatedAt** | Pointer to **time.Time** | Creation time of the rule outcome. | [optional] 
**Custom** | Pointer to **bool** | Defines if the rule is a custom rule. | [optional] 
**Description** | Pointer to **string** | Explanation of the rule. | [optional] 
**Enabled** | Pointer to **bool** | If enabled, the rule is calculated as part of the score. | [optional] 
**Level** | Pointer to **int32** | The maturity level of the rule (1, 2, or 3). | [optional] 
**ModifiedAt** | Pointer to **time.Time** | Time of the last rule outcome modification. | [optional] 
**Name** | Pointer to **string** | Name of the rule. | [optional] 
**Owner** | Pointer to **string** | Owner of the rule. | [optional] 
**ScorecardName** | Pointer to **string** | The scorecard name to which this rule must belong. | [optional] 

## Methods

### NewRuleAttributes

`func NewRuleAttributes() *RuleAttributes`

NewRuleAttributes instantiates a new RuleAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRuleAttributesWithDefaults

`func NewRuleAttributesWithDefaults() *RuleAttributes`

NewRuleAttributesWithDefaults instantiates a new RuleAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCategory

`func (o *RuleAttributes) GetCategory() string`

GetCategory returns the Category field if non-nil, zero value otherwise.

### GetCategoryOk

`func (o *RuleAttributes) GetCategoryOk() (*string, bool)`

GetCategoryOk returns a tuple with the Category field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCategory

`func (o *RuleAttributes) SetCategory(v string)`

SetCategory sets Category field to given value.

### HasCategory

`func (o *RuleAttributes) HasCategory() bool`

HasCategory returns a boolean if a field has been set.

### GetCreatedAt

`func (o *RuleAttributes) GetCreatedAt() time.Time`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *RuleAttributes) GetCreatedAtOk() (*time.Time, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *RuleAttributes) SetCreatedAt(v time.Time)`

SetCreatedAt sets CreatedAt field to given value.

### HasCreatedAt

`func (o *RuleAttributes) HasCreatedAt() bool`

HasCreatedAt returns a boolean if a field has been set.

### GetCustom

`func (o *RuleAttributes) GetCustom() bool`

GetCustom returns the Custom field if non-nil, zero value otherwise.

### GetCustomOk

`func (o *RuleAttributes) GetCustomOk() (*bool, bool)`

GetCustomOk returns a tuple with the Custom field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustom

`func (o *RuleAttributes) SetCustom(v bool)`

SetCustom sets Custom field to given value.

### HasCustom

`func (o *RuleAttributes) HasCustom() bool`

HasCustom returns a boolean if a field has been set.

### GetDescription

`func (o *RuleAttributes) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *RuleAttributes) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *RuleAttributes) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *RuleAttributes) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetEnabled

`func (o *RuleAttributes) GetEnabled() bool`

GetEnabled returns the Enabled field if non-nil, zero value otherwise.

### GetEnabledOk

`func (o *RuleAttributes) GetEnabledOk() (*bool, bool)`

GetEnabledOk returns a tuple with the Enabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabled

`func (o *RuleAttributes) SetEnabled(v bool)`

SetEnabled sets Enabled field to given value.

### HasEnabled

`func (o *RuleAttributes) HasEnabled() bool`

HasEnabled returns a boolean if a field has been set.

### GetLevel

`func (o *RuleAttributes) GetLevel() int32`

GetLevel returns the Level field if non-nil, zero value otherwise.

### GetLevelOk

`func (o *RuleAttributes) GetLevelOk() (*int32, bool)`

GetLevelOk returns a tuple with the Level field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLevel

`func (o *RuleAttributes) SetLevel(v int32)`

SetLevel sets Level field to given value.

### HasLevel

`func (o *RuleAttributes) HasLevel() bool`

HasLevel returns a boolean if a field has been set.

### GetModifiedAt

`func (o *RuleAttributes) GetModifiedAt() time.Time`

GetModifiedAt returns the ModifiedAt field if non-nil, zero value otherwise.

### GetModifiedAtOk

`func (o *RuleAttributes) GetModifiedAtOk() (*time.Time, bool)`

GetModifiedAtOk returns a tuple with the ModifiedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModifiedAt

`func (o *RuleAttributes) SetModifiedAt(v time.Time)`

SetModifiedAt sets ModifiedAt field to given value.

### HasModifiedAt

`func (o *RuleAttributes) HasModifiedAt() bool`

HasModifiedAt returns a boolean if a field has been set.

### GetName

`func (o *RuleAttributes) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *RuleAttributes) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *RuleAttributes) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *RuleAttributes) HasName() bool`

HasName returns a boolean if a field has been set.

### GetOwner

`func (o *RuleAttributes) GetOwner() string`

GetOwner returns the Owner field if non-nil, zero value otherwise.

### GetOwnerOk

`func (o *RuleAttributes) GetOwnerOk() (*string, bool)`

GetOwnerOk returns a tuple with the Owner field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOwner

`func (o *RuleAttributes) SetOwner(v string)`

SetOwner sets Owner field to given value.

### HasOwner

`func (o *RuleAttributes) HasOwner() bool`

HasOwner returns a boolean if a field has been set.

### GetScorecardName

`func (o *RuleAttributes) GetScorecardName() string`

GetScorecardName returns the ScorecardName field if non-nil, zero value otherwise.

### GetScorecardNameOk

`func (o *RuleAttributes) GetScorecardNameOk() (*string, bool)`

GetScorecardNameOk returns a tuple with the ScorecardName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScorecardName

`func (o *RuleAttributes) SetScorecardName(v string)`

SetScorecardName sets ScorecardName field to given value.

### HasScorecardName

`func (o *RuleAttributes) HasScorecardName() bool`

HasScorecardName returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


