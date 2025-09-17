# WorkflowDataUpdateAttributes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CreatedAt** | Pointer to **time.Time** | When the workflow was created. | [optional] [readonly] 
**Description** | Pointer to **string** | Description of the workflow. | [optional] 
**Name** | Pointer to **string** | Name of the workflow. | [optional] 
**Published** | Pointer to **bool** | Set the workflow to published or unpublished. Workflows in an unpublished state will only be executable via manual runs. Automatic triggers such as Schedule will not execute the workflow until it is published. | [optional] 
**Spec** | Pointer to [**Spec**](Spec.md) |  | [optional] 
**Tags** | Pointer to **[]string** | Tags of the workflow. | [optional] 
**UpdatedAt** | Pointer to **time.Time** | When the workflow was last updated. | [optional] [readonly] 
**WebhookSecret** | Pointer to **string** | If a Webhook trigger is defined on this workflow, a webhookSecret is required and should be provided here. | [optional] 

## Methods

### NewWorkflowDataUpdateAttributes

`func NewWorkflowDataUpdateAttributes() *WorkflowDataUpdateAttributes`

NewWorkflowDataUpdateAttributes instantiates a new WorkflowDataUpdateAttributes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewWorkflowDataUpdateAttributesWithDefaults

`func NewWorkflowDataUpdateAttributesWithDefaults() *WorkflowDataUpdateAttributes`

NewWorkflowDataUpdateAttributesWithDefaults instantiates a new WorkflowDataUpdateAttributes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCreatedAt

`func (o *WorkflowDataUpdateAttributes) GetCreatedAt() time.Time`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *WorkflowDataUpdateAttributes) GetCreatedAtOk() (*time.Time, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *WorkflowDataUpdateAttributes) SetCreatedAt(v time.Time)`

SetCreatedAt sets CreatedAt field to given value.

### HasCreatedAt

`func (o *WorkflowDataUpdateAttributes) HasCreatedAt() bool`

HasCreatedAt returns a boolean if a field has been set.

### GetDescription

`func (o *WorkflowDataUpdateAttributes) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *WorkflowDataUpdateAttributes) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *WorkflowDataUpdateAttributes) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *WorkflowDataUpdateAttributes) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetName

`func (o *WorkflowDataUpdateAttributes) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *WorkflowDataUpdateAttributes) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *WorkflowDataUpdateAttributes) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *WorkflowDataUpdateAttributes) HasName() bool`

HasName returns a boolean if a field has been set.

### GetPublished

`func (o *WorkflowDataUpdateAttributes) GetPublished() bool`

GetPublished returns the Published field if non-nil, zero value otherwise.

### GetPublishedOk

`func (o *WorkflowDataUpdateAttributes) GetPublishedOk() (*bool, bool)`

GetPublishedOk returns a tuple with the Published field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPublished

`func (o *WorkflowDataUpdateAttributes) SetPublished(v bool)`

SetPublished sets Published field to given value.

### HasPublished

`func (o *WorkflowDataUpdateAttributes) HasPublished() bool`

HasPublished returns a boolean if a field has been set.

### GetSpec

`func (o *WorkflowDataUpdateAttributes) GetSpec() Spec`

GetSpec returns the Spec field if non-nil, zero value otherwise.

### GetSpecOk

`func (o *WorkflowDataUpdateAttributes) GetSpecOk() (*Spec, bool)`

GetSpecOk returns a tuple with the Spec field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSpec

`func (o *WorkflowDataUpdateAttributes) SetSpec(v Spec)`

SetSpec sets Spec field to given value.

### HasSpec

`func (o *WorkflowDataUpdateAttributes) HasSpec() bool`

HasSpec returns a boolean if a field has been set.

### GetTags

`func (o *WorkflowDataUpdateAttributes) GetTags() []string`

GetTags returns the Tags field if non-nil, zero value otherwise.

### GetTagsOk

`func (o *WorkflowDataUpdateAttributes) GetTagsOk() (*[]string, bool)`

GetTagsOk returns a tuple with the Tags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTags

`func (o *WorkflowDataUpdateAttributes) SetTags(v []string)`

SetTags sets Tags field to given value.

### HasTags

`func (o *WorkflowDataUpdateAttributes) HasTags() bool`

HasTags returns a boolean if a field has been set.

### GetUpdatedAt

`func (o *WorkflowDataUpdateAttributes) GetUpdatedAt() time.Time`

GetUpdatedAt returns the UpdatedAt field if non-nil, zero value otherwise.

### GetUpdatedAtOk

`func (o *WorkflowDataUpdateAttributes) GetUpdatedAtOk() (*time.Time, bool)`

GetUpdatedAtOk returns a tuple with the UpdatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedAt

`func (o *WorkflowDataUpdateAttributes) SetUpdatedAt(v time.Time)`

SetUpdatedAt sets UpdatedAt field to given value.

### HasUpdatedAt

`func (o *WorkflowDataUpdateAttributes) HasUpdatedAt() bool`

HasUpdatedAt returns a boolean if a field has been set.

### GetWebhookSecret

`func (o *WorkflowDataUpdateAttributes) GetWebhookSecret() string`

GetWebhookSecret returns the WebhookSecret field if non-nil, zero value otherwise.

### GetWebhookSecretOk

`func (o *WorkflowDataUpdateAttributes) GetWebhookSecretOk() (*string, bool)`

GetWebhookSecretOk returns a tuple with the WebhookSecret field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWebhookSecret

`func (o *WorkflowDataUpdateAttributes) SetWebhookSecret(v string)`

SetWebhookSecret sets WebhookSecret field to given value.

### HasWebhookSecret

`func (o *WorkflowDataUpdateAttributes) HasWebhookSecret() bool`

HasWebhookSecret returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


