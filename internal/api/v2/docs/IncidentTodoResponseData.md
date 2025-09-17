# IncidentTodoResponseData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**IncidentTodoAttributes**](IncidentTodoAttributes.md) |  | [optional] 
**Id** | **string** | The incident todo&#39;s ID. | 
**Relationships** | Pointer to [**IncidentTodoRelationships**](IncidentTodoRelationships.md) |  | [optional] 
**Type** | [**IncidentTodoType**](IncidentTodoType.md) |  | [default to INCIDENT_TODOS]

## Methods

### NewIncidentTodoResponseData

`func NewIncidentTodoResponseData(id string, type_ IncidentTodoType, ) *IncidentTodoResponseData`

NewIncidentTodoResponseData instantiates a new IncidentTodoResponseData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewIncidentTodoResponseDataWithDefaults

`func NewIncidentTodoResponseDataWithDefaults() *IncidentTodoResponseData`

NewIncidentTodoResponseDataWithDefaults instantiates a new IncidentTodoResponseData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *IncidentTodoResponseData) GetAttributes() IncidentTodoAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *IncidentTodoResponseData) GetAttributesOk() (*IncidentTodoAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *IncidentTodoResponseData) SetAttributes(v IncidentTodoAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *IncidentTodoResponseData) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *IncidentTodoResponseData) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *IncidentTodoResponseData) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *IncidentTodoResponseData) SetId(v string)`

SetId sets Id field to given value.


### GetRelationships

`func (o *IncidentTodoResponseData) GetRelationships() IncidentTodoRelationships`

GetRelationships returns the Relationships field if non-nil, zero value otherwise.

### GetRelationshipsOk

`func (o *IncidentTodoResponseData) GetRelationshipsOk() (*IncidentTodoRelationships, bool)`

GetRelationshipsOk returns a tuple with the Relationships field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRelationships

`func (o *IncidentTodoResponseData) SetRelationships(v IncidentTodoRelationships)`

SetRelationships sets Relationships field to given value.

### HasRelationships

`func (o *IncidentTodoResponseData) HasRelationships() bool`

HasRelationships returns a boolean if a field has been set.

### GetType

`func (o *IncidentTodoResponseData) GetType() IncidentTodoType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *IncidentTodoResponseData) GetTypeOk() (*IncidentTodoType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *IncidentTodoResponseData) SetType(v IncidentTodoType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


