# RoutingRule

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**RoutingRuleAttributes**](RoutingRuleAttributes.md) |  | [optional] 
**Id** | Pointer to **string** | Specifies the unique identifier of this routing rule. | [optional] 
**Relationships** | Pointer to [**RoutingRuleRelationships**](RoutingRuleRelationships.md) |  | [optional] 
**Type** | [**RoutingRuleType**](RoutingRuleType.md) |  | [default to TEAM_ROUTING_RULES]

## Methods

### NewRoutingRule

`func NewRoutingRule(type_ RoutingRuleType, ) *RoutingRule`

NewRoutingRule instantiates a new RoutingRule object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRoutingRuleWithDefaults

`func NewRoutingRuleWithDefaults() *RoutingRule`

NewRoutingRuleWithDefaults instantiates a new RoutingRule object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *RoutingRule) GetAttributes() RoutingRuleAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *RoutingRule) GetAttributesOk() (*RoutingRuleAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *RoutingRule) SetAttributes(v RoutingRuleAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *RoutingRule) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *RoutingRule) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *RoutingRule) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *RoutingRule) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *RoutingRule) HasId() bool`

HasId returns a boolean if a field has been set.

### GetRelationships

`func (o *RoutingRule) GetRelationships() RoutingRuleRelationships`

GetRelationships returns the Relationships field if non-nil, zero value otherwise.

### GetRelationshipsOk

`func (o *RoutingRule) GetRelationshipsOk() (*RoutingRuleRelationships, bool)`

GetRelationshipsOk returns a tuple with the Relationships field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRelationships

`func (o *RoutingRule) SetRelationships(v RoutingRuleRelationships)`

SetRelationships sets Relationships field to given value.

### HasRelationships

`func (o *RoutingRule) HasRelationships() bool`

HasRelationships returns a boolean if a field has been set.

### GetType

`func (o *RoutingRule) GetType() RoutingRuleType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *RoutingRule) GetTypeOk() (*RoutingRuleType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *RoutingRule) SetType(v RoutingRuleType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


