# RuleVersionUpdate

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Change** | Pointer to **string** | The new value of the field. | [optional] 
**Field** | Pointer to **string** | The field that was changed. | [optional] 
**Type** | Pointer to [**RuleVersionUpdateType**](RuleVersionUpdateType.md) |  | [optional] 

## Methods

### NewRuleVersionUpdate

`func NewRuleVersionUpdate() *RuleVersionUpdate`

NewRuleVersionUpdate instantiates a new RuleVersionUpdate object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRuleVersionUpdateWithDefaults

`func NewRuleVersionUpdateWithDefaults() *RuleVersionUpdate`

NewRuleVersionUpdateWithDefaults instantiates a new RuleVersionUpdate object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetChange

`func (o *RuleVersionUpdate) GetChange() string`

GetChange returns the Change field if non-nil, zero value otherwise.

### GetChangeOk

`func (o *RuleVersionUpdate) GetChangeOk() (*string, bool)`

GetChangeOk returns a tuple with the Change field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChange

`func (o *RuleVersionUpdate) SetChange(v string)`

SetChange sets Change field to given value.

### HasChange

`func (o *RuleVersionUpdate) HasChange() bool`

HasChange returns a boolean if a field has been set.

### GetField

`func (o *RuleVersionUpdate) GetField() string`

GetField returns the Field field if non-nil, zero value otherwise.

### GetFieldOk

`func (o *RuleVersionUpdate) GetFieldOk() (*string, bool)`

GetFieldOk returns a tuple with the Field field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetField

`func (o *RuleVersionUpdate) SetField(v string)`

SetField sets Field field to given value.

### HasField

`func (o *RuleVersionUpdate) HasField() bool`

HasField returns a boolean if a field has been set.

### GetType

`func (o *RuleVersionUpdate) GetType() RuleVersionUpdateType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *RuleVersionUpdate) GetTypeOk() (*RuleVersionUpdateType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *RuleVersionUpdate) SetType(v RuleVersionUpdateType)`

SetType sets Type field to given value.

### HasType

`func (o *RuleVersionUpdate) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


