# ChangeEventAttributes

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

## Methods

### NewChangeEventAttributes

`func NewChangeEventAttributes() *ChangeEventAttributes`

NewChangeEventAttributes instantiates a new ChangeEventAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewChangeEventAttributesWithDefaults

`func NewChangeEventAttributesWithDefaults() *ChangeEventAttributes`

NewChangeEventAttributesWithDefaults instantiates a new ChangeEventAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAggregationKey

`func (o *ChangeEventAttributes) GetAggregationKey() string`

GetAggregationKey returns the AggregationKey field if non-nil, zero value otherwise.

### GetAggregationKeyOk

`func (o *ChangeEventAttributes) GetAggregationKeyOk() (*string, bool)`

GetAggregationKeyOk returns a tuple with the AggregationKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAggregationKey

`func (o *ChangeEventAttributes) SetAggregationKey(v string)`

SetAggregationKey sets AggregationKey field to given value.

### HasAggregationKey

`func (o *ChangeEventAttributes) HasAggregationKey() bool`

HasAggregationKey returns a boolean if a field has been set.

### GetAuthor

`func (o *ChangeEventAttributes) GetAuthor() ChangeEventAttributesAuthor`

GetAuthor returns the Author field if non-nil, zero value otherwise.

### GetAuthorOk

`func (o *ChangeEventAttributes) GetAuthorOk() (*ChangeEventAttributesAuthor, bool)`

GetAuthorOk returns a tuple with the Author field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthor

`func (o *ChangeEventAttributes) SetAuthor(v ChangeEventAttributesAuthor)`

SetAuthor sets Author field to given value.

### HasAuthor

`func (o *ChangeEventAttributes) HasAuthor() bool`

HasAuthor returns a boolean if a field has been set.

### GetChangeMetadata

`func (o *ChangeEventAttributes) GetChangeMetadata() map[string]interface{}`

GetChangeMetadata returns the ChangeMetadata field if non-nil, zero value otherwise.

### GetChangeMetadataOk

`func (o *ChangeEventAttributes) GetChangeMetadataOk() (*map[string]interface{}, bool)`

GetChangeMetadataOk returns a tuple with the ChangeMetadata field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChangeMetadata

`func (o *ChangeEventAttributes) SetChangeMetadata(v map[string]interface{})`

SetChangeMetadata sets ChangeMetadata field to given value.

### HasChangeMetadata

`func (o *ChangeEventAttributes) HasChangeMetadata() bool`

HasChangeMetadata returns a boolean if a field has been set.

### GetChangedResource

`func (o *ChangeEventAttributes) GetChangedResource() ChangeEventAttributesChangedResource`

GetChangedResource returns the ChangedResource field if non-nil, zero value otherwise.

### GetChangedResourceOk

`func (o *ChangeEventAttributes) GetChangedResourceOk() (*ChangeEventAttributesChangedResource, bool)`

GetChangedResourceOk returns a tuple with the ChangedResource field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChangedResource

`func (o *ChangeEventAttributes) SetChangedResource(v ChangeEventAttributesChangedResource)`

SetChangedResource sets ChangedResource field to given value.

### HasChangedResource

`func (o *ChangeEventAttributes) HasChangedResource() bool`

HasChangedResource returns a boolean if a field has been set.

### GetEvt

`func (o *ChangeEventAttributes) GetEvt() EventSystemAttributes`

GetEvt returns the Evt field if non-nil, zero value otherwise.

### GetEvtOk

`func (o *ChangeEventAttributes) GetEvtOk() (*EventSystemAttributes, bool)`

GetEvtOk returns a tuple with the Evt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEvt

`func (o *ChangeEventAttributes) SetEvt(v EventSystemAttributes)`

SetEvt sets Evt field to given value.

### HasEvt

`func (o *ChangeEventAttributes) HasEvt() bool`

HasEvt returns a boolean if a field has been set.

### GetImpactedResources

`func (o *ChangeEventAttributes) GetImpactedResources() []ChangeEventAttributesImpactedResourcesItem`

GetImpactedResources returns the ImpactedResources field if non-nil, zero value otherwise.

### GetImpactedResourcesOk

`func (o *ChangeEventAttributes) GetImpactedResourcesOk() (*[]ChangeEventAttributesImpactedResourcesItem, bool)`

GetImpactedResourcesOk returns a tuple with the ImpactedResources field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetImpactedResources

`func (o *ChangeEventAttributes) SetImpactedResources(v []ChangeEventAttributesImpactedResourcesItem)`

SetImpactedResources sets ImpactedResources field to given value.

### HasImpactedResources

`func (o *ChangeEventAttributes) HasImpactedResources() bool`

HasImpactedResources returns a boolean if a field has been set.

### GetNewValue

`func (o *ChangeEventAttributes) GetNewValue() map[string]interface{}`

GetNewValue returns the NewValue field if non-nil, zero value otherwise.

### GetNewValueOk

`func (o *ChangeEventAttributes) GetNewValueOk() (*map[string]interface{}, bool)`

GetNewValueOk returns a tuple with the NewValue field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNewValue

`func (o *ChangeEventAttributes) SetNewValue(v map[string]interface{})`

SetNewValue sets NewValue field to given value.

### HasNewValue

`func (o *ChangeEventAttributes) HasNewValue() bool`

HasNewValue returns a boolean if a field has been set.

### GetPrevValue

`func (o *ChangeEventAttributes) GetPrevValue() map[string]interface{}`

GetPrevValue returns the PrevValue field if non-nil, zero value otherwise.

### GetPrevValueOk

`func (o *ChangeEventAttributes) GetPrevValueOk() (*map[string]interface{}, bool)`

GetPrevValueOk returns a tuple with the PrevValue field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrevValue

`func (o *ChangeEventAttributes) SetPrevValue(v map[string]interface{})`

SetPrevValue sets PrevValue field to given value.

### HasPrevValue

`func (o *ChangeEventAttributes) HasPrevValue() bool`

HasPrevValue returns a boolean if a field has been set.

### GetService

`func (o *ChangeEventAttributes) GetService() string`

GetService returns the Service field if non-nil, zero value otherwise.

### GetServiceOk

`func (o *ChangeEventAttributes) GetServiceOk() (*string, bool)`

GetServiceOk returns a tuple with the Service field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetService

`func (o *ChangeEventAttributes) SetService(v string)`

SetService sets Service field to given value.

### HasService

`func (o *ChangeEventAttributes) HasService() bool`

HasService returns a boolean if a field has been set.

### GetTimestamp

`func (o *ChangeEventAttributes) GetTimestamp() int64`

GetTimestamp returns the Timestamp field if non-nil, zero value otherwise.

### GetTimestampOk

`func (o *ChangeEventAttributes) GetTimestampOk() (*int64, bool)`

GetTimestampOk returns a tuple with the Timestamp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimestamp

`func (o *ChangeEventAttributes) SetTimestamp(v int64)`

SetTimestamp sets Timestamp field to given value.

### HasTimestamp

`func (o *ChangeEventAttributes) HasTimestamp() bool`

HasTimestamp returns a boolean if a field has been set.

### GetTitle

`func (o *ChangeEventAttributes) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *ChangeEventAttributes) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *ChangeEventAttributes) SetTitle(v string)`

SetTitle sets Title field to given value.

### HasTitle

`func (o *ChangeEventAttributes) HasTitle() bool`

HasTitle returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


