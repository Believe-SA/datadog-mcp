# ApplicationSecurityWafCustomRuleData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**ApplicationSecurityWafCustomRuleAttributes**](ApplicationSecurityWafCustomRuleAttributes.md) |  | [optional] 
**Id** | Pointer to **string** | The ID of the custom rule. | [optional] [readonly] 
**Type** | Pointer to [**ApplicationSecurityWafCustomRuleType**](ApplicationSecurityWafCustomRuleType.md) |  | [optional] [default to CUSTOM_RULE]

## Methods

### NewApplicationSecurityWafCustomRuleData

`func NewApplicationSecurityWafCustomRuleData() *ApplicationSecurityWafCustomRuleData`

NewApplicationSecurityWafCustomRuleData instantiates a new ApplicationSecurityWafCustomRuleData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApplicationSecurityWafCustomRuleDataWithDefaults

`func NewApplicationSecurityWafCustomRuleDataWithDefaults() *ApplicationSecurityWafCustomRuleData`

NewApplicationSecurityWafCustomRuleDataWithDefaults instantiates a new ApplicationSecurityWafCustomRuleData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *ApplicationSecurityWafCustomRuleData) GetAttributes() ApplicationSecurityWafCustomRuleAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *ApplicationSecurityWafCustomRuleData) GetAttributesOk() (*ApplicationSecurityWafCustomRuleAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *ApplicationSecurityWafCustomRuleData) SetAttributes(v ApplicationSecurityWafCustomRuleAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *ApplicationSecurityWafCustomRuleData) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *ApplicationSecurityWafCustomRuleData) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ApplicationSecurityWafCustomRuleData) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ApplicationSecurityWafCustomRuleData) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *ApplicationSecurityWafCustomRuleData) HasId() bool`

HasId returns a boolean if a field has been set.

### GetType

`func (o *ApplicationSecurityWafCustomRuleData) GetType() ApplicationSecurityWafCustomRuleType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ApplicationSecurityWafCustomRuleData) GetTypeOk() (*ApplicationSecurityWafCustomRuleType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ApplicationSecurityWafCustomRuleData) SetType(v ApplicationSecurityWafCustomRuleType)`

SetType sets Type field to given value.

### HasType

`func (o *ApplicationSecurityWafCustomRuleData) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


