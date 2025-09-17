# EventPayloadAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Author** | Pointer to [**ChangeEventCustomAttributesAuthor**](ChangeEventCustomAttributesAuthor.md) |  | [optional] 
**ChangeMetadata** | Pointer to **map[string]map[string]interface{}** | Free form JSON object with information related to the &#x60;change&#x60; event. Supports up to 100 properties per object and a maximum nesting depth of 10 levels. | [optional] 
**ChangedResource** | [**ChangeEventCustomAttributesChangedResource**](ChangeEventCustomAttributesChangedResource.md) |  | 
**ImpactedResources** | Pointer to [**[]ChangeEventCustomAttributesImpactedResourcesItems**](ChangeEventCustomAttributesImpactedResourcesItems.md) | A list of resources impacted by this change. It is recommended to provide an impacted resource to display the change event at the correct location. Only resources of type &#x60;service&#x60; are supported. Maximum of 100 impacted resources allowed. | [optional] 
**NewValue** | Pointer to **map[string]map[string]interface{}** | Free form JSON object representing the new state of the changed resource. | [optional] 
**PrevValue** | Pointer to **map[string]map[string]interface{}** | Free form JSON object representing the previous state of the changed resource. | [optional] 
**Custom** | Pointer to **map[string]map[string]interface{}** | Free form JSON object for arbitrary data. Supports up to 100 properties per object and a maximum nesting depth of 10 levels. | [optional] 
**Links** | Pointer to [**[]AlertEventCustomAttributesLinksItems**](AlertEventCustomAttributesLinksItems.md) | The links related to the event. Maximum of 20 links allowed. | [optional] 
**Priority** | Pointer to [**AlertEventCustomAttributesPriority**](AlertEventCustomAttributesPriority.md) |  | [optional] [default to PRIORITY_FIVE]
**Status** | [**AlertEventCustomAttributesStatus**](AlertEventCustomAttributesStatus.md) |  | 

## Methods

### NewEventPayloadAttributes

`func NewEventPayloadAttributes(changedResource ChangeEventCustomAttributesChangedResource, status AlertEventCustomAttributesStatus, ) *EventPayloadAttributes`

NewEventPayloadAttributes instantiates a new EventPayloadAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEventPayloadAttributesWithDefaults

`func NewEventPayloadAttributesWithDefaults() *EventPayloadAttributes`

NewEventPayloadAttributesWithDefaults instantiates a new EventPayloadAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAuthor

`func (o *EventPayloadAttributes) GetAuthor() ChangeEventCustomAttributesAuthor`

GetAuthor returns the Author field if non-nil, zero value otherwise.

### GetAuthorOk

`func (o *EventPayloadAttributes) GetAuthorOk() (*ChangeEventCustomAttributesAuthor, bool)`

GetAuthorOk returns a tuple with the Author field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthor

`func (o *EventPayloadAttributes) SetAuthor(v ChangeEventCustomAttributesAuthor)`

SetAuthor sets Author field to given value.

### HasAuthor

`func (o *EventPayloadAttributes) HasAuthor() bool`

HasAuthor returns a boolean if a field has been set.

### GetChangeMetadata

`func (o *EventPayloadAttributes) GetChangeMetadata() map[string]map[string]interface{}`

GetChangeMetadata returns the ChangeMetadata field if non-nil, zero value otherwise.

### GetChangeMetadataOk

`func (o *EventPayloadAttributes) GetChangeMetadataOk() (*map[string]map[string]interface{}, bool)`

GetChangeMetadataOk returns a tuple with the ChangeMetadata field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChangeMetadata

`func (o *EventPayloadAttributes) SetChangeMetadata(v map[string]map[string]interface{})`

SetChangeMetadata sets ChangeMetadata field to given value.

### HasChangeMetadata

`func (o *EventPayloadAttributes) HasChangeMetadata() bool`

HasChangeMetadata returns a boolean if a field has been set.

### GetChangedResource

`func (o *EventPayloadAttributes) GetChangedResource() ChangeEventCustomAttributesChangedResource`

GetChangedResource returns the ChangedResource field if non-nil, zero value otherwise.

### GetChangedResourceOk

`func (o *EventPayloadAttributes) GetChangedResourceOk() (*ChangeEventCustomAttributesChangedResource, bool)`

GetChangedResourceOk returns a tuple with the ChangedResource field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChangedResource

`func (o *EventPayloadAttributes) SetChangedResource(v ChangeEventCustomAttributesChangedResource)`

