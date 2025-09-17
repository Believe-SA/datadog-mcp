# IncidentUserData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**IncidentUserAttributes**](IncidentUserAttributes.md) |  | [optional] 
**Id** | Pointer to **string** | ID of the user. | [optional] 
**Type** | Pointer to [**UsersType**](UsersType.md) |  | [optional] [default to USERS]

## Methods

### NewIncidentUserData

`func NewIncidentUserData() *IncidentUserData`

NewIncidentUserData instantiates a new IncidentUserData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewIncidentUserDataWithDefaults

`func NewIncidentUserDataWithDefaults() *IncidentUserData`

NewIncidentUserDataWithDefaults instantiates a new IncidentUserData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *IncidentUserData) GetAttributes() IncidentUserAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *IncidentUserData) GetAttributesOk() (*IncidentUserAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *IncidentUserData) SetAttributes(v IncidentUserAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *IncidentUserData) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *IncidentUserData) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *IncidentUserData) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *IncidentUserData) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *IncidentUserData) HasId() bool`

HasId returns a boolean if a field has been set.

### GetType

`func (o *IncidentUserData) GetType() UsersType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *IncidentUserData) GetTypeOk() (*UsersType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *IncidentUserData) SetType(v UsersType)`

SetType sets Type field to given value.

### HasType

`func (o *IncidentUserData) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


