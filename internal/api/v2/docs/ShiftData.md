# ShiftData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**ShiftDataAttributes**](ShiftDataAttributes.md) |  | [optional] 
**Id** | Pointer to **string** | The &#x60;ShiftData&#x60; &#x60;id&#x60;. | [optional] 
**Relationships** | Pointer to [**ShiftDataRelationships**](ShiftDataRelationships.md) |  | [optional] 
**Type** | [**ShiftDataType**](ShiftDataType.md) |  | [default to SHIFTS]

## Methods

### NewShiftData

`func NewShiftData(type_ ShiftDataType, ) *ShiftData`

NewShiftData instantiates a new ShiftData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewShiftDataWithDefaults

`func NewShiftDataWithDefaults() *ShiftData`

NewShiftDataWithDefaults instantiates a new ShiftData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *ShiftData) GetAttributes() ShiftDataAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *ShiftData) GetAttributesOk() (*ShiftDataAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *ShiftData) SetAttributes(v ShiftDataAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *ShiftData) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *ShiftData) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ShiftData) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ShiftData) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *ShiftData) HasId() bool`

HasId returns a boolean if a field has been set.

### GetRelationships

`func (o *ShiftData) GetRelationships() ShiftDataRelationships`

GetRelationships returns the Relationships field if non-nil, zero value otherwise.

### GetRelationshipsOk

`func (o *ShiftData) GetRelationshipsOk() (*ShiftDataRelationships, bool)`

GetRelationshipsOk returns a tuple with the Relationships field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRelationships

`func (o *ShiftData) SetRelationships(v ShiftDataRelationships)`

SetRelationships sets Relationships field to given value.

### HasRelationships

`func (o *ShiftData) HasRelationships() bool`

HasRelationships returns a boolean if a field has been set.

### GetType

`func (o *ShiftData) GetType() ShiftDataType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ShiftData) GetTypeOk() (*ShiftDataType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ShiftData) SetType(v ShiftDataType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


