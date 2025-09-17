# RelationshipToRuleDataObject

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** | The unique ID for a scorecard. | [optional] 
**Type** | Pointer to [**ScorecardType**](ScorecardType.md) |  | [optional] [default to SCORECARD]

## Methods

### NewRelationshipToRuleDataObject

`func NewRelationshipToRuleDataObject() *RelationshipToRuleDataObject`

NewRelationshipToRuleDataObject instantiates a new RelationshipToRuleDataObject object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRelationshipToRuleDataObjectWithDefaults

`func NewRelationshipToRuleDataObjectWithDefaults() *RelationshipToRuleDataObject`

NewRelationshipToRuleDataObjectWithDefaults instantiates a new RelationshipToRuleDataObject object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *RelationshipToRuleDataObject) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *RelationshipToRuleDataObject) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *RelationshipToRuleDataObject) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *RelationshipToRuleDataObject) HasId() bool`

HasId returns a boolean if a field has been set.

### GetType

`func (o *RelationshipToRuleDataObject) GetType() ScorecardType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *RelationshipToRuleDataObject) GetTypeOk() (*ScorecardType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *RelationshipToRuleDataObject) SetType(v ScorecardType)`

SetType sets Type field to given value.

### HasType

`func (o *RelationshipToRuleDataObject) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


