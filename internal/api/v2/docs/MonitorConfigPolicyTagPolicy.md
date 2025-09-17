# MonitorConfigPolicyTagPolicy

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**TagKey** | Pointer to **string** | The key of the tag. | [optional] 
**TagKeyRequired** | Pointer to **bool** | If a tag key is required for monitor creation. | [optional] 
**ValidTagValues** | Pointer to **[]string** | Valid values for the tag. | [optional] 

## Methods

### NewMonitorConfigPolicyTagPolicy

`func NewMonitorConfigPolicyTagPolicy() *MonitorConfigPolicyTagPolicy`

NewMonitorConfigPolicyTagPolicy instantiates a new MonitorConfigPolicyTagPolicy object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMonitorConfigPolicyTagPolicyWithDefaults

`func NewMonitorConfigPolicyTagPolicyWithDefaults() *MonitorConfigPolicyTagPolicy`

NewMonitorConfigPolicyTagPolicyWithDefaults instantiates a new MonitorConfigPolicyTagPolicy object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTagKey

`func (o *MonitorConfigPolicyTagPolicy) GetTagKey() string`

GetTagKey returns the TagKey field if non-nil, zero value otherwise.

### GetTagKeyOk

`func (o *MonitorConfigPolicyTagPolicy) GetTagKeyOk() (*string, bool)`

GetTagKeyOk returns a tuple with the TagKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTagKey

`func (o *MonitorConfigPolicyTagPolicy) SetTagKey(v string)`

SetTagKey sets TagKey field to given value.

### HasTagKey

`func (o *MonitorConfigPolicyTagPolicy) HasTagKey() bool`

HasTagKey returns a boolean if a field has been set.

### GetTagKeyRequired

`func (o *MonitorConfigPolicyTagPolicy) GetTagKeyRequired() bool`

GetTagKeyRequired returns the TagKeyRequired field if non-nil, zero value otherwise.

### GetTagKeyRequiredOk

`func (o *MonitorConfigPolicyTagPolicy) GetTagKeyRequiredOk() (*bool, bool)`

GetTagKeyRequiredOk returns a tuple with the TagKeyRequired field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTagKeyRequired

`func (o *MonitorConfigPolicyTagPolicy) SetTagKeyRequired(v bool)`

SetTagKeyRequired sets TagKeyRequired field to given value.

### HasTagKeyRequired

`func (o *MonitorConfigPolicyTagPolicy) HasTagKeyRequired() bool`

HasTagKeyRequired returns a boolean if a field has been set.

### GetValidTagValues

`func (o *MonitorConfigPolicyTagPolicy) GetValidTagValues() []string`

GetValidTagValues returns the ValidTagValues field if non-nil, zero value otherwise.

### GetValidTagValuesOk

`func (o *MonitorConfigPolicyTagPolicy) GetValidTagValuesOk() (*[]string, bool)`

GetValidTagValuesOk returns a tuple with the ValidTagValues field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValidTagValues

`func (o *MonitorConfigPolicyTagPolicy) SetValidTagValues(v []string)`

SetValidTagValues sets ValidTagValues field to given value.

### HasValidTagValues

`func (o *MonitorConfigPolicyTagPolicy) HasValidTagValues() bool`

HasValidTagValues returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


