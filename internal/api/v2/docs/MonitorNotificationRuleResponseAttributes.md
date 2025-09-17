# MonitorNotificationRuleResponseAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Created** | Pointer to **time.Time** | Creation time of the monitor notification rule. | [optional] 
**Filter** | Pointer to [**MonitorNotificationRuleFilterTags**](MonitorNotificationRuleFilterTags.md) |  | [optional] 
**Modified** | Pointer to **time.Time** | Time the monitor notification rule was last modified. | [optional] 
**Name** | Pointer to **string** | The name of the monitor notification rule. | [optional] 
**Recipients** | Pointer to **[]string** | A list of recipients to notify. Uses the same format as the monitor &#x60;message&#x60; field. Must not start with an &#39;@&#39;. | [optional] 

## Methods

### NewMonitorNotificationRuleResponseAttributes

`func NewMonitorNotificationRuleResponseAttributes() *MonitorNotificationRuleResponseAttributes`

NewMonitorNotificationRuleResponseAttributes instantiates a new MonitorNotificationRuleResponseAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMonitorNotificationRuleResponseAttributesWithDefaults

`func NewMonitorNotificationRuleResponseAttributesWithDefaults() *MonitorNotificationRuleResponseAttributes`

NewMonitorNotificationRuleResponseAttributesWithDefaults instantiates a new MonitorNotificationRuleResponseAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCreated

`func (o *MonitorNotificationRuleResponseAttributes) GetCreated() time.Time`

GetCreated returns the Created field if non-nil, zero value otherwise.

### GetCreatedOk

`func (o *MonitorNotificationRuleResponseAttributes) GetCreatedOk() (*time.Time, bool)`

GetCreatedOk returns a tuple with the Created field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreated

`func (o *MonitorNotificationRuleResponseAttributes) SetCreated(v time.Time)`

SetCreated sets Created field to given value.

### HasCreated

`func (o *MonitorNotificationRuleResponseAttributes) HasCreated() bool`

HasCreated returns a boolean if a field has been set.

### GetFilter

`func (o *MonitorNotificationRuleResponseAttributes) GetFilter() MonitorNotificationRuleFilterTags`

GetFilter returns the Filter field if non-nil, zero value otherwise.

### GetFilterOk

`func (o *MonitorNotificationRuleResponseAttributes) GetFilterOk() (*MonitorNotificationRuleFilterTags, bool)`

GetFilterOk returns a tuple with the Filter field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilter

`func (o *MonitorNotificationRuleResponseAttributes) SetFilter(v MonitorNotificationRuleFilterTags)`

SetFilter sets Filter field to given value.

### HasFilter

`func (o *MonitorNotificationRuleResponseAttributes) HasFilter() bool`

HasFilter returns a boolean if a field has been set.

### GetModified

`func (o *MonitorNotificationRuleResponseAttributes) GetModified() time.Time`

GetModified returns the Modified field if non-nil, zero value otherwise.

### GetModifiedOk

`func (o *MonitorNotificationRuleResponseAttributes) GetModifiedOk() (*time.Time, bool)`

GetModifiedOk returns a tuple with the Modified field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModified

`func (o *MonitorNotificationRuleResponseAttributes) SetModified(v time.Time)`

SetModified sets Modified field to given value.

### HasModified

`func (o *MonitorNotificationRuleResponseAttributes) HasModified() bool`

HasModified returns a boolean if a field has been set.

### GetName

`func (o *MonitorNotificationRuleResponseAttributes) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *MonitorNotificationRuleResponseAttributes) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *MonitorNotificationRuleResponseAttributes) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *MonitorNotificationRuleResponseAttributes) HasName() bool`

HasName returns a boolean if a field has been set.

### GetRecipients

`func (o *MonitorNotificationRuleResponseAttributes) GetRecipients() []string`

GetRecipients returns the Recipients field if non-nil, zero value otherwise.

### GetRecipientsOk

`func (o *MonitorNotificationRuleResponseAttributes) GetRecipientsOk() (*[]string, bool)`

GetRecipientsOk returns a tuple with the Recipients field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRecipients

`func (o *MonitorNotificationRuleResponseAttributes) SetRecipients(v []string)`

SetRecipients sets Recipients field to given value.

### HasRecipients

`func (o *MonitorNotificationRuleResponseAttributes) HasRecipients() bool`

HasRecipients returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


