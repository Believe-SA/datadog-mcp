# V2EventAttributesAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AggregationKey** | Pointer to **string** | Aggregation key of the event. | [optional] 
**Author** | Pointer to [**ChangeEventAttributesAuthor**](ChangeEventAttributesAuthor.md) |  | [optional] 
**ChangeMetadata** | Pointer to **map[string]interface{}** | JSON object of change metadata. | [optional] 
**ChangedResource** | Pointer to [**ChangeEventAttributesChangedResource**](ChangeEventAttributesChangedResource.md) |  | [optional] 
**Evt** | Pointer to [**EventSystemAttributes**](EventSystemAttributes.md) |  | [optional] 
**ImpactedResources** | Pointer to [**[]ChangeEventAttributesImpactedResourcesItem**](ChangeEventAttributesImpactedResourcesItem.md) | A list of resources impacted by this change. | [optional] 
**NewValue** | Pointer to **map[string]interface{}** | The new state of the changed resource. | [optional] 
**PrevValue** | Pointer to **map[string]interface{}** | The previous state of the changed resource. | [optional] 
**Service** | Pointer to **string** | Service that triggered the event. | [optional] 
**Timestamp** | Pointer to **int64** | POSIX timestamp of the event. | [optional] 
**Title** | Pointer to **string** | The title of the event. | [optional] 
**Custom** | Pointer to **map[string]interface{}** | JSON object of custom attributes. | [optional] 
**Links** | Pointer to [**[]AlertEventAttributesLinksItem**](AlertEventAttributesLinksItem.md) | The links related to the event. | [optional] 
**Priority** | Pointer to [**AlertEventAttributesPriority**](AlertEventAttributesPriority.md) |  | [optional] 
**Status** | Pointer to [**AlertEventAttributesStatus**](AlertEventAttributesStatus.md) |  | [optional] 

## Methods

### NewV2EventAttributesAttributes

`func NewV2EventAttributesAttributes() *V2EventAttributesAttributes`

NewV2EventAttributesAttributes instantiates a new V2EventAttributesAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewV2EventAttributesAttributesWithDefaults

`func NewV2EventAttributesAttributesWithDefaults() *V2EventAttributesAttributes`

NewV2EventAttributesAttributesWithDefaults instantiates a new V2EventAttributesAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAggregationKey

`func (o *V2EventAttributesAttributes) GetAggregationKey() string`

GetAggregationKey returns the AggregationKey field if non-nil, zero value otherwise.

### GetAggregationKeyOk

`func (o *V2EventAttributesAttributes) GetAggregationKeyOk() (*string, bool)`

GetAggregationKeyOk returns a tuple with the AggregationKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAggregationKey

`func (o *V2EventAttributesAttributes) SetAggregationKey(v string)`

SetAggregationKey sets AggregationKey field to given value.

### HasAggregationKey

`func (o *V2EventAttributesAttributes) HasAggregationKey() bool`

HasAggregationKey returns a boolean if a field has been set.

### GetAuthor

`func (o *V2EventAttributesAttributes) GetAuthor() ChangeEventAttributesAuthor`

GetAuthor returns the Author field if non-nil, zero value otherwise.

### GetAuthorOk

`func (o *V2EventAttributesAttributes) GetAuthorOk() (*ChangeEventAttributesAuthor, bool)`

GetAuthorOk returns a tuple with the Author field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthor

`func (o *V2EventAttributesAttributes) SetAuthor(v ChangeEventAttributesAuthor)`

SetAuthor sets Author field to given value.

### HasAuthor

`func (o *V2EventAttributesAttributes) HasAuthor() bool`

HasAuthor returns a boolean if a field has been set.

### GetChangeMetadata

`func (o *V2EventAttributesAttributes) GetChangeMetadata() map[string]interface{}`

GetChangeMetadata returns the ChangeMetadata field if non-nil, zero value otherwise.

### GetChangeMetadataOk

