# TeamReference

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**TeamReferenceAttributes**](TeamReferenceAttributes.md) |  | [optional] 
**Id** | Pointer to **string** | The team&#39;s unique identifier. | [optional] 
**Type** | [**TeamReferenceType**](TeamReferenceType.md) |  | [default to TEAMS]

## Methods

### NewTeamReference

`func NewTeamReference(type_ TeamReferenceType, ) *TeamReference`

NewTeamReference instantiates a new TeamReference object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTeamReferenceWithDefaults

`func NewTeamReferenceWithDefaults() *TeamReference`

NewTeamReferenceWithDefaults instantiates a new TeamReference object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *TeamReference) GetAttributes() TeamReferenceAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *TeamReference) GetAttributesOk() (*TeamReferenceAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *TeamReference) SetAttributes(v TeamReferenceAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *TeamReference) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *TeamReference) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *TeamReference) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *TeamReference) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *TeamReference) HasId() bool`

HasId returns a boolean if a field has been set.

### GetType

`func (o *TeamReference) GetType() TeamReferenceType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *TeamReference) GetTypeOk() (*TeamReferenceType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *TeamReference) SetType(v TeamReferenceType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


