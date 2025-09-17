# ChangeEventCustomAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Author** | Pointer to [**ChangeEventCustomAttributesAuthor**](ChangeEventCustomAttributesAuthor.md) |  | [optional] 
**ChangeMetadata** | Pointer to **map[string]interface{}** | Free form JSON object with information related to the &#x60;change&#x60; event. Supports up to 100 properties per object and a maximum nesting depth of 10 levels. | [optional] 
**ChangedResource** | [**ChangeEventCustomAttributesChangedResource**](ChangeEventCustomAttributesChangedResource.md) |  | 
**ImpactedResources** | Pointer to [**[]ChangeEventCustomAttributesImpactedResourcesItems**](ChangeEventCustomAttributesImpactedResourcesItems.md) | A list of resources impacted by this change. It is recommended to provide an impacted resource to display the change event at the correct location. Only resources of type &#x60;service&#x60; are supported. Maximum of 100 impacted resources allowed. | [optional] 
**NewValue** | Pointer to **map[string]interface{}** | Free form JSON object representing the new state of the changed resource. | [optional] 
**PrevValue** | Pointer to **map[string]interface{}** | Free form JSON object representing the previous state of the changed resource. | [optional] 

## Methods

### NewChangeEventCustomAttributes

`func NewChangeEventCustomAttributes(changedResource ChangeEventCustomAttributesChangedResource, ) *ChangeEventCustomAttributes`

NewChangeEventCustomAttributes instantiates a new ChangeEventCustomAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewChangeEventCustomAttributesWithDefaults

`func NewChangeEventCustomAttributesWithDefaults() *ChangeEventCustomAttributes`

NewChangeEventCustomAttributesWithDefaults instantiates a new ChangeEventCustomAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAuthor

`func (o *ChangeEventCustomAttributes) GetAuthor() ChangeEventCustomAttributesAuthor`

GetAuthor returns the Author field if non-nil, zero value otherwise.

### GetAuthorOk

`func (o *ChangeEventCustomAttributes) GetAuthorOk() (*ChangeEventCustomAttributesAuthor, bool)`

GetAuthorOk returns a tuple with the Author field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthor

`func (o *ChangeEventCustomAttributes) SetAuthor(v ChangeEventCustomAttributesAuthor)`

SetAuthor sets Author field to given value.

### HasAuthor

`func (o *ChangeEventCustomAttributes) HasAuthor() bool`

HasAuthor returns a boolean if a field has been set.

### GetChangeMetadata

`func (o *ChangeEventCustomAttributes) GetChangeMetadata() map[string]interface{}`

GetChangeMetadata returns the ChangeMetadata field if non-nil, zero value otherwise.

### GetChangeMetadataOk

`func (o *ChangeEventCustomAttributes) GetChangeMetadataOk() (*map[string]interface{}, bool)`

GetChangeMetadataOk returns a tuple with the ChangeMetadata field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChangeMetadata

`func (o *ChangeEventCustomAttributes) SetChangeMetadata(v map[string]interface{})`

SetChangeMetadata sets ChangeMetadata field to given value.

### HasChangeMetadata

`func (o *ChangeEventCustomAttributes) HasChangeMetadata() bool`

HasChangeMetadata returns a boolean if a field has been set.

### GetChangedResource

`func (o *ChangeEventCustomAttributes) GetChangedResource() ChangeEventCustomAttributesChangedResource`

GetChangedResource returns the ChangedResource field if non-nil, zero value otherwise.

### GetChangedResourceOk

`func (o *ChangeEventCustomAttributes) GetChangedResourceOk() (*ChangeEventCustomAttributesChangedResource, bool)`

GetChangedResourceOk returns a tuple with the ChangedResource field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChangedResource

`func (o *ChangeEventCustomAttributes) SetChangedResource(v ChangeEventCustomAttributesChangedResource)`

SetChangedResource sets ChangedResource field to given value.


### GetImpactedResources

`func (o *ChangeEventCustomAttributes) GetImpactedResources() []ChangeEventCustomAttributesImpactedResourcesItems`

GetImpactedResources returns the ImpactedResources field if non-nil, zero value otherwise.

### GetImpactedResourcesOk

`func (o *ChangeEventCustomAttributes) GetImpactedResourcesOk() (*[]ChangeEventCustomAttributesImpactedResourcesItems, bool)`

GetImpactedResourcesOk returns a tuple with the ImpactedResources field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetImpactedResources

`func (o *ChangeEventCustomAttributes) SetImpactedResources(v []ChangeEventCustomAttributesImpactedResourcesItems)`

SetImpactedResources sets ImpactedResources field to given value.

### HasImpactedResources

`func (o *ChangeEventCustomAttributes) HasImpactedResources() bool`

HasImpactedResources returns a boolean if a field has been set.

### GetNewValue

`func (o *ChangeEventCustomAttributes) GetNewValue() map[string]interface{}`

GetNewValue returns the NewValue field if non-nil, zero value otherwise.

### GetNewValueOk

`func (o *ChangeEventCustomAttributes) GetNewValueOk() (*map[string]interface{}, bool)`

GetNewValueOk returns a tuple with the NewValue field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNewValue

`func (o *ChangeEventCustomAttributes) SetNewValue(v map[string]interface{})`

SetNewValue sets NewValue field to given value.

### HasNewValue

`func (o *ChangeEventCustomAttributes) HasNewValue() bool`

HasNewValue returns a boolean if a field has been set.

### GetPrevValue

`func (o *ChangeEventCustomAttributes) GetPrevValue() map[string]interface{}`

GetPrevValue returns the PrevValue field if non-nil, zero value otherwise.

### GetPrevValueOk

`func (o *ChangeEventCustomAttributes) GetPrevValueOk() (*map[string]interface{}, bool)`

GetPrevValueOk returns a tuple with the PrevValue field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrevValue

`func (o *ChangeEventCustomAttributes) SetPrevValue(v map[string]interface{})`

SetPrevValue sets PrevValue field to given value.

### HasPrevValue

`func (o *ChangeEventCustomAttributes) HasPrevValue() bool`

HasPrevValue returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


