# MonitorConfigPolicyResponseData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**MonitorConfigPolicyAttributeResponse**](MonitorConfigPolicyAttributeResponse.md) |  | [optional] 
**Id** | Pointer to **string** | ID of this monitor configuration policy. | [optional] 
**Type** | Pointer to [**MonitorConfigPolicyResourceType**](MonitorConfigPolicyResourceType.md) |  | [optional] [default to MONITOR_CONFIG_POLICY]

## Methods

### NewMonitorConfigPolicyResponseData

`func NewMonitorConfigPolicyResponseData() *MonitorConfigPolicyResponseData`

NewMonitorConfigPolicyResponseData instantiates a new MonitorConfigPolicyResponseData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMonitorConfigPolicyResponseDataWithDefaults

`func NewMonitorConfigPolicyResponseDataWithDefaults() *MonitorConfigPolicyResponseData`

NewMonitorConfigPolicyResponseDataWithDefaults instantiates a new MonitorConfigPolicyResponseData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *MonitorConfigPolicyResponseData) GetAttributes() MonitorConfigPolicyAttributeResponse`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *MonitorConfigPolicyResponseData) GetAttributesOk() (*MonitorConfigPolicyAttributeResponse, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *MonitorConfigPolicyResponseData) SetAttributes(v MonitorConfigPolicyAttributeResponse)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *MonitorConfigPolicyResponseData) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *MonitorConfigPolicyResponseData) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *MonitorConfigPolicyResponseData) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *MonitorConfigPolicyResponseData) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *MonitorConfigPolicyResponseData) HasId() bool`

HasId returns a boolean if a field has been set.

### GetType

`func (o *MonitorConfigPolicyResponseData) GetType() MonitorConfigPolicyResourceType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *MonitorConfigPolicyResponseData) GetTypeOk() (*MonitorConfigPolicyResourceType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *MonitorConfigPolicyResponseData) SetType(v MonitorConfigPolicyResourceType)`

SetType sets Type field to given value.

### HasType

`func (o *MonitorConfigPolicyResponseData) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


