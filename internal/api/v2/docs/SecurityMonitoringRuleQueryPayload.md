# SecurityMonitoringRuleQueryPayload

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ExpectedResult** | Pointer to **bool** | Expected result of the test. | [optional] 
**Index** | Pointer to **int64** | Index of the query under test. | [optional] 
**Payload** | Pointer to [**SecurityMonitoringRuleQueryPayloadData**](SecurityMonitoringRuleQueryPayloadData.md) |  | [optional] 

## Methods

### NewSecurityMonitoringRuleQueryPayload

`func NewSecurityMonitoringRuleQueryPayload() *SecurityMonitoringRuleQueryPayload`

NewSecurityMonitoringRuleQueryPayload instantiates a new SecurityMonitoringRuleQueryPayload object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSecurityMonitoringRuleQueryPayloadWithDefaults

`func NewSecurityMonitoringRuleQueryPayloadWithDefaults() *SecurityMonitoringRuleQueryPayload`

NewSecurityMonitoringRuleQueryPayloadWithDefaults instantiates a new SecurityMonitoringRuleQueryPayload object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetExpectedResult

`func (o *SecurityMonitoringRuleQueryPayload) GetExpectedResult() bool`

GetExpectedResult returns the ExpectedResult field if non-nil, zero value otherwise.

### GetExpectedResultOk

`func (o *SecurityMonitoringRuleQueryPayload) GetExpectedResultOk() (*bool, bool)`

GetExpectedResultOk returns a tuple with the ExpectedResult field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpectedResult

`func (o *SecurityMonitoringRuleQueryPayload) SetExpectedResult(v bool)`

SetExpectedResult sets ExpectedResult field to given value.

### HasExpectedResult

`func (o *SecurityMonitoringRuleQueryPayload) HasExpectedResult() bool`

HasExpectedResult returns a boolean if a field has been set.

### GetIndex

`func (o *SecurityMonitoringRuleQueryPayload) GetIndex() int64`

GetIndex returns the Index field if non-nil, zero value otherwise.

### GetIndexOk

`func (o *SecurityMonitoringRuleQueryPayload) GetIndexOk() (*int64, bool)`

GetIndexOk returns a tuple with the Index field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIndex

`func (o *SecurityMonitoringRuleQueryPayload) SetIndex(v int64)`

SetIndex sets Index field to given value.

### HasIndex

`func (o *SecurityMonitoringRuleQueryPayload) HasIndex() bool`

HasIndex returns a boolean if a field has been set.

### GetPayload

`func (o *SecurityMonitoringRuleQueryPayload) GetPayload() SecurityMonitoringRuleQueryPayloadData`

GetPayload returns the Payload field if non-nil, zero value otherwise.

### GetPayloadOk

`func (o *SecurityMonitoringRuleQueryPayload) GetPayloadOk() (*SecurityMonitoringRuleQueryPayloadData, bool)`

GetPayloadOk returns a tuple with the Payload field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPayload

`func (o *SecurityMonitoringRuleQueryPayload) SetPayload(v SecurityMonitoringRuleQueryPayloadData)`

SetPayload sets Payload field to given value.

### HasPayload

`func (o *SecurityMonitoringRuleQueryPayload) HasPayload() bool`

HasPayload returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


