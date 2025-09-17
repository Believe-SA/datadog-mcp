# CreatePageRequestDataAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Description** | Pointer to **string** | A short summary of the issue or context. | [optional] 
**Tags** | Pointer to **[]string** | Tags to help categorize or filter the page. | [optional] 
**Target** | [**CreatePageRequestDataAttributesTarget**](CreatePageRequestDataAttributesTarget.md) |  | 
**Title** | **string** | The title of the page. | 
**Urgency** | [**PageUrgency**](PageUrgency.md) |  | [default to HIGH]

## Methods

### NewCreatePageRequestDataAttributes

`func NewCreatePageRequestDataAttributes(target CreatePageRequestDataAttributesTarget, title string, urgency PageUrgency, ) *CreatePageRequestDataAttributes`

NewCreatePageRequestDataAttributes instantiates a new CreatePageRequestDataAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCreatePageRequestDataAttributesWithDefaults

`func NewCreatePageRequestDataAttributesWithDefaults() *CreatePageRequestDataAttributes`

NewCreatePageRequestDataAttributesWithDefaults instantiates a new CreatePageRequestDataAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDescription

`func (o *CreatePageRequestDataAttributes) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *CreatePageRequestDataAttributes) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *CreatePageRequestDataAttributes) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *CreatePageRequestDataAttributes) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetTags

`func (o *CreatePageRequestDataAttributes) GetTags() []string`

GetTags returns the Tags field if non-nil, zero value otherwise.

### GetTagsOk

`func (o *CreatePageRequestDataAttributes) GetTagsOk() (*[]string, bool)`

GetTagsOk returns a tuple with the Tags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTags

`func (o *CreatePageRequestDataAttributes) SetTags(v []string)`

SetTags sets Tags field to given value.

### HasTags

`func (o *CreatePageRequestDataAttributes) HasTags() bool`

HasTags returns a boolean if a field has been set.

### GetTarget

`func (o *CreatePageRequestDataAttributes) GetTarget() CreatePageRequestDataAttributesTarget`

GetTarget returns the Target field if non-nil, zero value otherwise.

### GetTargetOk

`func (o *CreatePageRequestDataAttributes) GetTargetOk() (*CreatePageRequestDataAttributesTarget, bool)`

GetTargetOk returns a tuple with the Target field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTarget

`func (o *CreatePageRequestDataAttributes) SetTarget(v CreatePageRequestDataAttributesTarget)`

SetTarget sets Target field to given value.


### GetTitle

`func (o *CreatePageRequestDataAttributes) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *CreatePageRequestDataAttributes) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *CreatePageRequestDataAttributes) SetTitle(v string)`

SetTitle sets Title field to given value.


### GetUrgency

`func (o *CreatePageRequestDataAttributes) GetUrgency() PageUrgency`

GetUrgency returns the Urgency field if non-nil, zero value otherwise.

### GetUrgencyOk

`func (o *CreatePageRequestDataAttributes) GetUrgencyOk() (*PageUrgency, bool)`

GetUrgencyOk returns a tuple with the Urgency field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrgency

`func (o *CreatePageRequestDataAttributes) SetUrgency(v PageUrgency)`

SetUrgency sets Urgency field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


