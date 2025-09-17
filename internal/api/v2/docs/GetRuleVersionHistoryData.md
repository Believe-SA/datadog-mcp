# GetRuleVersionHistoryData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**RuleVersionHistory**](RuleVersionHistory.md) |  | [optional] 
**Id** | Pointer to **string** | ID of the rule. | [optional] 
**Type** | Pointer to [**GetRuleVersionHistoryDataType**](GetRuleVersionHistoryDataType.md) |  | [optional] 

## Methods

### NewGetRuleVersionHistoryData

`func NewGetRuleVersionHistoryData() *GetRuleVersionHistoryData`

NewGetRuleVersionHistoryData instantiates a new GetRuleVersionHistoryData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGetRuleVersionHistoryDataWithDefaults

`func NewGetRuleVersionHistoryDataWithDefaults() *GetRuleVersionHistoryData`

NewGetRuleVersionHistoryDataWithDefaults instantiates a new GetRuleVersionHistoryData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *GetRuleVersionHistoryData) GetAttributes() RuleVersionHistory`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *GetRuleVersionHistoryData) GetAttributesOk() (*RuleVersionHistory, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *GetRuleVersionHistoryData) SetAttributes(v RuleVersionHistory)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *GetRuleVersionHistoryData) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *GetRuleVersionHistoryData) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *GetRuleVersionHistoryData) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *GetRuleVersionHistoryData) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *GetRuleVersionHistoryData) HasId() bool`

HasId returns a boolean if a field has been set.

### GetType

`func (o *GetRuleVersionHistoryData) GetType() GetRuleVersionHistoryDataType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *GetRuleVersionHistoryData) GetTypeOk() (*GetRuleVersionHistoryDataType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *GetRuleVersionHistoryData) SetType(v GetRuleVersionHistoryDataType)`

SetType sets Type field to given value.

### HasType

`func (o *GetRuleVersionHistoryData) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


