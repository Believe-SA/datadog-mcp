# ConvertJobResultsToSignalsAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** | Request ID. | [optional] 
**JobResultIds** | **[]string** | Job result IDs. | 
**Notifications** | **[]string** | Notifications sent. | 
**SignalMessage** | **string** | Message of generated signals. | 
**SignalSeverity** | [**SecurityMonitoringRuleSeverity**](SecurityMonitoringRuleSeverity.md) |  | 

## Methods

### NewConvertJobResultsToSignalsAttributes

`func NewConvertJobResultsToSignalsAttributes(jobResultIds []string, notifications []string, signalMessage string, signalSeverity SecurityMonitoringRuleSeverity, ) *ConvertJobResultsToSignalsAttributes`

NewConvertJobResultsToSignalsAttributes instantiates a new ConvertJobResultsToSignalsAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewConvertJobResultsToSignalsAttributesWithDefaults

`func NewConvertJobResultsToSignalsAttributesWithDefaults() *ConvertJobResultsToSignalsAttributes`

NewConvertJobResultsToSignalsAttributesWithDefaults instantiates a new ConvertJobResultsToSignalsAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *ConvertJobResultsToSignalsAttributes) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ConvertJobResultsToSignalsAttributes) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ConvertJobResultsToSignalsAttributes) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *ConvertJobResultsToSignalsAttributes) HasId() bool`

HasId returns a boolean if a field has been set.

### GetJobResultIds

`func (o *ConvertJobResultsToSignalsAttributes) GetJobResultIds() []string`

GetJobResultIds returns the JobResultIds field if non-nil, zero value otherwise.

### GetJobResultIdsOk

`func (o *ConvertJobResultsToSignalsAttributes) GetJobResultIdsOk() (*[]string, bool)`

GetJobResultIdsOk returns a tuple with the JobResultIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetJobResultIds

`func (o *ConvertJobResultsToSignalsAttributes) SetJobResultIds(v []string)`

SetJobResultIds sets JobResultIds field to given value.


### GetNotifications

`func (o *ConvertJobResultsToSignalsAttributes) GetNotifications() []string`

GetNotifications returns the Notifications field if non-nil, zero value otherwise.

### GetNotificationsOk

`func (o *ConvertJobResultsToSignalsAttributes) GetNotificationsOk() (*[]string, bool)`

GetNotificationsOk returns a tuple with the Notifications field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNotifications

`func (o *ConvertJobResultsToSignalsAttributes) SetNotifications(v []string)`

SetNotifications sets Notifications field to given value.


### GetSignalMessage

`func (o *ConvertJobResultsToSignalsAttributes) GetSignalMessage() string`

GetSignalMessage returns the SignalMessage field if non-nil, zero value otherwise.

### GetSignalMessageOk

`func (o *ConvertJobResultsToSignalsAttributes) GetSignalMessageOk() (*string, bool)`

GetSignalMessageOk returns a tuple with the SignalMessage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSignalMessage

`func (o *ConvertJobResultsToSignalsAttributes) SetSignalMessage(v string)`

SetSignalMessage sets SignalMessage field to given value.


### GetSignalSeverity

`func (o *ConvertJobResultsToSignalsAttributes) GetSignalSeverity() SecurityMonitoringRuleSeverity`

GetSignalSeverity returns the SignalSeverity field if non-nil, zero value otherwise.

### GetSignalSeverityOk

`func (o *ConvertJobResultsToSignalsAttributes) GetSignalSeverityOk() (*SecurityMonitoringRuleSeverity, bool)`

GetSignalSeverityOk returns a tuple with the SignalSeverity field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSignalSeverity

`func (o *ConvertJobResultsToSignalsAttributes) SetSignalSeverity(v SecurityMonitoringRuleSeverity)`

SetSignalSeverity sets SignalSeverity field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


