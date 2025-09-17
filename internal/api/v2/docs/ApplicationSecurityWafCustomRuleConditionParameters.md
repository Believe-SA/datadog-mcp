# ApplicationSecurityWafCustomRuleConditionParameters

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | Pointer to **string** | Identifier of a list of data from the denylist. Can only be used as substitution from the list parameter. | [optional] 
**Inputs** | [**[]ApplicationSecurityWafCustomRuleConditionInput**](ApplicationSecurityWafCustomRuleConditionInput.md) | List of inputs on which at least one should match with the given operator. | 
**List** | Pointer to **[]string** | List of value to use with the condition. Only used with the phrase_match, !phrase_match, exact_match and !exact_match operator. | [optional] 
**Options** | Pointer to [**ApplicationSecurityWafCustomRuleConditionOptions**](ApplicationSecurityWafCustomRuleConditionOptions.md) |  | [optional] 
**Regex** | Pointer to **string** | Regex to use with the condition. Only used with match_regex and !match_regex operator. | [optional] 
**Value** | Pointer to **string** | Store the captured value in the specified tag name. Only used with the capture_data operator. | [optional] 

## Methods

### NewApplicationSecurityWafCustomRuleConditionParameters

`func NewApplicationSecurityWafCustomRuleConditionParameters(inputs []ApplicationSecurityWafCustomRuleConditionInput, ) *ApplicationSecurityWafCustomRuleConditionParameters`

NewApplicationSecurityWafCustomRuleConditionParameters instantiates a new ApplicationSecurityWafCustomRuleConditionParameters object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApplicationSecurityWafCustomRuleConditionParametersWithDefaults

`func NewApplicationSecurityWafCustomRuleConditionParametersWithDefaults() *ApplicationSecurityWafCustomRuleConditionParameters`

NewApplicationSecurityWafCustomRuleConditionParametersWithDefaults instantiates a new ApplicationSecurityWafCustomRuleConditionParameters object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *ApplicationSecurityWafCustomRuleConditionParameters) GetData() string`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *ApplicationSecurityWafCustomRuleConditionParameters) GetDataOk() (*string, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *ApplicationSecurityWafCustomRuleConditionParameters) SetData(v string)`

SetData sets Data field to given value.

### HasData

`func (o *ApplicationSecurityWafCustomRuleConditionParameters) HasData() bool`

HasData returns a boolean if a field has been set.

### GetInputs

`func (o *ApplicationSecurityWafCustomRuleConditionParameters) GetInputs() []ApplicationSecurityWafCustomRuleConditionInput`

GetInputs returns the Inputs field if non-nil, zero value otherwise.

### GetInputsOk

`func (o *ApplicationSecurityWafCustomRuleConditionParameters) GetInputsOk() (*[]ApplicationSecurityWafCustomRuleConditionInput, bool)`

GetInputsOk returns a tuple with the Inputs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInputs

`func (o *ApplicationSecurityWafCustomRuleConditionParameters) SetInputs(v []ApplicationSecurityWafCustomRuleConditionInput)`

SetInputs sets Inputs field to given value.


### GetList

`func (o *ApplicationSecurityWafCustomRuleConditionParameters) GetList() []string`

GetList returns the List field if non-nil, zero value otherwise.

### GetListOk

`func (o *ApplicationSecurityWafCustomRuleConditionParameters) GetListOk() (*[]string, bool)`

GetListOk returns a tuple with the List field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetList

`func (o *ApplicationSecurityWafCustomRuleConditionParameters) SetList(v []string)`

SetList sets List field to given value.

### HasList

`func (o *ApplicationSecurityWafCustomRuleConditionParameters) HasList() bool`

HasList returns a boolean if a field has been set.

### GetOptions

`func (o *ApplicationSecurityWafCustomRuleConditionParameters) GetOptions() ApplicationSecurityWafCustomRuleConditionOptions`

GetOptions returns the Options field if non-nil, zero value otherwise.

### GetOptionsOk

`func (o *ApplicationSecurityWafCustomRuleConditionParameters) GetOptionsOk() (*ApplicationSecurityWafCustomRuleConditionOptions, bool)`

GetOptionsOk returns a tuple with the Options field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOptions

`func (o *ApplicationSecurityWafCustomRuleConditionParameters) SetOptions(v ApplicationSecurityWafCustomRuleConditionOptions)`

SetOptions sets Options field to given value.

### HasOptions

`func (o *ApplicationSecurityWafCustomRuleConditionParameters) HasOptions() bool`

HasOptions returns a boolean if a field has been set.

### GetRegex

`func (o *ApplicationSecurityWafCustomRuleConditionParameters) GetRegex() string`

GetRegex returns the Regex field if non-nil, zero value otherwise.

### GetRegexOk

`func (o *ApplicationSecurityWafCustomRuleConditionParameters) GetRegexOk() (*string, bool)`

GetRegexOk returns a tuple with the Regex field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRegex

`func (o *ApplicationSecurityWafCustomRuleConditionParameters) SetRegex(v string)`

SetRegex sets Regex field to given value.

### HasRegex

`func (o *ApplicationSecurityWafCustomRuleConditionParameters) HasRegex() bool`

HasRegex returns a boolean if a field has been set.

### GetValue

`func (o *ApplicationSecurityWafCustomRuleConditionParameters) GetValue() string`

GetValue returns the Value field if non-nil, zero value otherwise.

### GetValueOk

`func (o *ApplicationSecurityWafCustomRuleConditionParameters) GetValueOk() (*string, bool)`

GetValueOk returns a tuple with the Value field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValue

`func (o *ApplicationSecurityWafCustomRuleConditionParameters) SetValue(v string)`

SetValue sets Value field to given value.

### HasValue

`func (o *ApplicationSecurityWafCustomRuleConditionParameters) HasValue() bool`

HasValue returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


