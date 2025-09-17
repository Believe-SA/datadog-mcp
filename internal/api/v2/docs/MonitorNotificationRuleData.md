# MonitorNotificationRuleData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**MonitorNotificationRuleResponseAttributes**](MonitorNotificationRuleResponseAttributes.md) |  | [optional] 
**Id** | Pointer to **string** | The ID of the monitor notification rule. | [optional] 
**Relationships** | Pointer to [**MonitorNotificationRuleRelationships**](MonitorNotificationRuleRelationships.md) |  | [optional] 
**Type** | Pointer to [**MonitorNotificationRuleResourceType**](MonitorNotificationRuleResourceType.md) |  | [optional] [default to MONITOR_NOTIFICATION_RULE]

## Methods

### NewMonitorNotificationRuleData

`func NewMonitorNotificationRuleData() *MonitorNotificationRuleData`

NewMonitorNotificationRuleData instantiates a new MonitorNotificationRuleData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMonitorNotificationRuleDataWithDefaults

`func NewMonitorNotificationRuleDataWithDefaults() *MonitorNotificationRuleData`

NewMonitorNotificationRuleDataWithDefaults instantiates a new MonitorNotificationRuleData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *MonitorNotificationRuleData) GetAttributes() MonitorNotificationRuleResponseAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *MonitorNotificationRuleData) GetAttributesOk() (*MonitorNotificationRuleResponseAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *MonitorNotificationRuleData) SetAttributes(v MonitorNotificationRuleResponseAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *MonitorNotificationRuleData) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *MonitorNotificationRuleData) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *MonitorNotificationRuleData) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *MonitorNotificationRuleData) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *MonitorNotificationRuleData) HasId() bool`

HasId returns a boolean if a field has been set.

### GetRelationships

`func (o *MonitorNotificationRuleData) GetRelationships() MonitorNotificationRuleRelationships`

GetRelationships returns the Relationships field if non-nil, zero value otherwise.

### GetRelationshipsOk

`func (o *MonitorNotificationRuleData) GetRelationshipsOk() (*MonitorNotificationRuleRelationships, bool)`

GetRelationshipsOk returns a tuple with the Relationships field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRelationships

`func (o *MonitorNotificationRuleData) SetRelationships(v MonitorNotificationRuleRelationships)`

SetRelationships sets Relationships field to given value.

### HasRelationships

`func (o *MonitorNotificationRuleData) HasRelationships() bool`

HasRelationships returns a boolean if a field has been set.

### GetType

`func (o *MonitorNotificationRuleData) GetType() MonitorNotificationRuleResourceType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *MonitorNotificationRuleData) GetTypeOk() (*MonitorNotificationRuleResourceType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *MonitorNotificationRuleData) SetType(v MonitorNotificationRuleResourceType)`

SetType sets Type field to given value.

### HasType

`func (o *MonitorNotificationRuleData) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


