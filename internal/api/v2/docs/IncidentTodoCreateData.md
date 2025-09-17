# IncidentTodoCreateData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | [**IncidentTodoAttributes**](IncidentTodoAttributes.md) |  | 
**Type** | [**IncidentTodoType**](IncidentTodoType.md) |  | [default to INCIDENT_TODOS]

## Methods

### NewIncidentTodoCreateData

`func NewIncidentTodoCreateData(attributes IncidentTodoAttributes, type_ IncidentTodoType, ) *IncidentTodoCreateData`

NewIncidentTodoCreateData instantiates a new IncidentTodoCreateData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewIncidentTodoCreateDataWithDefaults

`func NewIncidentTodoCreateDataWithDefaults() *IncidentTodoCreateData`

NewIncidentTodoCreateDataWithDefaults instantiates a new IncidentTodoCreateData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *IncidentTodoCreateData) GetAttributes() IncidentTodoAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *IncidentTodoCreateData) GetAttributesOk() (*IncidentTodoAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *IncidentTodoCreateData) SetAttributes(v IncidentTodoAttributes)`

SetAttributes sets Attributes field to given value.


### GetType

`func (o *IncidentTodoCreateData) GetType() IncidentTodoType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *IncidentTodoCreateData) GetTypeOk() (*IncidentTodoType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *IncidentTodoCreateData) SetType(v IncidentTodoType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


