# KindObj

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Description** | Pointer to **string** | Short description of the kind. | [optional] 
**DisplayName** | Pointer to **string** | The display name of the kind. Automatically generated if not provided. | [optional] 
**Kind** | **string** | The name of the kind to create or update. This must be in kebab-case format. | 

## Methods

### NewKindObj

`func NewKindObj(kind string, ) *KindObj`

NewKindObj instantiates a new KindObj object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewKindObjWithDefaults

`func NewKindObjWithDefaults() *KindObj`

NewKindObjWithDefaults instantiates a new KindObj object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDescription

`func (o *KindObj) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *KindObj) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *KindObj) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *KindObj) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetDisplayName

`func (o *KindObj) GetDisplayName() string`

GetDisplayName returns the DisplayName field if non-nil, zero value otherwise.

### GetDisplayNameOk

`func (o *KindObj) GetDisplayNameOk() (*string, bool)`

GetDisplayNameOk returns a tuple with the DisplayName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisplayName

`func (o *KindObj) SetDisplayName(v string)`

SetDisplayName sets DisplayName field to given value.

### HasDisplayName

`func (o *KindObj) HasDisplayName() bool`

HasDisplayName returns a boolean if a field has been set.

### GetKind

`func (o *KindObj) GetKind() string`

GetKind returns the Kind field if non-nil, zero value otherwise.

### GetKindOk

`func (o *KindObj) GetKindOk() (*string, bool)`

GetKindOk returns a tuple with the Kind field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKind

`func (o *KindObj) SetKind(v string)`

SetKind sets Kind field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


