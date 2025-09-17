# UpdateRuleResponseData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**RuleAttributes**](RuleAttributes.md) |  | [optional] 
**Id** | Pointer to **string** | The unique ID for a scorecard rule. | [optional] 
**Relationships** | Pointer to [**RelationshipToRule**](RelationshipToRule.md) |  | [optional] 
**Type** | Pointer to [**RuleType**](RuleType.md) |  | [optional] [default to RULE]

## Methods

### NewUpdateRuleResponseData

`func NewUpdateRuleResponseData() *UpdateRuleResponseData`

NewUpdateRuleResponseData instantiates a new UpdateRuleResponseData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUpdateRuleResponseDataWithDefaults

`func NewUpdateRuleResponseDataWithDefaults() *UpdateRuleResponseData`

NewUpdateRuleResponseDataWithDefaults instantiates a new UpdateRuleResponseData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *UpdateRuleResponseData) GetAttributes() RuleAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *UpdateRuleResponseData) GetAttributesOk() (*RuleAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *UpdateRuleResponseData) SetAttributes(v RuleAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *UpdateRuleResponseData) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *UpdateRuleResponseData) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *UpdateRuleResponseData) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *UpdateRuleResponseData) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *UpdateRuleResponseData) HasId() bool`

HasId returns a boolean if a field has been set.

### GetRelationships

`func (o *UpdateRuleResponseData) GetRelationships() RelationshipToRule`

GetRelationships returns the Relationships field if non-nil, zero value otherwise.

### GetRelationshipsOk

`func (o *UpdateRuleResponseData) GetRelationshipsOk() (*RelationshipToRule, bool)`

GetRelationshipsOk returns a tuple with the Relationships field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRelationships

`func (o *UpdateRuleResponseData) SetRelationships(v RelationshipToRule)`

SetRelationships sets Relationships field to given value.

### HasRelationships

`func (o *UpdateRuleResponseData) HasRelationships() bool`

HasRelationships returns a boolean if a field has been set.

### GetType

`func (o *UpdateRuleResponseData) GetType() RuleType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *UpdateRuleResponseData) GetTypeOk() (*RuleType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *UpdateRuleResponseData) SetType(v RuleType)`

SetType sets Type field to given value.

### HasType

`func (o *UpdateRuleResponseData) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


