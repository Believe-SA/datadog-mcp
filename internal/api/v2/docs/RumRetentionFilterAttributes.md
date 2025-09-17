# RumRetentionFilterAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Enabled** | Pointer to **bool** | Whether the retention filter is enabled. | [optional] 
**EventType** | Pointer to [**RumRetentionFilterEventType**](RumRetentionFilterEventType.md) |  | [optional] 
**Name** | Pointer to **string** | The name of a RUM retention filter. | [optional] 
**Query** | Pointer to **string** | The query string for a RUM retention filter. | [optional] 
**SampleRate** | Pointer to **int64** | The sample rate for a RUM retention filter, between 0 and 100. | [optional] 

## Methods

### NewRumRetentionFilterAttributes

`func NewRumRetentionFilterAttributes() *RumRetentionFilterAttributes`

NewRumRetentionFilterAttributes instantiates a new RumRetentionFilterAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRumRetentionFilterAttributesWithDefaults

`func NewRumRetentionFilterAttributesWithDefaults() *RumRetentionFilterAttributes`

NewRumRetentionFilterAttributesWithDefaults instantiates a new RumRetentionFilterAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEnabled

`func (o *RumRetentionFilterAttributes) GetEnabled() bool`

GetEnabled returns the Enabled field if non-nil, zero value otherwise.

### GetEnabledOk

`func (o *RumRetentionFilterAttributes) GetEnabledOk() (*bool, bool)`

GetEnabledOk returns a tuple with the Enabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabled

`func (o *RumRetentionFilterAttributes) SetEnabled(v bool)`

SetEnabled sets Enabled field to given value.

### HasEnabled

`func (o *RumRetentionFilterAttributes) HasEnabled() bool`

HasEnabled returns a boolean if a field has been set.

### GetEventType

`func (o *RumRetentionFilterAttributes) GetEventType() RumRetentionFilterEventType`

GetEventType returns the EventType field if non-nil, zero value otherwise.

### GetEventTypeOk

`func (o *RumRetentionFilterAttributes) GetEventTypeOk() (*RumRetentionFilterEventType, bool)`

GetEventTypeOk returns a tuple with the EventType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEventType

`func (o *RumRetentionFilterAttributes) SetEventType(v RumRetentionFilterEventType)`

SetEventType sets EventType field to given value.

### HasEventType

`func (o *RumRetentionFilterAttributes) HasEventType() bool`

HasEventType returns a boolean if a field has been set.

### GetName

`func (o *RumRetentionFilterAttributes) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *RumRetentionFilterAttributes) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *RumRetentionFilterAttributes) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *RumRetentionFilterAttributes) HasName() bool`

HasName returns a boolean if a field has been set.

### GetQuery

`func (o *RumRetentionFilterAttributes) GetQuery() string`

GetQuery returns the Query field if non-nil, zero value otherwise.

### GetQueryOk

`func (o *RumRetentionFilterAttributes) GetQueryOk() (*string, bool)`

GetQueryOk returns a tuple with the Query field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQuery

`func (o *RumRetentionFilterAttributes) SetQuery(v string)`

SetQuery sets Query field to given value.

### HasQuery

`func (o *RumRetentionFilterAttributes) HasQuery() bool`

HasQuery returns a boolean if a field has been set.

### GetSampleRate

`func (o *RumRetentionFilterAttributes) GetSampleRate() int64`

GetSampleRate returns the SampleRate field if non-nil, zero value otherwise.

### GetSampleRateOk

`func (o *RumRetentionFilterAttributes) GetSampleRateOk() (*int64, bool)`

GetSampleRateOk returns a tuple with the SampleRate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSampleRate

`func (o *RumRetentionFilterAttributes) SetSampleRate(v int64)`

SetSampleRate sets SampleRate field to given value.

### HasSampleRate

`func (o *RumRetentionFilterAttributes) HasSampleRate() bool`

HasSampleRate returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


