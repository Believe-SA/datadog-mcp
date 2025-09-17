# SBOMComponentDependency

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**DependsOn** | Pointer to **[]string** | The components that are dependencies of the ref component. | [optional] 
**Ref** | Pointer to **string** | The identifier for the related component. | [optional] 

## Methods

### NewSBOMComponentDependency

`func NewSBOMComponentDependency() *SBOMComponentDependency`

NewSBOMComponentDependency instantiates a new SBOMComponentDependency object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSBOMComponentDependencyWithDefaults

`func NewSBOMComponentDependencyWithDefaults() *SBOMComponentDependency`

NewSBOMComponentDependencyWithDefaults instantiates a new SBOMComponentDependency object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDependsOn

`func (o *SBOMComponentDependency) GetDependsOn() []string`

GetDependsOn returns the DependsOn field if non-nil, zero value otherwise.

### GetDependsOnOk

`func (o *SBOMComponentDependency) GetDependsOnOk() (*[]string, bool)`

GetDependsOnOk returns a tuple with the DependsOn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDependsOn

`func (o *SBOMComponentDependency) SetDependsOn(v []string)`

SetDependsOn sets DependsOn field to given value.

### HasDependsOn

`func (o *SBOMComponentDependency) HasDependsOn() bool`

HasDependsOn returns a boolean if a field has been set.

### GetRef

`func (o *SBOMComponentDependency) GetRef() string`

GetRef returns the Ref field if non-nil, zero value otherwise.

### GetRefOk

`func (o *SBOMComponentDependency) GetRefOk() (*string, bool)`

GetRefOk returns a tuple with the Ref field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRef

`func (o *SBOMComponentDependency) SetRef(v string)`

SetRef sets Ref field to given value.

### HasRef

`func (o *SBOMComponentDependency) HasRef() bool`

HasRef returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


