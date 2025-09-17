# MonitorConfigPolicyTagPolicyCreateRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**TagKey** | **string** | The key of the tag. | 
**TagKeyRequired** | **bool** | If a tag key is required for monitor creation. | 
**ValidTagValues** | **[]string** | Valid values for the tag. | 

## Methods

### NewMonitorConfigPolicyTagPolicyCreateRequest

`func NewMonitorConfigPolicyTagPolicyCreateRequest(tagKey string, tagKeyRequired bool, validTagValues []string, ) *MonitorConfigPolicyTagPolicyCreateRequest`

NewMonitorConfigPolicyTagPolicyCreateRequest instantiates a new MonitorConfigPolicyTagPolicyCreateRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMonitorConfigPolicyTagPolicyCreateRequestWithDefaults

`func NewMonitorConfigPolicyTagPolicyCreateRequestWithDefaults() *MonitorConfigPolicyTagPolicyCreateRequest`

NewMonitorConfigPolicyTagPolicyCreateRequestWithDefaults instantiates a new MonitorConfigPolicyTagPolicyCreateRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTagKey

`func (o *MonitorConfigPolicyTagPolicyCreateRequest) GetTagKey() string`

GetTagKey returns the TagKey field if non-nil, zero value otherwise.

### GetTagKeyOk

`func (o *MonitorConfigPolicyTagPolicyCreateRequest) GetTagKeyOk() (*string, bool)`

GetTagKeyOk returns a tuple with the TagKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTagKey

`func (o *MonitorConfigPolicyTagPolicyCreateRequest) SetTagKey(v string)`

SetTagKey sets TagKey field to given value.


### GetTagKeyRequired

`func (o *MonitorConfigPolicyTagPolicyCreateRequest) GetTagKeyRequired() bool`

GetTagKeyRequired returns the TagKeyRequired field if non-nil, zero value otherwise.

### GetTagKeyRequiredOk

`func (o *MonitorConfigPolicyTagPolicyCreateRequest) GetTagKeyRequiredOk() (*bool, bool)`

GetTagKeyRequiredOk returns a tuple with the TagKeyRequired field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTagKeyRequired

`func (o *MonitorConfigPolicyTagPolicyCreateRequest) SetTagKeyRequired(v bool)`

SetTagKeyRequired sets TagKeyRequired field to given value.


### GetValidTagValues

`func (o *MonitorConfigPolicyTagPolicyCreateRequest) GetValidTagValues() []string`

GetValidTagValues returns the ValidTagValues field if non-nil, zero value otherwise.

### GetValidTagValuesOk

`func (o *MonitorConfigPolicyTagPolicyCreateRequest) GetValidTagValuesOk() (*[]string, bool)`

GetValidTagValuesOk returns a tuple with the ValidTagValues field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValidTagValues

`func (o *MonitorConfigPolicyTagPolicyCreateRequest) SetValidTagValues(v []string)`

SetValidTagValues sets ValidTagValues field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


