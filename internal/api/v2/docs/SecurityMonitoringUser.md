# SecurityMonitoringUser

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Handle** | Pointer to **string** | The handle of the user. | [optional] 
**Name** | Pointer to **NullableString** | The name of the user. | [optional] 

## Methods

### NewSecurityMonitoringUser

`func NewSecurityMonitoringUser() *SecurityMonitoringUser`

NewSecurityMonitoringUser instantiates a new SecurityMonitoringUser object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSecurityMonitoringUserWithDefaults

`func NewSecurityMonitoringUserWithDefaults() *SecurityMonitoringUser`

NewSecurityMonitoringUserWithDefaults instantiates a new SecurityMonitoringUser object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetHandle

`func (o *SecurityMonitoringUser) GetHandle() string`

GetHandle returns the Handle field if non-nil, zero value otherwise.

### GetHandleOk

`func (o *SecurityMonitoringUser) GetHandleOk() (*string, bool)`

GetHandleOk returns a tuple with the Handle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHandle

`func (o *SecurityMonitoringUser) SetHandle(v string)`

SetHandle sets Handle field to given value.

### HasHandle

`func (o *SecurityMonitoringUser) HasHandle() bool`

HasHandle returns a boolean if a field has been set.

### GetName

`func (o *SecurityMonitoringUser) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *SecurityMonitoringUser) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *SecurityMonitoringUser) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *SecurityMonitoringUser) HasName() bool`

HasName returns a boolean if a field has been set.

### SetNameNil

`func (o *SecurityMonitoringUser) SetNameNil(b bool)`

 SetNameNil sets the value for Name to be an explicit nil

### UnsetName
`func (o *SecurityMonitoringUser) UnsetName()`

UnsetName ensures that no value is present for Name, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


