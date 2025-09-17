# MonitorNotificationRuleUpdateRequestData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | [**MonitorNotificationRuleAttributes**](MonitorNotificationRuleAttributes.md) |  | 
**Id** | **string** | The ID of the monitor notification rule. | 
**Type** | Pointer to [**MonitorNotificationRuleResourceType**](MonitorNotificationRuleResourceType.md) |  | [optional] [default to MONITOR_NOTIFICATION_RULE]

## Methods

### NewMonitorNotificationRuleUpdateRequestData

`func NewMonitorNotificationRuleUpdateRequestData(attributes MonitorNotificationRuleAttributes, id string, ) *MonitorNotificationRuleUpdateRequestData`

NewMonitorNotificationRuleUpdateRequestData instantiates a new MonitorNotificationRuleUpdateRequestData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMonitorNotificationRuleUpdateRequestDataWithDefaults

`func NewMonitorNotificationRuleUpdateRequestDataWithDefaults() *MonitorNotificationRuleUpdateRequestData`

NewMonitorNotificationRuleUpdateRequestDataWithDefaults instantiates a new MonitorNotificationRuleUpdateRequestData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *MonitorNotificationRuleUpdateRequestData) GetAttributes() MonitorNotificationRuleAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *MonitorNotificationRuleUpdateRequestData) GetAttributesOk() (*MonitorNotificationRuleAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *MonitorNotificationRuleUpdateRequestData) SetAttributes(v MonitorNotificationRuleAttributes)`

SetAttributes sets Attributes field to given value.


### GetId

`func (o *MonitorNotificationRuleUpdateRequestData) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *MonitorNotificationRuleUpdateRequestData) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *MonitorNotificationRuleUpdateRequestData) SetId(v string)`

SetId sets Id field to given value.


### GetType

`func (o *MonitorNotificationRuleUpdateRequestData) GetType() MonitorNotificationRuleResourceType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *MonitorNotificationRuleUpdateRequestData) GetTypeOk() (*MonitorNotificationRuleResourceType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *MonitorNotificationRuleUpdateRequestData) SetType(v MonitorNotificationRuleResourceType)`

SetType sets Type field to given value.

### HasType

`func (o *MonitorNotificationRuleUpdateRequestData) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


