# ScheduleUserAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Email** | Pointer to **string** | The user&#39;s email address. | [optional] 
**Name** | Pointer to **string** | The user&#39;s name. | [optional] 
**Status** | Pointer to [**UserAttributesStatus**](UserAttributesStatus.md) |  | [optional] 

## Methods

### NewScheduleUserAttributes

`func NewScheduleUserAttributes() *ScheduleUserAttributes`

NewScheduleUserAttributes instantiates a new ScheduleUserAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewScheduleUserAttributesWithDefaults

`func NewScheduleUserAttributesWithDefaults() *ScheduleUserAttributes`

NewScheduleUserAttributesWithDefaults instantiates a new ScheduleUserAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEmail

`func (o *ScheduleUserAttributes) GetEmail() string`

GetEmail returns the Email field if non-nil, zero value otherwise.

### GetEmailOk

`func (o *ScheduleUserAttributes) GetEmailOk() (*string, bool)`

GetEmailOk returns a tuple with the Email field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmail

`func (o *ScheduleUserAttributes) SetEmail(v string)`

SetEmail sets Email field to given value.

### HasEmail

`func (o *ScheduleUserAttributes) HasEmail() bool`

HasEmail returns a boolean if a field has been set.

### GetName

`func (o *ScheduleUserAttributes) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *ScheduleUserAttributes) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *ScheduleUserAttributes) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *ScheduleUserAttributes) HasName() bool`

HasName returns a boolean if a field has been set.

### GetStatus

`func (o *ScheduleUserAttributes) GetStatus() UserAttributesStatus`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *ScheduleUserAttributes) GetStatusOk() (*UserAttributesStatus, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *ScheduleUserAttributes) SetStatus(v UserAttributesStatus)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *ScheduleUserAttributes) HasStatus() bool`

HasStatus returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


