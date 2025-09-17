# ChangeEventCustomAttributesChangedResource

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Name** | **string** | The name of the resource that was changed. Limited to 128 characters. | 
**Type** | [**ChangeEventCustomAttributesChangedResourceType**](ChangeEventCustomAttributesChangedResourceType.md) |  | 

## Methods

### NewChangeEventCustomAttributesChangedResource

`func NewChangeEventCustomAttributesChangedResource(name string, type_ ChangeEventCustomAttributesChangedResourceType, ) *ChangeEventCustomAttributesChangedResource`

NewChangeEventCustomAttributesChangedResource instantiates a new ChangeEventCustomAttributesChangedResource object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewChangeEventCustomAttributesChangedResourceWithDefaults

`func NewChangeEventCustomAttributesChangedResourceWithDefaults() *ChangeEventCustomAttributesChangedResource`

NewChangeEventCustomAttributesChangedResourceWithDefaults instantiates a new ChangeEventCustomAttributesChangedResource object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetName

`func (o *ChangeEventCustomAttributesChangedResource) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *ChangeEventCustomAttributesChangedResource) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *ChangeEventCustomAttributesChangedResource) SetName(v string)`

SetName sets Name field to given value.


### GetType

`func (o *ChangeEventCustomAttributesChangedResource) GetType() ChangeEventCustomAttributesChangedResourceType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ChangeEventCustomAttributesChangedResource) GetTypeOk() (*ChangeEventCustomAttributesChangedResourceType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ChangeEventCustomAttributesChangedResource) SetType(v ChangeEventCustomAttributesChangedResourceType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


