# RuleUser

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Handle** | Pointer to **string** | The user handle. | [optional] 
**Name** | Pointer to **string** | The user name. | [optional] 

## Methods

### NewRuleUser

`func NewRuleUser() *RuleUser`

NewRuleUser instantiates a new RuleUser object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRuleUserWithDefaults

`func NewRuleUserWithDefaults() *RuleUser`

NewRuleUserWithDefaults instantiates a new RuleUser object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetHandle

`func (o *RuleUser) GetHandle() string`

GetHandle returns the Handle field if non-nil, zero value otherwise.

### GetHandleOk

`func (o *RuleUser) GetHandleOk() (*string, bool)`

GetHandleOk returns a tuple with the Handle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHandle

`func (o *RuleUser) SetHandle(v string)`

SetHandle sets Handle field to given value.

### HasHandle

`func (o *RuleUser) HasHandle() bool`

HasHandle returns a boolean if a field has been set.

### GetName

`func (o *RuleUser) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *RuleUser) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *RuleUser) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *RuleUser) HasName() bool`

HasName returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


