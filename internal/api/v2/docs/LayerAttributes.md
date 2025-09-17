# LayerAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**EffectiveDate** | Pointer to **time.Time** | When the layer becomes active (ISO 8601). | [optional] 
**EndDate** | Pointer to **time.Time** | When the layer ceases to be active (ISO 8601). | [optional] 
**Interval** | Pointer to [**LayerAttributesInterval**](LayerAttributesInterval.md) |  | [optional] 
**Name** | Pointer to **string** | The name of this layer. | [optional] 
**Restrictions** | Pointer to [**[]TimeRestriction**](TimeRestriction.md) | An optional list of time restrictions for when this layer is in effect. | [optional] 
**RotationStart** | Pointer to **time.Time** | The date/time when the rotation starts (ISO 8601). | [optional] 

## Methods

### NewLayerAttributes

`func NewLayerAttributes() *LayerAttributes`

NewLayerAttributes instantiates a new LayerAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewLayerAttributesWithDefaults

`func NewLayerAttributesWithDefaults() *LayerAttributes`

NewLayerAttributesWithDefaults instantiates a new LayerAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEffectiveDate

`func (o *LayerAttributes) GetEffectiveDate() time.Time`

GetEffectiveDate returns the EffectiveDate field if non-nil, zero value otherwise.

### GetEffectiveDateOk

`func (o *LayerAttributes) GetEffectiveDateOk() (*time.Time, bool)`

GetEffectiveDateOk returns a tuple with the EffectiveDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEffectiveDate

`func (o *LayerAttributes) SetEffectiveDate(v time.Time)`

SetEffectiveDate sets EffectiveDate field to given value.

### HasEffectiveDate

`func (o *LayerAttributes) HasEffectiveDate() bool`

HasEffectiveDate returns a boolean if a field has been set.

### GetEndDate

`func (o *LayerAttributes) GetEndDate() time.Time`

GetEndDate returns the EndDate field if non-nil, zero value otherwise.

### GetEndDateOk

`func (o *LayerAttributes) GetEndDateOk() (*time.Time, bool)`

GetEndDateOk returns a tuple with the EndDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndDate

`func (o *LayerAttributes) SetEndDate(v time.Time)`

SetEndDate sets EndDate field to given value.

### HasEndDate

`func (o *LayerAttributes) HasEndDate() bool`

HasEndDate returns a boolean if a field has been set.

### GetInterval

`func (o *LayerAttributes) GetInterval() LayerAttributesInterval`

GetInterval returns the Interval field if non-nil, zero value otherwise.

### GetIntervalOk

`func (o *LayerAttributes) GetIntervalOk() (*LayerAttributesInterval, bool)`

GetIntervalOk returns a tuple with the Interval field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInterval

`func (o *LayerAttributes) SetInterval(v LayerAttributesInterval)`

SetInterval sets Interval field to given value.

### HasInterval

`func (o *LayerAttributes) HasInterval() bool`

HasInterval returns a boolean if a field has been set.

### GetName

`func (o *LayerAttributes) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *LayerAttributes) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *LayerAttributes) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *LayerAttributes) HasName() bool`

HasName returns a boolean if a field has been set.

### GetRestrictions

`func (o *LayerAttributes) GetRestrictions() []TimeRestriction`

GetRestrictions returns the Restrictions field if non-nil, zero value otherwise.

### GetRestrictionsOk

`func (o *LayerAttributes) GetRestrictionsOk() (*[]TimeRestriction, bool)`

GetRestrictionsOk returns a tuple with the Restrictions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRestrictions

`func (o *LayerAttributes) SetRestrictions(v []TimeRestriction)`

SetRestrictions sets Restrictions field to given value.

### HasRestrictions

`func (o *LayerAttributes) HasRestrictions() bool`

HasRestrictions returns a boolean if a field has been set.

### GetRotationStart

`func (o *LayerAttributes) GetRotationStart() time.Time`

GetRotationStart returns the RotationStart field if non-nil, zero value otherwise.

### GetRotationStartOk

`func (o *LayerAttributes) GetRotationStartOk() (*time.Time, bool)`

GetRotationStartOk returns a tuple with the RotationStart field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRotationStart

`func (o *LayerAttributes) SetRotationStart(v time.Time)`

SetRotationStart sets RotationStart field to given value.

### HasRotationStart

`func (o *LayerAttributes) HasRotationStart() bool`

HasRotationStart returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


