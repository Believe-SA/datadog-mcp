# MonitorConfigPolicyEditData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | [**MonitorConfigPolicyAttributeEditRequest**](MonitorConfigPolicyAttributeEditRequest.md) |  | 
**Id** | **string** | ID of this monitor configuration policy. | 
**Type** | [**MonitorConfigPolicyResourceType**](MonitorConfigPolicyResourceType.md) |  | [default to MONITOR_CONFIG_POLICY]

## Methods

### NewMonitorConfigPolicyEditData

`func NewMonitorConfigPolicyEditData(attributes MonitorConfigPolicyAttributeEditRequest, id string, type_ MonitorConfigPolicyResourceType, ) *MonitorConfigPolicyEditData`

NewMonitorConfigPolicyEditData instantiates a new MonitorConfigPolicyEditData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMonitorConfigPolicyEditDataWithDefaults

`func NewMonitorConfigPolicyEditDataWithDefaults() *MonitorConfigPolicyEditData`

NewMonitorConfigPolicyEditDataWithDefaults instantiates a new MonitorConfigPolicyEditData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *MonitorConfigPolicyEditData) GetAttributes() MonitorConfigPolicyAttributeEditRequest`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *MonitorConfigPolicyEditData) GetAttributesOk() (*MonitorConfigPolicyAttributeEditRequest, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *MonitorConfigPolicyEditData) SetAttributes(v MonitorConfigPolicyAttributeEditRequest)`

SetAttributes sets Attributes field to given value.


### GetId

`func (o *MonitorConfigPolicyEditData) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *MonitorConfigPolicyEditData) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *MonitorConfigPolicyEditData) SetId(v string)`

SetId sets Id field to given value.


### GetType

`func (o *MonitorConfigPolicyEditData) GetType() MonitorConfigPolicyResourceType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *MonitorConfigPolicyEditData) GetTypeOk() (*MonitorConfigPolicyResourceType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *MonitorConfigPolicyEditData) SetType(v MonitorConfigPolicyResourceType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


