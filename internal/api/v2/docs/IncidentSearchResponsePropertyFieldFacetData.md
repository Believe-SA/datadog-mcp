# IncidentSearchResponsePropertyFieldFacetData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Aggregates** | Pointer to [**IncidentSearchResponseNumericFacetDataAggregates**](IncidentSearchResponseNumericFacetDataAggregates.md) |  | [optional] 
**Facets** | [**[]IncidentSearchResponseFieldFacetData**](IncidentSearchResponseFieldFacetData.md) | Facet data for the property field of an incident. | 
**Name** | **string** | Name of the incident property field. | 

## Methods

### NewIncidentSearchResponsePropertyFieldFacetData

`func NewIncidentSearchResponsePropertyFieldFacetData(facets []IncidentSearchResponseFieldFacetData, name string, ) *IncidentSearchResponsePropertyFieldFacetData`

NewIncidentSearchResponsePropertyFieldFacetData instantiates a new IncidentSearchResponsePropertyFieldFacetData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewIncidentSearchResponsePropertyFieldFacetDataWithDefaults

`func NewIncidentSearchResponsePropertyFieldFacetDataWithDefaults() *IncidentSearchResponsePropertyFieldFacetData`

NewIncidentSearchResponsePropertyFieldFacetDataWithDefaults instantiates a new IncidentSearchResponsePropertyFieldFacetData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAggregates

`func (o *IncidentSearchResponsePropertyFieldFacetData) GetAggregates() IncidentSearchResponseNumericFacetDataAggregates`

GetAggregates returns the Aggregates field if non-nil, zero value otherwise.

### GetAggregatesOk

`func (o *IncidentSearchResponsePropertyFieldFacetData) GetAggregatesOk() (*IncidentSearchResponseNumericFacetDataAggregates, bool)`

GetAggregatesOk returns a tuple with the Aggregates field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAggregates

`func (o *IncidentSearchResponsePropertyFieldFacetData) SetAggregates(v IncidentSearchResponseNumericFacetDataAggregates)`

SetAggregates sets Aggregates field to given value.

### HasAggregates

`func (o *IncidentSearchResponsePropertyFieldFacetData) HasAggregates() bool`

HasAggregates returns a boolean if a field has been set.

### GetFacets

`func (o *IncidentSearchResponsePropertyFieldFacetData) GetFacets() []IncidentSearchResponseFieldFacetData`

GetFacets returns the Facets field if non-nil, zero value otherwise.

### GetFacetsOk

`func (o *IncidentSearchResponsePropertyFieldFacetData) GetFacetsOk() (*[]IncidentSearchResponseFieldFacetData, bool)`

GetFacetsOk returns a tuple with the Facets field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFacets

`func (o *IncidentSearchResponsePropertyFieldFacetData) SetFacets(v []IncidentSearchResponseFieldFacetData)`

SetFacets sets Facets field to given value.


### GetName

`func (o *IncidentSearchResponsePropertyFieldFacetData) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *IncidentSearchResponsePropertyFieldFacetData) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *IncidentSearchResponsePropertyFieldFacetData) SetName(v string)`

SetName sets Name field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


