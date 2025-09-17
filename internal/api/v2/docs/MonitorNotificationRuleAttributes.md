# MonitorNotificationRuleAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Filter** | Pointer to [**MonitorNotificationRuleFilterTags**](MonitorNotificationRuleFilterTags.md) |  | [optional] 
**Name** | **string** | The name of the monitor notification rule. | 
**Recipients** | **[]string** | A list of recipients to notify. Uses the same format as the monitor &#x60;message&#x60; field. Must not start with an &#39;@&#39;. | 

## Methods

### NewMonitorNotificationRuleAttributes

`func NewMonitorNotificationRuleAttributes(name string, recipients []string, ) *MonitorNotificationRuleAttributes`

NewMonitorNotificationRuleAttributes instantiates a new MonitorNotificationRuleAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMonitorNotificationRuleAttributesWithDefaults

`func NewMonitorNotificationRuleAttributesWithDefaults() *MonitorNotificationRuleAttributes`

NewMonitorNotificationRuleAttributesWithDefaults instantiates a new MonitorNotificationRuleAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetFilter

`func (o *MonitorNotificationRuleAttributes) GetFilter() MonitorNotificationRuleFilterTags`

GetFilter returns the Filter field if non-nil, zero value otherwise.

### GetFilterOk

`func (o *MonitorNotificationRuleAttributes) GetFilterOk() (*MonitorNotificationRuleFilterTags, bool)`

GetFilterOk returns a tuple with the Filter field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilter

`func (o *MonitorNotificationRuleAttributes) SetFilter(v MonitorNotificationRuleFilterTags)`

SetFilter sets Filter field to given value.

### HasFilter

`func (o *MonitorNotificationRuleAttributes) HasFilter() bool`

HasFilter returns a boolean if a field has been set.

### GetName

`func (o *MonitorNotificationRuleAttributes) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *MonitorNotificationRuleAttributes) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *MonitorNotificationRuleAttributes) SetName(v string)`

SetName sets Name field to given value.


### GetRecipients

`func (o *MonitorNotificationRuleAttributes) GetRecipients() []string`

GetRecipients returns the Recipients field if non-nil, zero value otherwise.

### GetRecipientsOk

`func (o *MonitorNotificationRuleAttributes) GetRecipientsOk() (*[]string, bool)`

GetRecipientsOk returns a tuple with the Recipients field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRecipients

`func (o *MonitorNotificationRuleAttributes) SetRecipients(v []string)`

SetRecipients sets Recipients field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


