# ScheduleDataRelationships

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Layers** | Pointer to [**ScheduleDataRelationshipsLayers**](ScheduleDataRelationshipsLayers.md) |  | [optional] 
**Teams** | Pointer to [**DataRelationshipsTeams**](DataRelationshipsTeams.md) |  | [optional] 

## Methods

### NewScheduleDataRelationships

`func NewScheduleDataRelationships() *ScheduleDataRelationships`

NewScheduleDataRelationships instantiates a new ScheduleDataRelationships object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewScheduleDataRelationshipsWithDefaults

`func NewScheduleDataRelationshipsWithDefaults() *ScheduleDataRelationships`

NewScheduleDataRelationshipsWithDefaults instantiates a new ScheduleDataRelationships object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetLayers

`func (o *ScheduleDataRelationships) GetLayers() ScheduleDataRelationshipsLayers`

GetLayers returns the Layers field if non-nil, zero value otherwise.

### GetLayersOk

`func (o *ScheduleDataRelationships) GetLayersOk() (*ScheduleDataRelationshipsLayers, bool)`

GetLayersOk returns a tuple with the Layers field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLayers

`func (o *ScheduleDataRelationships) SetLayers(v ScheduleDataRelationshipsLayers)`

SetLayers sets Layers field to given value.

### HasLayers

`func (o *ScheduleDataRelationships) HasLayers() bool`

HasLayers returns a boolean if a field has been set.

### GetTeams

`func (o *ScheduleDataRelationships) GetTeams() DataRelationshipsTeams`

GetTeams returns the Teams field if non-nil, zero value otherwise.

### GetTeamsOk

`func (o *ScheduleDataRelationships) GetTeamsOk() (*DataRelationshipsTeams, bool)`

GetTeamsOk returns a tuple with the Teams field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTeams

`func (o *ScheduleDataRelationships) SetTeams(v DataRelationshipsTeams)`

SetTeams sets Teams field to given value.

### HasTeams

`func (o *ScheduleDataRelationships) HasTeams() bool`

HasTeams returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


