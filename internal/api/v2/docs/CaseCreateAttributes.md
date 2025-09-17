# CaseCreateAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Description** | Pointer to **string** | Description | [optional] 
**Priority** | Pointer to [**CasePriority**](CasePriority.md) |  | [optional] [default to NOT_DEFINED]
**Title** | **string** | Title | 
**Type** | [**CaseType**](CaseType.md) |  | 

## Methods

### NewCaseCreateAttributes

`func NewCaseCreateAttributes(title string, type_ CaseType, ) *CaseCreateAttributes`

NewCaseCreateAttributes instantiates a new CaseCreateAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCaseCreateAttributesWithDefaults

`func NewCaseCreateAttributesWithDefaults() *CaseCreateAttributes`

NewCaseCreateAttributesWithDefaults instantiates a new CaseCreateAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDescription

`func (o *CaseCreateAttributes) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *CaseCreateAttributes) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *CaseCreateAttributes) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *CaseCreateAttributes) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetPriority

`func (o *CaseCreateAttributes) GetPriority() CasePriority`

GetPriority returns the Priority field if non-nil, zero value otherwise.

### GetPriorityOk

`func (o *CaseCreateAttributes) GetPriorityOk() (*CasePriority, bool)`

GetPriorityOk returns a tuple with the Priority field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPriority

`func (o *CaseCreateAttributes) SetPriority(v CasePriority)`

SetPriority sets Priority field to given value.

### HasPriority

`func (o *CaseCreateAttributes) HasPriority() bool`

HasPriority returns a boolean if a field has been set.

### GetTitle

`func (o *CaseCreateAttributes) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *CaseCreateAttributes) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *CaseCreateAttributes) SetTitle(v string)`

SetTitle sets Title field to given value.


### GetType

`func (o *CaseCreateAttributes) GetType() CaseType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *CaseCreateAttributes) GetTypeOk() (*CaseType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *CaseCreateAttributes) SetType(v CaseType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