`func (o *V2EventAttributesAttributes) GetChangeMetadataOk() (*map[string]interface{}, bool)`

GetChangeMetadataOk returns a tuple with the ChangeMetadata field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChangeMetadata

`func (o *V2EventAttributesAttributes) SetChangeMetadata(v map[string]interface{})`

SetChangeMetadata sets ChangeMetadata field to given value.

### HasChangeMetadata

`func (o *V2EventAttributesAttributes) HasChangeMetadata() bool`

HasChangeMetadata returns a boolean if a field has been set.

### GetChangedResource

`func (o *V2EventAttributesAttributes) GetChangedResource() ChangeEventAttributesChangedResource`

GetChangedResource returns the ChangedResource field if non-nil, zero value otherwise.

### GetChangedResourceOk

`func (o *V2EventAttributesAttributes) GetChangedResourceOk() (*ChangeEventAttributesChangedResource, bool)`

GetChangedResourceOk returns a tuple with the ChangedResource field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChangedResource

`func (o *V2EventAttributesAttributes) SetChangedResource(v ChangeEventAttributesChangedResource)`

SetChangedResource sets ChangedResource field to given value.

### HasChangedResource

`func (o *V2EventAttributesAttributes) HasChangedResource() bool`

HasChangedResource returns a boolean if a field has been set.

### GetEvt

`func (o *V2EventAttributesAttributes) GetEvt() EventSystemAttributes`

GetEvt returns the Evt field if non-nil, zero value otherwise.

### GetEvtOk

`func (o *V2EventAttributesAttributes) GetEvtOk() (*EventSystemAttributes, bool)`

GetEvtOk returns a tuple with the Evt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEvt

`func (o *V2EventAttributesAttributes) SetEvt(v EventSystemAttributes)`

SetEvt sets Evt field to given value.

### HasEvt

`func (o *V2EventAttributesAttributes) HasEvt() bool`

HasEvt returns a boolean if a field has been set.

### GetImpactedResources

`func (o *V2EventAttributesAttributes) GetImpactedResources() []ChangeEventAttributesImpactedResourcesItem`

GetImpactedResources returns the ImpactedResources field if non-nil, zero value otherwise.

### GetImpactedResourcesOk

`func (o *V2EventAttributesAttributes) GetImpactedResourcesOk() (*[]ChangeEventAttributesImpactedResourcesItem, bool)`

GetImpactedResourcesOk returns a tuple with the ImpactedResources field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetImpactedResources

`func (o *V2EventAttributesAttributes) SetImpactedResources(v []ChangeEventAttributesImpactedResourcesItem)`

SetImpactedResources sets ImpactedResources field to given value.

### HasImpactedResources

`func (o *V2EventAttributesAttributes) HasImpactedResources() bool`

HasImpactedResources returns a boolean if a field has been set.

### GetNewValue

`func (o *V2EventAttributesAttributes) GetNewValue() map[string]interface{}`

GetNewValue returns the NewValue field if non-nil, zero value otherwise.

### GetNewValueOk

`func (o *V2EventAttributesAttributes) GetNewValueOk() (*map[string]interface{}, bool)`

GetNewValueOk returns a tuple with the NewValue field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNewValue

`func (o *V2EventAttributesAttributes) SetNewValue(v map[string]interface{})`

SetNewValue sets NewValue field to given value.

### HasNewValue

`func (o *V2EventAttributesAttributes) HasNewValue() bool`

HasNewValue returns a boolean if a field has been set.

### GetPrevValue

`func (o *V2EventAttributesAttributes) GetPrevValue() map[string]interface{}`

GetPrevValue returns the PrevValue field if non-nil, zero value otherwise.

### GetPrevValueOk

`func (o *V2EventAttributesAttributes) GetPrevValueOk() (*map[string]interface{}, bool)`

GetPrevValueOk returns a tuple with the PrevValue field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrevValue

