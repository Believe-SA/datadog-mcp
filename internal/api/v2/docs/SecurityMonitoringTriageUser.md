# SecurityMonitoringTriageUser

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Handle** | Pointer to **string** | The handle for this user account. | [optional] 
**Icon** | Pointer to **string** | Gravatar icon associated to the user. | [optional] [readonly] 
**Id** | Pointer to **int64** | Numerical ID assigned by Datadog to this user account. | [optional] 
**Name** | Pointer to **NullableString** | The name for this user account. | [optional] 
**Uuid** | **string** | UUID assigned by Datadog to this user account. | 

## Methods

### NewSecurityMonitoringTriageUser

`func NewSecurityMonitoringTriageUser(uuid string, ) *SecurityMonitoringTriageUser`

NewSecurityMonitoringTriageUser instantiates a new SecurityMonitoringTriageUser object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSecurityMonitoringTriageUserWithDefaults

`func NewSecurityMonitoringTriageUserWithDefaults() *SecurityMonitoringTriageUser`

NewSecurityMonitoringTriageUserWithDefaults instantiates a new SecurityMonitoringTriageUser object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetHandle

`func (o *SecurityMonitoringTriageUser) GetHandle() string`

GetHandle returns the Handle field if non-nil, zero value otherwise.

### GetHandleOk

`func (o *SecurityMonitoringTriageUser) GetHandleOk() (*string, bool)`

GetHandleOk returns a tuple with the Handle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHandle

`func (o *SecurityMonitoringTriageUser) SetHandle(v string)`

SetHandle sets Handle field to given value.

### HasHandle

`func (o *SecurityMonitoringTriageUser) HasHandle() bool`

HasHandle returns a boolean if a field has been set.

### GetIcon

`func (o *SecurityMonitoringTriageUser) GetIcon() string`

GetIcon returns the Icon field if non-nil, zero value otherwise.

### GetIconOk

`func (o *SecurityMonitoringTriageUser) GetIconOk() (*string, bool)`

GetIconOk returns a tuple with the Icon field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIcon

`func (o *SecurityMonitoringTriageUser) SetIcon(v string)`

SetIcon sets Icon field to given value.

### HasIcon

`func (o *SecurityMonitoringTriageUser) HasIcon() bool`

HasIcon returns a boolean if a field has been set.

### GetId

`func (o *SecurityMonitoringTriageUser) GetId() int64`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *SecurityMonitoringTriageUser) GetIdOk() (*int64, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *SecurityMonitoringTriageUser) SetId(v int64)`

SetId sets Id field to given value.

### HasId

`func (o *SecurityMonitoringTriageUser) HasId() bool`

HasId returns a boolean if a field has been set.

### GetName

`func (o *SecurityMonitoringTriageUser) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *SecurityMonitoringTriageUser) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *SecurityMonitoringTriageUser) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *SecurityMonitoringTriageUser) HasName() bool`

HasName returns a boolean if a field has been set.

### SetNameNil

`func (o *SecurityMonitoringTriageUser) SetNameNil(b bool)`

 SetNameNil sets the value for Name to be an explicit nil

### UnsetName
`func (o *SecurityMonitoringTriageUser) UnsetName()`

UnsetName ensures that no value is present for Name, not even an explicit nil
### GetUuid

`func (o *SecurityMonitoringTriageUser) GetUuid() string`

GetUuid returns the Uuid field if non-nil, zero value otherwise.

### GetUuidOk

`func (o *SecurityMonitoringTriageUser) GetUuidOk() (*string, bool)`

GetUuidOk returns a tuple with the Uuid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUuid

`func (o *SecurityMonitoringTriageUser) SetUuid(v string)`

SetUuid sets Uuid field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


