# ScheduleUpdateRequestDataAttributesLayersItems

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**EffectiveDate** | **time.Time** | When this updated layer takes effect (ISO 8601 format). | 
**EndDate** | Pointer to **time.Time** | When this updated layer should stop being active (ISO 8601 format). | [optional] 
**Id** | Pointer to **string** | A unique identifier for the layer being updated. | [optional] 
**Interval** | [**LayerAttributesInterval**](LayerAttributesInterval.md) |  | 
**Members** | [**[]ScheduleRequestDataAttributesLayersItemsMembersItems**](ScheduleRequestDataAttributesLayersItemsMembersItems.md) | The members assigned to this layer. | 
**Name** | **string** | The name for this layer (for example, \&quot;Secondary Coverage\&quot;). | 
**Restrictions** | Pointer to [**[]TimeRestriction**](TimeRestriction.md) | Any time restrictions that define when this layer is active. | [optional] 
**RotationStart** | **time.Time** | The date/time at which the rotation begins (ISO 8601 format). | 

## Methods

### NewScheduleUpdateRequestDataAttributesLayersItems

`func NewScheduleUpdateRequestDataAttributesLayersItems(effectiveDate time.Time, interval LayerAttributesInterval, members []ScheduleRequestDataAttributesLayersItemsMembersItems, name string, rotationStart time.Time, ) *ScheduleUpdateRequestDataAttributesLayersItems`

NewScheduleUpdateRequestDataAttributesLayersItems instantiates a new ScheduleUpdateRequestDataAttributesLayersItems object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewScheduleUpdateRequestDataAttributesLayersItemsWithDefaults

`func NewScheduleUpdateRequestDataAttributesLayersItemsWithDefaults() *ScheduleUpdateRequestDataAttributesLayersItems`

NewScheduleUpdateRequestDataAttributesLayersItemsWithDefaults instantiates a new ScheduleUpdateRequestDataAttributesLayersItems object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEffectiveDate

`func (o *ScheduleUpdateRequestDataAttributesLayersItems) GetEffectiveDate() time.Time`

GetEffectiveDate returns the EffectiveDate field if non-nil, zero value otherwise.

### GetEffectiveDateOk

`func (o *ScheduleUpdateRequestDataAttributesLayersItems) GetEffectiveDateOk() (*time.Time, bool)`

GetEffectiveDateOk returns a tuple with the EffectiveDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEffectiveDate

`func (o *ScheduleUpdateRequestDataAttributesLayersItems) SetEffectiveDate(v time.Time)`

SetEffectiveDate sets EffectiveDate field to given value.


### GetEndDate

`func (o *ScheduleUpdateRequestDataAttributesLayersItems) GetEndDate() time.Time`

GetEndDate returns the EndDate field if non-nil, zero value otherwise.

### GetEndDateOk

`func (o *ScheduleUpdateRequestDataAttributesLayersItems) GetEndDateOk() (*time.Time, bool)`

GetEndDateOk returns a tuple with the EndDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndDate

`func (o *ScheduleUpdateRequestDataAttributesLayersItems) SetEndDate(v time.Time)`

SetEndDate sets EndDate field to given value.

### HasEndDate

`func (o *ScheduleUpdateRequestDataAttributesLayersItems) HasEndDate() bool`

HasEndDate returns a boolean if a field has been set.

### GetId

`func (o *ScheduleUpdateRequestDataAttributesLayersItems) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ScheduleUpdateRequestDataAttributesLayersItems) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ScheduleUpdateRequestDataAttributesLayersItems) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *ScheduleUpdateRequestDataAttributesLayersItems) HasId() bool`

HasId returns a boolean if a field has been set.

### GetInterval

`func (o *ScheduleUpdateRequestDataAttributesLayersItems) GetInterval() LayerAttributesInterval`

GetInterval returns the Interval field if non-nil, zero value otherwise.

### GetIntervalOk

`func (o *ScheduleUpdateRequestDataAttributesLayersItems) GetIntervalOk() (*LayerAttributesInterval, bool)`

GetIntervalOk returns a tuple with the Interval field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInterval

`func (o *ScheduleUpdateRequestDataAttributesLayersItems) SetInterval(v LayerAttributesInterval)`

SetInterval sets Interval field to given value.


### GetMembers

`func (o *ScheduleUpdateRequestDataAttributesLayersItems) GetMembers() []ScheduleRequestDataAttributesLayersItemsMembersItems`

GetMembers returns the Members field if non-nil, zero value otherwise.

### GetMembersOk

`func (o *ScheduleUpdateRequestDataAttributesLayersItems) GetMembersOk() (*[]ScheduleRequestDataAttributesLayersItemsMembersItems, bool)`

GetMembersOk returns a tuple with the Members field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMembers

`func (o *ScheduleUpdateRequestDataAttributesLayersItems) SetMembers(v []ScheduleRequestDataAttributesLayersItemsMembersItems)`

SetMembers sets Members field to given value.


### GetName

`func (o *ScheduleUpdateRequestDataAttributesLayersItems) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *ScheduleUpdateRequestDataAttributesLayersItems) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *ScheduleUpdateRequestDataAttributesLayersItems) SetName(v string)`

SetName sets Name field to given value.


### GetRestrictions

`func (o *ScheduleUpdateRequestDataAttributesLayersItems) GetRestrictions() []TimeRestriction`

GetRestrictions returns the Restrictions field if non-nil, zero value otherwise.

### GetRestrictionsOk

`func (o *ScheduleUpdateRequestDataAttributesLayersItems) GetRestrictionsOk() (*[]TimeRestriction, bool)`

GetRestrictionsOk returns a tuple with the Restrictions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRestrictions

`func (o *ScheduleUpdateRequestDataAttributesLayersItems) SetRestrictions(v []TimeRestriction)`

SetRestrictions sets Restrictions field to given value.

### HasRestrictions

`func (o *ScheduleUpdateRequestDataAttributesLayersItems) HasRestrictions() bool`

HasRestrictions returns a boolean if a field has been set.

### GetRotationStart

`func (o *ScheduleUpdateRequestDataAttributesLayersItems) GetRotationStart() time.Time`

GetRotationStart returns the RotationStart field if non-nil, zero value otherwise.

### GetRotationStartOk

`func (o *ScheduleUpdateRequestDataAttributesLayersItems) GetRotationStartOk() (*time.Time, bool)`

GetRotationStartOk returns a tuple with the RotationStart field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRotationStart

`func (o *ScheduleUpdateRequestDataAttributesLayersItems) SetRotationStart(v time.Time)`

SetRotationStart sets RotationStart field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