SetChangedResource sets ChangedResource field to given value.


### GetImpactedResources

`func (o *EventPayloadAttributes) GetImpactedResources() []ChangeEventCustomAttributesImpactedResourcesItems`

GetImpactedResources returns the ImpactedResources field if non-nil, zero value otherwise.

### GetImpactedResourcesOk

`func (o *EventPayloadAttributes) GetImpactedResourcesOk() (*[]ChangeEventCustomAttributesImpactedResourcesItems, bool)`

GetImpactedResourcesOk returns a tuple with the ImpactedResources field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetImpactedResources

`func (o *EventPayloadAttributes) SetImpactedResources(v []ChangeEventCustomAttributesImpactedResourcesItems)`

SetImpactedResources sets ImpactedResources field to given value.

### HasImpactedResources

`func (o *EventPayloadAttributes) HasImpactedResources() bool`

HasImpactedResources returns a boolean if a field has been set.

### GetNewValue

`func (o *EventPayloadAttributes) GetNewValue() map[string]map[string]interface{}`

GetNewValue returns the NewValue field if non-nil, zero value otherwise.

### GetNewValueOk

`func (o *EventPayloadAttributes) GetNewValueOk() (*map[string]map[string]interface{}, bool)`

GetNewValueOk returns a tuple with the NewValue field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNewValue

`func (o *EventPayloadAttributes) SetNewValue(v map[string]map[string]interface{})`

SetNewValue sets NewValue field to given value.

### HasNewValue

`func (o *EventPayloadAttributes) HasNewValue() bool`

HasNewValue returns a boolean if a field has been set.

### GetPrevValue

`func (o *EventPayloadAttributes) GetPrevValue() map[string]map[string]interface{}`

GetPrevValue returns the PrevValue field if non-nil, zero value otherwise.

### GetPrevValueOk

`func (o *EventPayloadAttributes) GetPrevValueOk() (*map[string]map[string]interface{}, bool)`

GetPrevValueOk returns a tuple with the PrevValue field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrevValue

`func (o *EventPayloadAttributes) SetPrevValue(v map[string]map[string]interface{})`

SetPrevValue sets PrevValue field to given value.

### HasPrevValue

`func (o *EventPayloadAttributes) HasPrevValue() bool`

HasPrevValue returns a boolean if a field has been set.

### GetCustom

`func (o *EventPayloadAttributes) GetCustom() map[string]map[string]interface{}`

GetCustom returns the Custom field if non-nil, zero value otherwise.

### GetCustomOk

`func (o *EventPayloadAttributes) GetCustomOk() (*map[string]map[string]interface{}, bool)`

GetCustomOk returns a tuple with the Custom field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustom

`func (o *EventPayloadAttributes) SetCustom(v map[string]map[string]interface{})`

SetCustom sets Custom field to given value.

### HasCustom

`func (o *EventPayloadAttributes) HasCustom() bool`

HasCustom returns a boolean if a field has been set.

### GetLinks

`func (o *EventPayloadAttributes) GetLinks() []AlertEventCustomAttributesLinksItems`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *EventPayloadAttributes) GetLinksOk() (*[]AlertEventCustomAttributesLinksItems, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *EventPayloadAttributes) SetLinks(v []AlertEventCustomAttributesLinksItems)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *EventPayloadAttributes) HasLinks() bool`

HasLinks returns a boolean if a field has been set.

### GetPriority

`func (o *EventPayloadAttributes) GetPriority() AlertEventCustomAttributesPriority`

GetPriority returns the Priority field if non-nil, zero value otherwise.

### GetPriorityOk

`func (o *EventPayloadAttributes) GetPriorityOk() (*AlertEventCustomAttributesPriority, bool)`

GetPriorityOk returns a tuple with the Priority field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPriority

`func (o *EventPayloadAttributes) SetPriority(v AlertEventCustomAttributesPriority)`

SetPriority sets Priority field to given value.

### HasPriority

`func (o *EventPayloadAttributes) HasPriority() bool`

HasPriority returns a boolean if a field has been set.

### GetStatus

`func (o *EventPayloadAttributes) GetStatus() AlertEventCustomAttributesStatus`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *EventPayloadAttributes) GetStatusOk() (*AlertEventCustomAttributesStatus, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *EventPayloadAttributes) SetStatus(v AlertEventCustomAttributesStatus)`

SetStatus sets Status field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


