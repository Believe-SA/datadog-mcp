# MonitorNotificationRuleResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | Pointer to [**MonitorNotificationRuleData**](MonitorNotificationRuleData.md) |  | [optional] 
**Included** | Pointer to [**[]User**](User.md) | Array of objects related to the monitor notification rule that the user requested. | [optional] 

## Methods

### NewMonitorNotificationRuleResponse

`func NewMonitorNotificationRuleResponse() *MonitorNotificationRuleResponse`

NewMonitorNotificationRuleResponse instantiates a new MonitorNotificationRuleResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMonitorNotificationRuleResponseWithDefaults

`func NewMonitorNotificationRuleResponseWithDefaults() *MonitorNotificationRuleResponse`

NewMonitorNotificationRuleResponseWithDefaults instantiates a new MonitorNotificationRuleResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *MonitorNotificationRuleResponse) GetData() MonitorNotificationRuleData`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *MonitorNotificationRuleResponse) GetDataOk() (*MonitorNotificationRuleData, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *MonitorNotificationRuleResponse) SetData(v MonitorNotificationRuleData)`

SetData sets Data field to given value.

### HasData

`func (o *MonitorNotificationRuleResponse) HasData() bool`

HasData returns a boolean if a field has been set.

### GetIncluded

`func (o *MonitorNotificationRuleResponse) GetIncluded() []User`

GetIncluded returns the Included field if non-nil, zero value otherwise.

### GetIncludedOk

`func (o *MonitorNotificationRuleResponse) GetIncludedOk() (*[]User, bool)`

GetIncludedOk returns a tuple with the Included field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIncluded

`func (o *MonitorNotificationRuleResponse) SetIncluded(v []User)`

SetIncluded sets Included field to given value.

### HasIncluded

`func (o *MonitorNotificationRuleResponse) HasIncluded() bool`

HasIncluded returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


