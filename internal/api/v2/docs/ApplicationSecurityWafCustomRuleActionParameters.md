# ApplicationSecurityWafCustomRuleActionParameters

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Location** | Pointer to **string** | The location to redirect to when the WAF custom rule triggers. | [optional] 
**StatusCode** | Pointer to **int64** | The status code to return when the WAF custom rule triggers. | [optional] [default to 403]

## Methods

### NewApplicationSecurityWafCustomRuleActionParameters

`func NewApplicationSecurityWafCustomRuleActionParameters() *ApplicationSecurityWafCustomRuleActionParameters`

NewApplicationSecurityWafCustomRuleActionParameters instantiates a new ApplicationSecurityWafCustomRuleActionParameters object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApplicationSecurityWafCustomRuleActionParametersWithDefaults

`func NewApplicationSecurityWafCustomRuleActionParametersWithDefaults() *ApplicationSecurityWafCustomRuleActionParameters`

NewApplicationSecurityWafCustomRuleActionParametersWithDefaults instantiates a new ApplicationSecurityWafCustomRuleActionParameters object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetLocation

`func (o *ApplicationSecurityWafCustomRuleActionParameters) GetLocation() string`

GetLocation returns the Location field if non-nil, zero value otherwise.

### GetLocationOk

`func (o *ApplicationSecurityWafCustomRuleActionParameters) GetLocationOk() (*string, bool)`

GetLocationOk returns a tuple with the Location field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLocation

`func (o *ApplicationSecurityWafCustomRuleActionParameters) SetLocation(v string)`

SetLocation sets Location field to given value.

### HasLocation

`func (o *ApplicationSecurityWafCustomRuleActionParameters) HasLocation() bool`

HasLocation returns a boolean if a field has been set.

### GetStatusCode

`func (o *ApplicationSecurityWafCustomRuleActionParameters) GetStatusCode() int64`

GetStatusCode returns the StatusCode field if non-nil, zero value otherwise.

### GetStatusCodeOk

`func (o *ApplicationSecurityWafCustomRuleActionParameters) GetStatusCodeOk() (*int64, bool)`

GetStatusCodeOk returns a tuple with the StatusCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatusCode

`func (o *ApplicationSecurityWafCustomRuleActionParameters) SetStatusCode(v int64)`

SetStatusCode sets StatusCode field to given value.

### HasStatusCode

`func (o *ApplicationSecurityWafCustomRuleActionParameters) HasStatusCode() bool`

HasStatusCode returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


