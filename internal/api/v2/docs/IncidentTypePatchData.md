# IncidentTypePatchData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | [**IncidentTypeUpdateAttributes**](IncidentTypeUpdateAttributes.md) |  | 
**Id** | **string** | The incident type&#39;s ID. | 
**Type** | [**IncidentTypeType**](IncidentTypeType.md) |  | [default to INCIDENT_TYPES]

## Methods

### NewIncidentTypePatchData

`func NewIncidentTypePatchData(attributes IncidentTypeUpdateAttributes, id string, type_ IncidentTypeType, ) *IncidentTypePatchData`

NewIncidentTypePatchData instantiates a new IncidentTypePatchData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewIncidentTypePatchDataWithDefaults

`func NewIncidentTypePatchDataWithDefaults() *IncidentTypePatchData`

NewIncidentTypePatchDataWithDefaults instantiates a new IncidentTypePatchData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *IncidentTypePatchData) GetAttributes() IncidentTypeUpdateAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *IncidentTypePatchData) GetAttributesOk() (*IncidentTypeUpdateAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *IncidentTypePatchData) SetAttributes(v IncidentTypeUpdateAttributes)`

SetAttributes sets Attributes field to given value.


### GetId

`func (o *IncidentTypePatchData) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *IncidentTypePatchData) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *IncidentTypePatchData) SetId(v string)`

SetId sets Id field to given value.


### GetType

`func (o *IncidentTypePatchData) GetType() IncidentTypeType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *IncidentTypePatchData) GetTypeOk() (*IncidentTypeType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *IncidentTypePatchData) SetType(v IncidentTypeType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


