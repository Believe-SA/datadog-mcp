# SecurityMonitoringRuleTestRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Rule** | Pointer to [**SecurityMonitoringStandardRuleTestPayload**](SecurityMonitoringStandardRuleTestPayload.md) |  | [optional] 
**RuleQueryPayloads** | Pointer to [**[]SecurityMonitoringRuleQueryPayload**](SecurityMonitoringRuleQueryPayload.md) | Data payloads used to test rules query with the expected result. | [optional] 

## Methods

### NewSecurityMonitoringRuleTestRequest

`func NewSecurityMonitoringRuleTestRequest() *SecurityMonitoringRuleTestRequest`

NewSecurityMonitoringRuleTestRequest instantiates a new SecurityMonitoringRuleTestRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSecurityMonitoringRuleTestRequestWithDefaults

`func NewSecurityMonitoringRuleTestRequestWithDefaults() *SecurityMonitoringRuleTestRequest`

NewSecurityMonitoringRuleTestRequestWithDefaults instantiates a new SecurityMonitoringRuleTestRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetRule

`func (o *SecurityMonitoringRuleTestRequest) GetRule() SecurityMonitoringStandardRuleTestPayload`

GetRule returns the Rule field if non-nil, zero value otherwise.

### GetRuleOk

`func (o *SecurityMonitoringRuleTestRequest) GetRuleOk() (*SecurityMonitoringStandardRuleTestPayload, bool)`

GetRuleOk returns a tuple with the Rule field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRule

`func (o *SecurityMonitoringRuleTestRequest) SetRule(v SecurityMonitoringStandardRuleTestPayload)`

SetRule sets Rule field to given value.

### HasRule

`func (o *SecurityMonitoringRuleTestRequest) HasRule() bool`

HasRule returns a boolean if a field has been set.

### GetRuleQueryPayloads

`func (o *SecurityMonitoringRuleTestRequest) GetRuleQueryPayloads() []SecurityMonitoringRuleQueryPayload`

GetRuleQueryPayloads returns the RuleQueryPayloads field if non-nil, zero value otherwise.

### GetRuleQueryPayloadsOk

`func (o *SecurityMonitoringRuleTestRequest) GetRuleQueryPayloadsOk() (*[]SecurityMonitoringRuleQueryPayload, bool)`

GetRuleQueryPayloadsOk returns a tuple with the RuleQueryPayloads field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRuleQueryPayloads

`func (o *SecurityMonitoringRuleTestRequest) SetRuleQueryPayloads(v []SecurityMonitoringRuleQueryPayload)`

SetRuleQueryPayloads sets RuleQueryPayloads field to given value.

### HasRuleQueryPayloads

`func (o *SecurityMonitoringRuleTestRequest) HasRuleQueryPayloads() bool`

HasRuleQueryPayloads returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


