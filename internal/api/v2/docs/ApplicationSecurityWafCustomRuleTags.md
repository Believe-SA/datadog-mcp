# ApplicationSecurityWafCustomRuleTags

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Category** | [**ApplicationSecurityWafCustomRuleTagsCategory**](ApplicationSecurityWafCustomRuleTagsCategory.md) |  | 
**Type** | **string** | The type of the WAF rule, associated with the category will form the security activity. | 

## Methods

### NewApplicationSecurityWafCustomRuleTags

`func NewApplicationSecurityWafCustomRuleTags(category ApplicationSecurityWafCustomRuleTagsCategory, type_ string, ) *ApplicationSecurityWafCustomRuleTags`

NewApplicationSecurityWafCustomRuleTags instantiates a new ApplicationSecurityWafCustomRuleTags object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApplicationSecurityWafCustomRuleTagsWithDefaults

`func NewApplicationSecurityWafCustomRuleTagsWithDefaults() *ApplicationSecurityWafCustomRuleTags`

NewApplicationSecurityWafCustomRuleTagsWithDefaults instantiates a new ApplicationSecurityWafCustomRuleTags object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCategory

`func (o *ApplicationSecurityWafCustomRuleTags) GetCategory() ApplicationSecurityWafCustomRuleTagsCategory`

GetCategory returns the Category field if non-nil, zero value otherwise.

### GetCategoryOk

`func (o *ApplicationSecurityWafCustomRuleTags) GetCategoryOk() (*ApplicationSecurityWafCustomRuleTagsCategory, bool)`

GetCategoryOk returns a tuple with the Category field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCategory

`func (o *ApplicationSecurityWafCustomRuleTags) SetCategory(v ApplicationSecurityWafCustomRuleTagsCategory)`

SetCategory sets Category field to given value.


### GetType

`func (o *ApplicationSecurityWafCustomRuleTags) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ApplicationSecurityWafCustomRuleTags) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ApplicationSecurityWafCustomRuleTags) SetType(v string)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


