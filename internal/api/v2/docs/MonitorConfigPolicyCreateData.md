# MonitorConfigPolicyCreateData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | [**MonitorConfigPolicyAttributeCreateRequest**](MonitorConfigPolicyAttributeCreateRequest.md) |  | 
**Type** | [**MonitorConfigPolicyResourceType**](MonitorConfigPolicyResourceType.md) |  | [default to MONITOR_CONFIG_POLICY]

## Methods

### NewMonitorConfigPolicyCreateData

`func NewMonitorConfigPolicyCreateData(attributes MonitorConfigPolicyAttributeCreateRequest, type_ MonitorConfigPolicyResourceType, ) *MonitorConfigPolicyCreateData`

NewMonitorConfigPolicyCreateData instantiates a new MonitorConfigPolicyCreateData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMonitorConfigPolicyCreateDataWithDefaults

`func NewMonitorConfigPolicyCreateDataWithDefaults() *MonitorConfigPolicyCreateData`

NewMonitorConfigPolicyCreateDataWithDefaults instantiates a new MonitorConfigPolicyCreateData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *MonitorConfigPolicyCreateData) GetAttributes() MonitorConfigPolicyAttributeCreateRequest`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *MonitorConfigPolicyCreateData) GetAttributesOk() (*MonitorConfigPolicyAttributeCreateRequest, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *MonitorConfigPolicyCreateData) SetAttributes(v MonitorConfigPolicyAttributeCreateRequest)`

SetAttributes sets Attributes field to given value.


### GetType

`func (o *MonitorConfigPolicyCreateData) GetType() MonitorConfigPolicyResourceType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *MonitorConfigPolicyCreateData) GetTypeOk() (*MonitorConfigPolicyResourceType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *MonitorConfigPolicyCreateData) SetType(v MonitorConfigPolicyResourceType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


