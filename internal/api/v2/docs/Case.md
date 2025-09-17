# Case

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | [**CaseAttributes**](CaseAttributes.md) |  | 
**Id** | **string** | Case&#39;s identifier | 
**Relationships** | Pointer to [**CaseRelationships**](CaseRelationships.md) |  | [optional] 
**Type** | [**CaseResourceType**](CaseResourceType.md) |  | [default to CASE]

## Methods

### NewCase

`func NewCase(attributes CaseAttributes, id string, type_ CaseResourceType, ) *Case`

NewCase instantiates a new Case object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCaseWithDefaults

`func NewCaseWithDefaults() *Case`

NewCaseWithDefaults instantiates a new Case object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *Case) GetAttributes() CaseAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *Case) GetAttributesOk() (*CaseAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *Case) SetAttributes(v CaseAttributes)`

SetAttributes sets Attributes field to given value.


### GetId

`func (o *Case) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *Case) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *Case) SetId(v string)`

SetId sets Id field to given value.


### GetRelationships

`func (o *Case) GetRelationships() CaseRelationships`

GetRelationships returns the Relationships field if non-nil, zero value otherwise.

### GetRelationshipsOk

`func (o *Case) GetRelationshipsOk() (*CaseRelationships, bool)`

GetRelationshipsOk returns a tuple with the Relationships field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRelationships

`func (o *Case) SetRelationships(v CaseRelationships)`

SetRelationships sets Relationships field to given value.

### HasRelationships

`func (o *Case) HasRelationships() bool`

HasRelationships returns a boolean if a field has been set.

### GetType

`func (o *Case) GetType() CaseResourceType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *Case) GetTypeOk() (*CaseResourceType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *Case) SetType(v CaseResourceType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


