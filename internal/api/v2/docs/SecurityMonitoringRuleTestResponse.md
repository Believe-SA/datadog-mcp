# SecurityMonitoringRuleTestResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Results** | Pointer to **[]bool** | Assert results are returned in the same order as the rule query payloads. For each payload, it returns True if the result matched the expected result, False otherwise. | [optional] 

## Methods

### NewSecurityMonitoringRuleTestResponse

`func NewSecurityMonitoringRuleTestResponse() *SecurityMonitoringRuleTestResponse`

NewSecurityMonitoringRuleTestResponse instantiates a new SecurityMonitoringRuleTestResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSecurityMonitoringRuleTestResponseWithDefaults

`func NewSecurityMonitoringRuleTestResponseWithDefaults() *SecurityMonitoringRuleTestResponse`

NewSecurityMonitoringRuleTestResponseWithDefaults instantiates a new SecurityMonitoringRuleTestResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetResults

`func (o *SecurityMonitoringRuleTestResponse) GetResults() []bool`

GetResults returns the Results field if non-nil, zero value otherwise.

### GetResultsOk

`func (o *SecurityMonitoringRuleTestResponse) GetResultsOk() (*[]bool, bool)`

GetResultsOk returns a tuple with the Results field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResults

`func (o *SecurityMonitoringRuleTestResponse) SetResults(v []bool)`

SetResults sets Results field to given value.

### HasResults

`func (o *SecurityMonitoringRuleTestResponse) HasResults() bool`

HasResults returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


