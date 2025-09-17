# IncidentSearchResponseAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Facets** | [**IncidentSearchResponseFacetsData**](IncidentSearchResponseFacetsData.md) |  | 
**Incidents** | [**[]IncidentSearchResponseIncidentsData**](IncidentSearchResponseIncidentsData.md) | Incidents returned by the search. | 
**Total** | **int32** | Number of incidents returned by the search. | 

## Methods

### NewIncidentSearchResponseAttributes

`func NewIncidentSearchResponseAttributes(facets IncidentSearchResponseFacetsData, incidents []IncidentSearchResponseIncidentsData, total int32, ) *IncidentSearchResponseAttributes`

NewIncidentSearchResponseAttributes instantiates a new IncidentSearchResponseAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewIncidentSearchResponseAttributesWithDefaults

`func NewIncidentSearchResponseAttributesWithDefaults() *IncidentSearchResponseAttributes`

NewIncidentSearchResponseAttributesWithDefaults instantiates a new IncidentSearchResponseAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetFacets

`func (o *IncidentSearchResponseAttributes) GetFacets() IncidentSearchResponseFacetsData`

GetFacets returns the Facets field if non-nil, zero value otherwise.

### GetFacetsOk

`func (o *IncidentSearchResponseAttributes) GetFacetsOk() (*IncidentSearchResponseFacetsData, bool)`

GetFacetsOk returns a tuple with the Facets field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFacets

`func (o *IncidentSearchResponseAttributes) SetFacets(v IncidentSearchResponseFacetsData)`

SetFacets sets Facets field to given value.


### GetIncidents

`func (o *IncidentSearchResponseAttributes) GetIncidents() []IncidentSearchResponseIncidentsData`

GetIncidents returns the Incidents field if non-nil, zero value otherwise.

### GetIncidentsOk

`func (o *IncidentSearchResponseAttributes) GetIncidentsOk() (*[]IncidentSearchResponseIncidentsData, bool)`

GetIncidentsOk returns a tuple with the Incidents field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIncidents

`func (o *IncidentSearchResponseAttributes) SetIncidents(v []IncidentSearchResponseIncidentsData)`

SetIncidents sets Incidents field to given value.


### GetTotal

`func (o *IncidentSearchResponseAttributes) GetTotal() int32`

GetTotal returns the Total field if non-nil, zero value otherwise.

### GetTotalOk

`func (o *IncidentSearchResponseAttributes) GetTotalOk() (*int32, bool)`

GetTotalOk returns a tuple with the Total field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotal

`func (o *IncidentSearchResponseAttributes) SetTotal(v int32)`

SetTotal sets Total field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