`func (o *V2EventAttributesAttributes) SetPrevValue(v map[string]interface{})`

SetPrevValue sets PrevValue field to given value.

### HasPrevValue

`func (o *V2EventAttributesAttributes) HasPrevValue() bool`

HasPrevValue returns a boolean if a field has been set.

### GetService

`func (o *V2EventAttributesAttributes) GetService() string`

GetService returns the Service field if non-nil, zero value otherwise.

### GetServiceOk

`func (o *V2EventAttributesAttributes) GetServiceOk() (*string, bool)`

GetServiceOk returns a tuple with the Service field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetService

`func (o *V2EventAttributesAttributes) SetService(v string)`

SetService sets Service field to given value.

### HasService

`func (o *V2EventAttributesAttributes) HasService() bool`

HasService returns a boolean if a field has been set.

### GetTimestamp

`func (o *V2EventAttributesAttributes) GetTimestamp() int64`

GetTimestamp returns the Timestamp field if non-nil, zero value otherwise.

### GetTimestampOk

`func (o *V2EventAttributesAttributes) GetTimestampOk() (*int64, bool)`

GetTimestampOk returns a tuple with the Timestamp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimestamp

`func (o *V2EventAttributesAttributes) SetTimestamp(v int64)`

SetTimestamp sets Timestamp field to given value.

### HasTimestamp

`func (o *V2EventAttributesAttributes) HasTimestamp() bool`

HasTimestamp returns a boolean if a field has been set.

### GetTitle

`func (o *V2EventAttributesAttributes) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *V2EventAttributesAttributes) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *V2EventAttributesAttributes) SetTitle(v string)`

SetTitle sets Title field to given value.

### HasTitle

`func (o *V2EventAttributesAttributes) HasTitle() bool`

HasTitle returns a boolean if a field has been set.

### GetCustom

`func (o *V2EventAttributesAttributes) GetCustom() map[string]interface{}`

GetCustom returns the Custom field if non-nil, zero value otherwise.

### GetCustomOk

`func (o *V2EventAttributesAttributes) GetCustomOk() (*map[string]interface{}, bool)`

GetCustomOk returns a tuple with the Custom field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustom

`func (o *V2EventAttributesAttributes) SetCustom(v map[string]interface{})`

SetCustom sets Custom field to given value.

### HasCustom

`func (o *V2EventAttributesAttributes) HasCustom() bool`

HasCustom returns a boolean if a field has been set.

### GetLinks

`func (o *V2EventAttributesAttributes) GetLinks() []AlertEventAttributesLinksItem`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *V2EventAttributesAttributes) GetLinksOk() (*[]AlertEventAttributesLinksItem, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *V2EventAttributesAttributes) SetLinks(v []AlertEventAttributesLinksItem)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *V2EventAttributesAttributes) HasLinks() bool`

HasLinks returns a boolean if a field has been set.

### GetPriority

`func (o *V2EventAttributesAttributes) GetPriority() AlertEventAttributesPriority`

GetPriority returns the Priority field if non-nil, zero value otherwise.

### GetPriorityOk

`func (o *V2EventAttributesAttributes) GetPriorityOk() (*AlertEventAttributesPriority, bool)`

GetPriorityOk returns a tuple with the Priority field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPriority

`func (o *V2EventAttributesAttributes) SetPriority(v AlertEventAttributesPriority)`

SetPriority sets Priority field to given value.

### HasPriority

`func (o *V2EventAttributesAttributes) HasPriority() bool`

HasPriority returns a boolean if a field has been set.

### GetStatus

`func (o *V2EventAttributesAttributes) GetStatus() AlertEventAttributesStatus`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *V2EventAttributesAttributes) GetStatusOk() (*AlertEventAttributesStatus, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *V2EventAttributesAttributes) SetStatus(v AlertEventAttributesStatus)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *V2EventAttributesAttributes) HasStatus() bool`

HasStatus returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


