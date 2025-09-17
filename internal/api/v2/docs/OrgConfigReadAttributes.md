# OrgConfigReadAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Description** | **string** | The description of an Org Config. | 
**ModifiedAt** | Pointer to **NullableTime** | The timestamp of the last Org Config update (if any). | [optional] 
**Name** | **string** | The machine-friendly name of an Org Config. | 
**Value** | **interface{}** | The value of an Org Config. | 
**ValueType** | **string** | The type of an Org Config value. | 

## Methods

### NewOrgConfigReadAttributes

`func NewOrgConfigReadAttributes(description string, name string, value interface{}, valueType string, ) *OrgConfigReadAttributes`

NewOrgConfigReadAttributes instantiates a new OrgConfigReadAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOrgConfigReadAttributesWithDefaults

`func NewOrgConfigReadAttributesWithDefaults() *OrgConfigReadAttributes`

NewOrgConfigReadAttributesWithDefaults instantiates a new OrgConfigReadAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDescription

`func (o *OrgConfigReadAttributes) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *OrgConfigReadAttributes) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *OrgConfigReadAttributes) SetDescription(v string)`

SetDescription sets Description field to given value.


### GetModifiedAt

`func (o *OrgConfigReadAttributes) GetModifiedAt() time.Time`

GetModifiedAt returns the ModifiedAt field if non-nil, zero value otherwise.

### GetModifiedAtOk

`func (o *OrgConfigReadAttributes) GetModifiedAtOk() (*time.Time, bool)`

GetModifiedAtOk returns a tuple with the ModifiedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModifiedAt

`func (o *OrgConfigReadAttributes) SetModifiedAt(v time.Time)`

SetModifiedAt sets ModifiedAt field to given value.

### HasModifiedAt

`func (o *OrgConfigReadAttributes) HasModifiedAt() bool`

HasModifiedAt returns a boolean if a field has been set.

### SetModifiedAtNil

`func (o *OrgConfigReadAttributes) SetModifiedAtNil(b bool)`

 SetModifiedAtNil sets the value for ModifiedAt to be an explicit nil

### UnsetModifiedAt
`func (o *OrgConfigReadAttributes) UnsetModifiedAt()`

UnsetModifiedAt ensures that no value is present for ModifiedAt, not even an explicit nil
### GetName

`func (o *OrgConfigReadAttributes) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *OrgConfigReadAttributes) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *OrgConfigReadAttributes) SetName(v string)`

SetName sets Name field to given value.


### GetValue

`func (o *OrgConfigReadAttributes) GetValue() interface{}`

GetValue returns the Value field if non-nil, zero value otherwise.

### GetValueOk

`func (o *OrgConfigReadAttributes) GetValueOk() (*interface{}, bool)`

GetValueOk returns a tuple with the Value field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValue

`func (o *OrgConfigReadAttributes) SetValue(v interface{})`

SetValue sets Value field to given value.


### SetValueNil

`func (o *OrgConfigReadAttributes) SetValueNil(b bool)`

 SetValueNil sets the value for Value to be an explicit nil

### UnsetValue
`func (o *OrgConfigReadAttributes) UnsetValue()`

UnsetValue ensures that no value is present for Value, not even an explicit nil
### GetValueType

`func (o *OrgConfigReadAttributes) GetValueType() string`

GetValueType returns the ValueType field if non-nil, zero value otherwise.

### GetValueTypeOk

`func (o *OrgConfigReadAttributes) GetValueTypeOk() (*string, bool)`

GetValueTypeOk returns a tuple with the ValueType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValueType

`func (o *OrgConfigReadAttributes) SetValueType(v string)`

SetValueType sets ValueType field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


