# PatchNotificationRuleParametersData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | [**PatchNotificationRuleParametersDataAttributes**](PatchNotificationRuleParametersDataAttributes.md) |  | 
**Id** | **string** | The ID of a notification rule. | 
**Type** | [**NotificationRulesType**](NotificationRulesType.md) |  | 

## Methods

### NewPatchNotificationRuleParametersData

`func NewPatchNotificationRuleParametersData(attributes PatchNotificationRuleParametersDataAttributes, id string, type_ NotificationRulesType, ) *PatchNotificationRuleParametersData`

NewPatchNotificationRuleParametersData instantiates a new PatchNotificationRuleParametersData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPatchNotificationRuleParametersDataWithDefaults

`func NewPatchNotificationRuleParametersDataWithDefaults() *PatchNotificationRuleParametersData`

NewPatchNotificationRuleParametersDataWithDefaults instantiates a new PatchNotificationRuleParametersData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *PatchNotificationRuleParametersData) GetAttributes() PatchNotificationRuleParametersDataAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *PatchNotificationRuleParametersData) GetAttributesOk() (*PatchNotificationRuleParametersDataAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *PatchNotificationRuleParametersData) SetAttributes(v PatchNotificationRuleParametersDataAttributes)`

SetAttributes sets Attributes field to given value.


### GetId

`func (o *PatchNotificationRuleParametersData) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *PatchNotificationRuleParametersData) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *PatchNotificationRuleParametersData) SetId(v string)`

SetId sets Id field to given value.


### GetType

`func (o *PatchNotificationRuleParametersData) GetType() NotificationRulesType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *PatchNotificationRuleParametersData) GetTypeOk() (*NotificationRulesType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *PatchNotificationRuleParametersData) SetType(v NotificationRulesType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


