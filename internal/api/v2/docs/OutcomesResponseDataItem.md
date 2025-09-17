# OutcomesResponseDataItem

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**OutcomesBatchResponseAttributes**](OutcomesBatchResponseAttributes.md) |  | [optional] 
**Id** | Pointer to **string** | The unique ID for a rule outcome. | [optional] 
**Relationships** | Pointer to [**RuleOutcomeRelationships**](RuleOutcomeRelationships.md) |  | [optional] 
**Type** | Pointer to [**OutcomeType**](OutcomeType.md) |  | [optional] [default to OUTCOME]

## Methods

### NewOutcomesResponseDataItem

`func NewOutcomesResponseDataItem() *OutcomesResponseDataItem`

NewOutcomesResponseDataItem instantiates a new OutcomesResponseDataItem object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOutcomesResponseDataItemWithDefaults

`func NewOutcomesResponseDataItemWithDefaults() *OutcomesResponseDataItem`

NewOutcomesResponseDataItemWithDefaults instantiates a new OutcomesResponseDataItem object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *OutcomesResponseDataItem) GetAttributes() OutcomesBatchResponseAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *OutcomesResponseDataItem) GetAttributesOk() (*OutcomesBatchResponseAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *OutcomesResponseDataItem) SetAttributes(v OutcomesBatchResponseAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *OutcomesResponseDataItem) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *OutcomesResponseDataItem) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *OutcomesResponseDataItem) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *OutcomesResponseDataItem) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *OutcomesResponseDataItem) HasId() bool`

HasId returns a boolean if a field has been set.

### GetRelationships

`func (o *OutcomesResponseDataItem) GetRelationships() RuleOutcomeRelationships`

GetRelationships returns the Relationships field if non-nil, zero value otherwise.

### GetRelationshipsOk

`func (o *OutcomesResponseDataItem) GetRelationshipsOk() (*RuleOutcomeRelationships, bool)`

GetRelationshipsOk returns a tuple with the Relationships field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRelationships

`func (o *OutcomesResponseDataItem) SetRelationships(v RuleOutcomeRelationships)`

SetRelationships sets Relationships field to given value.

### HasRelationships

`func (o *OutcomesResponseDataItem) HasRelationships() bool`

HasRelationships returns a boolean if a field has been set.

### GetType

`func (o *OutcomesResponseDataItem) GetType() OutcomeType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *OutcomesResponseDataItem) GetTypeOk() (*OutcomeType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *OutcomesResponseDataItem) SetType(v OutcomeType)`

SetType sets Type field to given value.

### HasType

`func (o *OutcomesResponseDataItem) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


