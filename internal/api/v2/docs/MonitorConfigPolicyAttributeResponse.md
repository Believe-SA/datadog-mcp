# MonitorConfigPolicyAttributeResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Policy** | Pointer to [**MonitorConfigPolicyTagPolicy**](MonitorConfigPolicyTagPolicy.md) |  | [optional] 
**PolicyType** | Pointer to [**MonitorConfigPolicyType**](MonitorConfigPolicyType.md) |  | [optional] [default to TAG]

## Methods

### NewMonitorConfigPolicyAttributeResponse

`func NewMonitorConfigPolicyAttributeResponse() *MonitorConfigPolicyAttributeResponse`

NewMonitorConfigPolicyAttributeResponse instantiates a new MonitorConfigPolicyAttributeResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMonitorConfigPolicyAttributeResponseWithDefaults

`func NewMonitorConfigPolicyAttributeResponseWithDefaults() *MonitorConfigPolicyAttributeResponse`

NewMonitorConfigPolicyAttributeResponseWithDefaults instantiates a new MonitorConfigPolicyAttributeResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetPolicy

`func (o *MonitorConfigPolicyAttributeResponse) GetPolicy() MonitorConfigPolicyTagPolicy`

GetPolicy returns the Policy field if non-nil, zero value otherwise.

### GetPolicyOk

`func (o *MonitorConfigPolicyAttributeResponse) GetPolicyOk() (*MonitorConfigPolicyTagPolicy, bool)`

GetPolicyOk returns a tuple with the Policy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPolicy

`func (o *MonitorConfigPolicyAttributeResponse) SetPolicy(v MonitorConfigPolicyTagPolicy)`

SetPolicy sets Policy field to given value.

### HasPolicy

`func (o *MonitorConfigPolicyAttributeResponse) HasPolicy() bool`

HasPolicy returns a boolean if a field has been set.

### GetPolicyType

`func (o *MonitorConfigPolicyAttributeResponse) GetPolicyType() MonitorConfigPolicyType`

GetPolicyType returns the PolicyType field if non-nil, zero value otherwise.

### GetPolicyTypeOk

`func (o *MonitorConfigPolicyAttributeResponse) GetPolicyTypeOk() (*MonitorConfigPolicyType, bool)`

GetPolicyTypeOk returns a tuple with the PolicyType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPolicyType

`func (o *MonitorConfigPolicyAttributeResponse) SetPolicyType(v MonitorConfigPolicyType)`

SetPolicyType sets PolicyType field to given value.

### HasPolicyType

`func (o *MonitorConfigPolicyAttributeResponse) HasPolicyType() bool`

HasPolicyType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


