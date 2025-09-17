# EntityResponseIncludedIncident

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**EntityResponseIncludedRelatedIncidentAttributes**](EntityResponseIncludedRelatedIncidentAttributes.md) |  | [optional] 
**Id** | Pointer to **string** | Incident ID. | [optional] 
**Type** | Pointer to [**EntityResponseIncludedIncidentType**](EntityResponseIncludedIncidentType.md) |  | [optional] 

## Methods

### NewEntityResponseIncludedIncident

`func NewEntityResponseIncludedIncident() *EntityResponseIncludedIncident`

NewEntityResponseIncludedIncident instantiates a new EntityResponseIncludedIncident object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEntityResponseIncludedIncidentWithDefaults

`func NewEntityResponseIncludedIncidentWithDefaults() *EntityResponseIncludedIncident`

NewEntityResponseIncludedIncidentWithDefaults instantiates a new EntityResponseIncludedIncident object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *EntityResponseIncludedIncident) GetAttributes() EntityResponseIncludedRelatedIncidentAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *EntityResponseIncludedIncident) GetAttributesOk() (*EntityResponseIncludedRelatedIncidentAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *EntityResponseIncludedIncident) SetAttributes(v EntityResponseIncludedRelatedIncidentAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *EntityResponseIncludedIncident) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *EntityResponseIncludedIncident) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *EntityResponseIncludedIncident) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *EntityResponseIncludedIncident) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *EntityResponseIncludedIncident) HasId() bool`

HasId returns a boolean if a field has been set.

### GetType

`func (o *EntityResponseIncludedIncident) GetType() EntityResponseIncludedIncidentType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *EntityResponseIncludedIncident) GetTypeOk() (*EntityResponseIncludedIncidentType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *EntityResponseIncludedIncident) SetType(v EntityResponseIncludedIncidentType)`

SetType sets Type field to given value.

### HasType

`func (o *EntityResponseIncludedIncident) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


