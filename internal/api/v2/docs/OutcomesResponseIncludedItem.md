# OutcomesResponseIncludedItem

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**OutcomesResponseIncludedRuleAttributes**](OutcomesResponseIncludedRuleAttributes.md) |  | [optional] 
**Id** | Pointer to **string** | The unique ID for a scorecard rule. | [optional] 
**Type** | Pointer to [**RuleType**](RuleType.md) |  | [optional] [default to RULE]

## Methods

### NewOutcomesResponseIncludedItem

`func NewOutcomesResponseIncludedItem() *OutcomesResponseIncludedItem`

NewOutcomesResponseIncludedItem instantiates a new OutcomesResponseIncludedItem object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOutcomesResponseIncludedItemWithDefaults

`func NewOutcomesResponseIncludedItemWithDefaults() *OutcomesResponseIncludedItem`

NewOutcomesResponseIncludedItemWithDefaults instantiates a new OutcomesResponseIncludedItem object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *OutcomesResponseIncludedItem) GetAttributes() OutcomesResponseIncludedRuleAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *OutcomesResponseIncludedItem) GetAttributesOk() (*OutcomesResponseIncludedRuleAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *OutcomesResponseIncludedItem) SetAttributes(v OutcomesResponseIncludedRuleAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *OutcomesResponseIncludedItem) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *OutcomesResponseIncludedItem) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *OutcomesResponseIncludedItem) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *OutcomesResponseIncludedItem) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *OutcomesResponseIncludedItem) HasId() bool`

HasId returns a boolean if a field has been set.

### GetType

`func (o *OutcomesResponseIncludedItem) GetType() RuleType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *OutcomesResponseIncludedItem) GetTypeOk() (*RuleType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *OutcomesResponseIncludedItem) SetType(v RuleType)`

SetType sets Type field to given value.

### HasType

`func (o *OutcomesResponseIncludedItem) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


