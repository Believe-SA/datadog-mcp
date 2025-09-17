# MonitorNotificationRuleCreateRequestData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | [**MonitorNotificationRuleAttributes**](MonitorNotificationRuleAttributes.md) |  | 
**Type** | Pointer to [**MonitorNotificationRuleResourceType**](MonitorNotificationRuleResourceType.md) |  | [optional] [default to MONITOR_NOTIFICATION_RULE]

## Methods

### NewMonitorNotificationRuleCreateRequestData

`func NewMonitorNotificationRuleCreateRequestData(attributes MonitorNotificationRuleAttributes, ) *MonitorNotificationRuleCreateRequestData`

NewMonitorNotificationRuleCreateRequestData instantiates a new MonitorNotificationRuleCreateRequestData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMonitorNotificationRuleCreateRequestDataWithDefaults

`func NewMonitorNotificationRuleCreateRequestDataWithDefaults() *MonitorNotificationRuleCreateRequestData`

NewMonitorNotificationRuleCreateRequestDataWithDefaults instantiates a new MonitorNotificationRuleCreateRequestData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *MonitorNotificationRuleCreateRequestData) GetAttributes() MonitorNotificationRuleAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *MonitorNotificationRuleCreateRequestData) GetAttributesOk() (*MonitorNotificationRuleAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *MonitorNotificationRuleCreateRequestData) SetAttributes(v MonitorNotificationRuleAttributes)`

SetAttributes sets Attributes field to given value.


### GetType

`func (o *MonitorNotificationRuleCreateRequestData) GetType() MonitorNotificationRuleResourceType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *MonitorNotificationRuleCreateRequestData) GetTypeOk() (*MonitorNotificationRuleResourceType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *MonitorNotificationRuleCreateRequestData) SetType(v MonitorNotificationRuleResourceType)`

SetType sets Type field to given value.

### HasType

`func (o *MonitorNotificationRuleCreateRequestData) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


