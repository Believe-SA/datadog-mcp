# IncidentTypeObject

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**IncidentTypeAttributes**](IncidentTypeAttributes.md) |  | [optional] 
**Id** | **string** | The incident type&#39;s ID. | 
**Type** | [**IncidentTypeType**](IncidentTypeType.md) |  | [default to INCIDENT_TYPES]

## Methods

### NewIncidentTypeObject

`func NewIncidentTypeObject(id string, type_ IncidentTypeType, ) *IncidentTypeObject`

NewIncidentTypeObject instantiates a new IncidentTypeObject object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewIncidentTypeObjectWithDefaults

`func NewIncidentTypeObjectWithDefaults() *IncidentTypeObject`

NewIncidentTypeObjectWithDefaults instantiates a new IncidentTypeObject object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *IncidentTypeObject) GetAttributes() IncidentTypeAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *IncidentTypeObject) GetAttributesOk() (*IncidentTypeAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *IncidentTypeObject) SetAttributes(v IncidentTypeAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *IncidentTypeObject) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *IncidentTypeObject) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *IncidentTypeObject) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *IncidentTypeObject) SetId(v string)`

SetId sets Id field to given value.


### GetType

`func (o *IncidentTypeObject) GetType() IncidentTypeType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *IncidentTypeObject) GetTypeOk() (*IncidentTypeType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *IncidentTypeObject) SetType(v IncidentTypeType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


