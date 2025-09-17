# MonitorNotificationRuleListResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | Pointer to [**[]MonitorNotificationRuleData**](MonitorNotificationRuleData.md) | A list of monitor notification rules. | [optional] 
**Included** | Pointer to [**[]User**](User.md) | Array of objects related to the monitor notification rules. | [optional] 

## Methods

### NewMonitorNotificationRuleListResponse

`func NewMonitorNotificationRuleListResponse() *MonitorNotificationRuleListResponse`

NewMonitorNotificationRuleListResponse instantiates a new MonitorNotificationRuleListResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMonitorNotificationRuleListResponseWithDefaults

`func NewMonitorNotificationRuleListResponseWithDefaults() *MonitorNotificationRuleListResponse`

NewMonitorNotificationRuleListResponseWithDefaults instantiates a new MonitorNotificationRuleListResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *MonitorNotificationRuleListResponse) GetData() []MonitorNotificationRuleData`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *MonitorNotificationRuleListResponse) GetDataOk() (*[]MonitorNotificationRuleData, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *MonitorNotificationRuleListResponse) SetData(v []MonitorNotificationRuleData)`

SetData sets Data field to given value.

### HasData

`func (o *MonitorNotificationRuleListResponse) HasData() bool`

HasData returns a boolean if a field has been set.

### GetIncluded

`func (o *MonitorNotificationRuleListResponse) GetIncluded() []User`

GetIncluded returns the Included field if non-nil, zero value otherwise.

### GetIncludedOk

`func (o *MonitorNotificationRuleListResponse) GetIncludedOk() (*[]User, bool)`

GetIncludedOk returns a tuple with the Included field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIncluded

`func (o *MonitorNotificationRuleListResponse) SetIncluded(v []User)`

SetIncluded sets Included field to given value.

### HasIncluded

`func (o *MonitorNotificationRuleListResponse) HasIncluded() bool`

HasIncluded returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


