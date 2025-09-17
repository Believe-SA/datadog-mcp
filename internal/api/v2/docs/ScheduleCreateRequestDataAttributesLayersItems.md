# ScheduleCreateRequestDataAttributesLayersItems

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**EffectiveDate** | **time.Time** | The date/time when this layer becomes active (in ISO 8601). | 
**EndDate** | Pointer to **time.Time** | The date/time after which this layer no longer applies (in ISO 8601). | [optional] 
**Interval** | [**LayerAttributesInterval**](LayerAttributesInterval.md) |  | 
**Members** | [**[]ScheduleRequestDataAttributesLayersItemsMembersItems**](ScheduleRequestDataAttributesLayersItemsMembersItems.md) | A list of members who participate in this layer&#39;s rotation. | 
**Name** | **string** | The name of this layer. | 
**Restrictions** | Pointer to [**[]TimeRestriction**](TimeRestriction.md) | Zero or more time-based restrictions (for example, only weekdays, during business hours). | [optional] 
**RotationStart** | **time.Time** | The date/time when the rotation for this layer starts (in ISO 8601). | 

## Methods

### NewScheduleCreateRequestDataAttributesLayersItems

`func NewScheduleCreateRequestDataAttributesLayersItems(effectiveDate time.Time, interval LayerAttributesInterval, members []ScheduleRequestDataAttributesLayersItemsMembersItems, name string, rotationStart time.Time, ) *ScheduleCreateRequestDataAttributesLayersItems`

NewScheduleCreateRequestDataAttributesLayersItems instantiates a new ScheduleCreateRequestDataAttributesLayersItems object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewScheduleCreateRequestDataAttributesLayersItemsWithDefaults

`func NewScheduleCreateRequestDataAttributesLayersItemsWithDefaults() *ScheduleCreateRequestDataAttributesLayersItems`

NewScheduleCreateRequestDataAttributesLayersItemsWithDefaults instantiates a new ScheduleCreateRequestDataAttributesLayersItems object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEffectiveDate

`func (o *ScheduleCreateRequestDataAttributesLayersItems) GetEffectiveDate() time.Time`

GetEffectiveDate returns the EffectiveDate field if non-nil, zero value otherwise.

### GetEffectiveDateOk

`func (o *ScheduleCreateRequestDataAttributesLayersItems) GetEffectiveDateOk() (*time.Time, bool)`

GetEffectiveDateOk returns a tuple with the EffectiveDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEffectiveDate

`func (o *ScheduleCreateRequestDataAttributesLayersItems) SetEffectiveDate(v time.Time)`

SetEffectiveDate sets EffectiveDate field to given value.


### GetEndDate

`func (o *ScheduleCreateRequestDataAttributesLayersItems) GetEndDate() time.Time`

GetEndDate returns the EndDate field if non-nil, zero value otherwise.

### GetEndDateOk

`func (o *ScheduleCreateRequestDataAttributesLayersItems) GetEndDateOk() (*time.Time, bool)`

GetEndDateOk returns a tuple with the EndDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndDate

`func (o *ScheduleCreateRequestDataAttributesLayersItems) SetEndDate(v time.Time)`

SetEndDate sets EndDate field to given value.

### HasEndDate

`func (o *ScheduleCreateRequestDataAttributesLayersItems) HasEndDate() bool`

HasEndDate returns a boolean if a field has been set.

### GetInterval

`func (o *ScheduleCreateRequestDataAttributesLayersItems) GetInterval() LayerAttributesInterval`

GetInterval returns the Interval field if non-nil, zero value otherwise.

### GetIntervalOk

`func (o *ScheduleCreateRequestDataAttributesLayersItems) GetIntervalOk() (*LayerAttributesInterval, bool)`

GetIntervalOk returns a tuple with the Interval field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInterval

`func (o *ScheduleCreateRequestDataAttributesLayersItems) SetInterval(v LayerAttributesInterval)`

SetInterval sets Interval field to given value.


### GetMembers

`func (o *ScheduleCreateRequestDataAttributesLayersItems) GetMembers() []ScheduleRequestDataAttributesLayersItemsMembersItems`

GetMembers returns the Members field if non-nil, zero value otherwise.

### GetMembersOk

`func (o *ScheduleCreateRequestDataAttributesLayersItems) GetMembersOk() (*[]ScheduleRequestDataAttributesLayersItemsMembersItems, bool)`

GetMembersOk returns a tuple with the Members field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMembers

`func (o *ScheduleCreateRequestDataAttributesLayersItems) SetMembers(v []ScheduleRequestDataAttributesLayersItemsMembersItems)`

SetMembers sets Members field to given value.


### GetName

`func (o *ScheduleCreateRequestDataAttributesLayersItems) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *ScheduleCreateRequestDataAttributesLayersItems) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *ScheduleCreateRequestDataAttributesLayersItems) SetName(v string)`

SetName sets Name field to given value.


### GetRestrictions

`func (o *ScheduleCreateRequestDataAttributesLayersItems) GetRestrictions() []TimeRestriction`

GetRestrictions returns the Restrictions field if non-nil, zero value otherwise.

### GetRestrictionsOk

`func (o *ScheduleCreateRequestDataAttributesLayersItems) GetRestrictionsOk() (*[]TimeRestriction, bool)`

GetRestrictionsOk returns a tuple with the Restrictions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRestrictions

`func (o *ScheduleCreateRequestDataAttributesLayersItems) SetRestrictions(v []TimeRestriction)`

SetRestrictions sets Restrictions field to given value.

### HasRestrictions

`func (o *ScheduleCreateRequestDataAttributesLayersItems) HasRestrictions() bool`

HasRestrictions returns a boolean if a field has been set.

### GetRotationStart

`func (o *ScheduleCreateRequestDataAttributesLayersItems) GetRotationStart() time.Time`

GetRotationStart returns the RotationStart field if non-nil, zero value otherwise.

### GetRotationStartOk

`func (o *ScheduleCreateRequestDataAttributesLayersItems) GetRotationStartOk() (*time.Time, bool)`

GetRotationStartOk returns a tuple with the RotationStart field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRotationStart

`func (o *ScheduleCreateRequestDataAttributesLayersItems) SetRotationStart(v time.Time)`

SetRotationStart sets RotationStart field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


