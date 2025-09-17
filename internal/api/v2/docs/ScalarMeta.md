# ScalarMeta

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Unit** | Pointer to [**[]Unit**](Unit.md) | Detailed information about the unit. First element describes the \&quot;primary unit\&quot; (for example, &#x60;bytes&#x60; in &#x60;bytes per second&#x60;). The second element describes the \&quot;per unit\&quot; (for example, &#x60;second&#x60; in &#x60;bytes per second&#x60;). If the second element is not present, the API returns null. | [optional] 

## Methods

### NewScalarMeta

`func NewScalarMeta() *ScalarMeta`

NewScalarMeta instantiates a new ScalarMeta object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewScalarMetaWithDefaults

`func NewScalarMetaWithDefaults() *ScalarMeta`

NewScalarMetaWithDefaults instantiates a new ScalarMeta object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetUnit

`func (o *ScalarMeta) GetUnit() []Unit`

GetUnit returns the Unit field if non-nil, zero value otherwise.

### GetUnitOk

`func (o *ScalarMeta) GetUnitOk() (*[]Unit, bool)`

GetUnitOk returns a tuple with the Unit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUnit

`func (o *ScalarMeta) SetUnit(v []Unit)`

SetUnit sets Unit field to given value.

### HasUnit

`func (o *ScalarMeta) HasUnit() bool`

HasUnit returns a boolean if a field has been set.

### SetUnitNil

`func (o *ScalarMeta) SetUnitNil(b bool)`

 SetUnitNil sets the value for Unit to be an explicit nil

### UnsetUnit
`func (o *ScalarMeta) UnsetUnit()`

UnsetUnit ensures that no value is present for Unit, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


