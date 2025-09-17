# RumRetentionFilterCreateAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Enabled** | Pointer to **bool** | Whether the retention filter is enabled. | [optional] 
**EventType** | [**RumRetentionFilterEventType**](RumRetentionFilterEventType.md) |  | 
**Name** | **string** | The name of a RUM retention filter. | 
**Query** | Pointer to **string** | The query string for a RUM retention filter. | [optional] 
**SampleRate** | **int64** | The sample rate for a RUM retention filter, between 0 and 100. | 

## Methods

### NewRumRetentionFilterCreateAttributes

`func NewRumRetentionFilterCreateAttributes(eventType RumRetentionFilterEventType, name string, sampleRate int64, ) *RumRetentionFilterCreateAttributes`

NewRumRetentionFilterCreateAttributes instantiates a new RumRetentionFilterCreateAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRumRetentionFilterCreateAttributesWithDefaults

`func NewRumRetentionFilterCreateAttributesWithDefaults() *RumRetentionFilterCreateAttributes`

NewRumRetentionFilterCreateAttributesWithDefaults instantiates a new RumRetentionFilterCreateAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEnabled

`func (o *RumRetentionFilterCreateAttributes) GetEnabled() bool`

GetEnabled returns the Enabled field if non-nil, zero value otherwise.

### GetEnabledOk

`func (o *RumRetentionFilterCreateAttributes) GetEnabledOk() (*bool, bool)`

GetEnabledOk returns a tuple with the Enabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabled

`func (o *RumRetentionFilterCreateAttributes) SetEnabled(v bool)`

SetEnabled sets Enabled field to given value.

### HasEnabled

`func (o *RumRetentionFilterCreateAttributes) HasEnabled() bool`

HasEnabled returns a boolean if a field has been set.

### GetEventType

`func (o *RumRetentionFilterCreateAttributes) GetEventType() RumRetentionFilterEventType`

GetEventType returns the EventType field if non-nil, zero value otherwise.

### GetEventTypeOk

`func (o *RumRetentionFilterCreateAttributes) GetEventTypeOk() (*RumRetentionFilterEventType, bool)`

GetEventTypeOk returns a tuple with the EventType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEventType

`func (o *RumRetentionFilterCreateAttributes) SetEventType(v RumRetentionFilterEventType)`

SetEventType sets EventType field to given value.


### GetName

`func (o *RumRetentionFilterCreateAttributes) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *RumRetentionFilterCreateAttributes) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *RumRetentionFilterCreateAttributes) SetName(v string)`

SetName sets Name field to given value.


### GetQuery

`func (o *RumRetentionFilterCreateAttributes) GetQuery() string`

GetQuery returns the Query field if non-nil, zero value otherwise.

### GetQueryOk

`func (o *RumRetentionFilterCreateAttributes) GetQueryOk() (*string, bool)`

GetQueryOk returns a tuple with the Query field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQuery

`func (o *RumRetentionFilterCreateAttributes) SetQuery(v string)`

SetQuery sets Query field to given value.

### HasQuery

`func (o *RumRetentionFilterCreateAttributes) HasQuery() bool`

HasQuery returns a boolean if a field has been set.

### GetSampleRate

`func (o *RumRetentionFilterCreateAttributes) GetSampleRate() int64`

GetSampleRate returns the SampleRate field if non-nil, zero value otherwise.

### GetSampleRateOk

`func (o *RumRetentionFilterCreateAttributes) GetSampleRateOk() (*int64, bool)`

GetSampleRateOk returns a tuple with the SampleRate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSampleRate

`func (o *RumRetentionFilterCreateAttributes) SetSampleRate(v int64)`

SetSampleRate sets SampleRate field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


