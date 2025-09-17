# MonitorConfigPolicyAttributeEditRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Policy** | [**MonitorConfigPolicyTagPolicy**](MonitorConfigPolicyTagPolicy.md) |  | 
**PolicyType** | [**MonitorConfigPolicyType**](MonitorConfigPolicyType.md) |  | [default to TAG]

## Methods

### NewMonitorConfigPolicyAttributeEditRequest

`func NewMonitorConfigPolicyAttributeEditRequest(policy MonitorConfigPolicyTagPolicy, policyType MonitorConfigPolicyType, ) *MonitorConfigPolicyAttributeEditRequest`

NewMonitorConfigPolicyAttributeEditRequest instantiates a new MonitorConfigPolicyAttributeEditRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMonitorConfigPolicyAttributeEditRequestWithDefaults

`func NewMonitorConfigPolicyAttributeEditRequestWithDefaults() *MonitorConfigPolicyAttributeEditRequest`

NewMonitorConfigPolicyAttributeEditRequestWithDefaults instantiates a new MonitorConfigPolicyAttributeEditRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetPolicy

`func (o *MonitorConfigPolicyAttributeEditRequest) GetPolicy() MonitorConfigPolicyTagPolicy`

GetPolicy returns the Policy field if non-nil, zero value otherwise.

### GetPolicyOk

`func (o *MonitorConfigPolicyAttributeEditRequest) GetPolicyOk() (*MonitorConfigPolicyTagPolicy, bool)`

GetPolicyOk returns a tuple with the Policy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPolicy

`func (o *MonitorConfigPolicyAttributeEditRequest) SetPolicy(v MonitorConfigPolicyTagPolicy)`

SetPolicy sets Policy field to given value.


### GetPolicyType

`func (o *MonitorConfigPolicyAttributeEditRequest) GetPolicyType() MonitorConfigPolicyType`

GetPolicyType returns the PolicyType field if non-nil, zero value otherwise.

### GetPolicyTypeOk

`func (o *MonitorConfigPolicyAttributeEditRequest) GetPolicyTypeOk() (*MonitorConfigPolicyType, bool)`

GetPolicyTypeOk returns a tuple with the PolicyType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPolicyType

`func (o *MonitorConfigPolicyAttributeEditRequest) SetPolicyType(v MonitorConfigPolicyType)`

SetPolicyType sets PolicyType field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


