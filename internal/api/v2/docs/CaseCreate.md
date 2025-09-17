# CaseCreate

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | [**CaseCreateAttributes**](CaseCreateAttributes.md) |  | 
**Relationships** | Pointer to [**CaseCreateRelationships**](CaseCreateRelationships.md) |  | [optional] 
**Type** | [**CaseResourceType**](CaseResourceType.md) |  | [default to CASE]

## Methods

### NewCaseCreate

`func NewCaseCreate(attributes CaseCreateAttributes, type_ CaseResourceType, ) *CaseCreate`

NewCaseCreate instantiates a new CaseCreate object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCaseCreateWithDefaults

`func NewCaseCreateWithDefaults() *CaseCreate`

NewCaseCreateWithDefaults instantiates a new CaseCreate object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *CaseCreate) GetAttributes() CaseCreateAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *CaseCreate) GetAttributesOk() (*CaseCreateAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *CaseCreate) SetAttributes(v CaseCreateAttributes)`

SetAttributes sets Attributes field to given value.


### GetRelationships

`func (o *CaseCreate) GetRelationships() CaseCreateRelationships`

GetRelationships returns the Relationships field if non-nil, zero value otherwise.

### GetRelationshipsOk

`func (o *CaseCreate) GetRelationshipsOk() (*CaseCreateRelationships, bool)`

GetRelationshipsOk returns a tuple with the Relationships field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRelationships

`func (o *CaseCreate) SetRelationships(v CaseCreateRelationships)`

SetRelationships sets Relationships field to given value.

### HasRelationships

`func (o *CaseCreate) HasRelationships() bool`

HasRelationships returns a boolean if a field has been set.

### GetType

`func (o *CaseCreate) GetType() CaseResourceType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *CaseCreate) GetTypeOk() (*CaseResourceType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *CaseCreate) SetType(v CaseResourceType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


