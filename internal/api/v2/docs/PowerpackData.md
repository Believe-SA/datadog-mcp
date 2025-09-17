# PowerpackData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**PowerpackAttributes**](PowerpackAttributes.md) |  | [optional] 
**Id** | Pointer to **string** | ID of the powerpack. | [optional] 
**Relationships** | Pointer to [**PowerpackRelationships**](PowerpackRelationships.md) |  | [optional] 
**Type** | Pointer to **string** | Type of widget, must be powerpack. | [optional] 

## Methods

### NewPowerpackData

`func NewPowerpackData() *PowerpackData`

NewPowerpackData instantiates a new PowerpackData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPowerpackDataWithDefaults

`func NewPowerpackDataWithDefaults() *PowerpackData`

NewPowerpackDataWithDefaults instantiates a new PowerpackData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *PowerpackData) GetAttributes() PowerpackAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *PowerpackData) GetAttributesOk() (*PowerpackAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *PowerpackData) SetAttributes(v PowerpackAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *PowerpackData) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *PowerpackData) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *PowerpackData) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *PowerpackData) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *PowerpackData) HasId() bool`

HasId returns a boolean if a field has been set.

### GetRelationships

`func (o *PowerpackData) GetRelationships() PowerpackRelationships`

GetRelationships returns the Relationships field if non-nil, zero value otherwise.

### GetRelationshipsOk

`func (o *PowerpackData) GetRelationshipsOk() (*PowerpackRelationships, bool)`

GetRelationshipsOk returns a tuple with the Relationships field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRelationships

`func (o *PowerpackData) SetRelationships(v PowerpackRelationships)`

SetRelationships sets Relationships field to given value.

### HasRelationships

`func (o *PowerpackData) HasRelationships() bool`

HasRelationships returns a boolean if a field has been set.

### GetType

`func (o *PowerpackData) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *PowerpackData) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *PowerpackData) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *PowerpackData) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


