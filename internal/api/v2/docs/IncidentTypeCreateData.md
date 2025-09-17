# IncidentTypeCreateData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | [**IncidentTypeAttributes**](IncidentTypeAttributes.md) |  | 
**Type** | [**IncidentTypeType**](IncidentTypeType.md) |  | [default to INCIDENT_TYPES]

## Methods

### NewIncidentTypeCreateData

`func NewIncidentTypeCreateData(attributes IncidentTypeAttributes, type_ IncidentTypeType, ) *IncidentTypeCreateData`

NewIncidentTypeCreateData instantiates a new IncidentTypeCreateData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewIncidentTypeCreateDataWithDefaults

`func NewIncidentTypeCreateDataWithDefaults() *IncidentTypeCreateData`

NewIncidentTypeCreateDataWithDefaults instantiates a new IncidentTypeCreateData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *IncidentTypeCreateData) GetAttributes() IncidentTypeAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *IncidentTypeCreateData) GetAttributesOk() (*IncidentTypeAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *IncidentTypeCreateData) SetAttributes(v IncidentTypeAttributes)`

SetAttributes sets Attributes field to given value.


### GetType

`func (o *IncidentTypeCreateData) GetType() IncidentTypeType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *IncidentTypeCreateData) GetTypeOk() (*IncidentTypeType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *IncidentTypeCreateData) SetType(v IncidentTypeType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


