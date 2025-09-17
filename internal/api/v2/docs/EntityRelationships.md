# EntityRelationships

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Incidents** | Pointer to [**EntityToIncidents**](EntityToIncidents.md) |  | [optional] 
**Oncall** | Pointer to [**EntityToOncalls**](EntityToOncalls.md) |  | [optional] 
**RawSchema** | Pointer to [**EntityToRawSchema**](EntityToRawSchema.md) |  | [optional] 
**RelatedEntities** | Pointer to [**EntityToRelatedEntities**](EntityToRelatedEntities.md) |  | [optional] 
**Schema** | Pointer to [**EntityToSchema**](EntityToSchema.md) |  | [optional] 

## Methods

### NewEntityRelationships

`func NewEntityRelationships() *EntityRelationships`

NewEntityRelationships instantiates a new EntityRelationships object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEntityRelationshipsWithDefaults

`func NewEntityRelationshipsWithDefaults() *EntityRelationships`

NewEntityRelationshipsWithDefaults instantiates a new EntityRelationships object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetIncidents

`func (o *EntityRelationships) GetIncidents() EntityToIncidents`

GetIncidents returns the Incidents field if non-nil, zero value otherwise.

### GetIncidentsOk

`func (o *EntityRelationships) GetIncidentsOk() (*EntityToIncidents, bool)`

GetIncidentsOk returns a tuple with the Incidents field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIncidents

`func (o *EntityRelationships) SetIncidents(v EntityToIncidents)`

SetIncidents sets Incidents field to given value.

### HasIncidents

`func (o *EntityRelationships) HasIncidents() bool`

HasIncidents returns a boolean if a field has been set.

### GetOncall

`func (o *EntityRelationships) GetOncall() EntityToOncalls`

GetOncall returns the Oncall field if non-nil, zero value otherwise.

### GetOncallOk

`func (o *EntityRelationships) GetOncallOk() (*EntityToOncalls, bool)`

GetOncallOk returns a tuple with the Oncall field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOncall

`func (o *EntityRelationships) SetOncall(v EntityToOncalls)`

SetOncall sets Oncall field to given value.

### HasOncall

`func (o *EntityRelationships) HasOncall() bool`

HasOncall returns a boolean if a field has been set.

### GetRawSchema

`func (o *EntityRelationships) GetRawSchema() EntityToRawSchema`

GetRawSchema returns the RawSchema field if non-nil, zero value otherwise.

### GetRawSchemaOk

`func (o *EntityRelationships) GetRawSchemaOk() (*EntityToRawSchema, bool)`

GetRawSchemaOk returns a tuple with the RawSchema field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRawSchema

`func (o *EntityRelationships) SetRawSchema(v EntityToRawSchema)`

SetRawSchema sets RawSchema field to given value.

### HasRawSchema

`func (o *EntityRelationships) HasRawSchema() bool`

HasRawSchema returns a boolean if a field has been set.

### GetRelatedEntities

`func (o *EntityRelationships) GetRelatedEntities() EntityToRelatedEntities`

GetRelatedEntities returns the RelatedEntities field if non-nil, zero value otherwise.

### GetRelatedEntitiesOk

`func (o *EntityRelationships) GetRelatedEntitiesOk() (*EntityToRelatedEntities, bool)`

GetRelatedEntitiesOk returns a tuple with the RelatedEntities field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRelatedEntities

`func (o *EntityRelationships) SetRelatedEntities(v EntityToRelatedEntities)`

SetRelatedEntities sets RelatedEntities field to given value.

### HasRelatedEntities

`func (o *EntityRelationships) HasRelatedEntities() bool`

HasRelatedEntities returns a boolean if a field has been set.

### GetSchema

`func (o *EntityRelationships) GetSchema() EntityToSchema`

GetSchema returns the Schema field if non-nil, zero value otherwise.

### GetSchemaOk

`func (o *EntityRelationships) GetSchemaOk() (*EntityToSchema, bool)`

GetSchemaOk returns a tuple with the Schema field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSchema

`func (o *EntityRelationships) SetSchema(v EntityToSchema)`

SetSchema sets Schema field to given value.

### HasSchema

`func (o *EntityRelationships) HasSchema() bool`

HasSchema returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


