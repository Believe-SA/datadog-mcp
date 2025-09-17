# MicrosoftTeamsWorkflowsWebhookHandleResponseData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**MicrosoftTeamsWorkflowsWebhookResponseAttributes**](MicrosoftTeamsWorkflowsWebhookResponseAttributes.md) |  | [optional] 
**Id** | Pointer to **string** | The ID of the Workflows webhook handle. | [optional] 
**Type** | Pointer to [**MicrosoftTeamsWorkflowsWebhookHandleType**](MicrosoftTeamsWorkflowsWebhookHandleType.md) |  | [optional] [default to WORKFLOWS_WEBHOOK_HANDLE]

## Methods

### NewMicrosoftTeamsWorkflowsWebhookHandleResponseData

`func NewMicrosoftTeamsWorkflowsWebhookHandleResponseData() *MicrosoftTeamsWorkflowsWebhookHandleResponseData`

NewMicrosoftTeamsWorkflowsWebhookHandleResponseData instantiates a new MicrosoftTeamsWorkflowsWebhookHandleResponseData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMicrosoftTeamsWorkflowsWebhookHandleResponseDataWithDefaults

`func NewMicrosoftTeamsWorkflowsWebhookHandleResponseDataWithDefaults() *MicrosoftTeamsWorkflowsWebhookHandleResponseData`

NewMicrosoftTeamsWorkflowsWebhookHandleResponseDataWithDefaults instantiates a new MicrosoftTeamsWorkflowsWebhookHandleResponseData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *MicrosoftTeamsWorkflowsWebhookHandleResponseData) GetAttributes() MicrosoftTeamsWorkflowsWebhookResponseAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *MicrosoftTeamsWorkflowsWebhookHandleResponseData) GetAttributesOk() (*MicrosoftTeamsWorkflowsWebhookResponseAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *MicrosoftTeamsWorkflowsWebhookHandleResponseData) SetAttributes(v MicrosoftTeamsWorkflowsWebhookResponseAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *MicrosoftTeamsWorkflowsWebhookHandleResponseData) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *MicrosoftTeamsWorkflowsWebhookHandleResponseData) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *MicrosoftTeamsWorkflowsWebhookHandleResponseData) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *MicrosoftTeamsWorkflowsWebhookHandleResponseData) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *MicrosoftTeamsWorkflowsWebhookHandleResponseData) HasId() bool`

HasId returns a boolean if a field has been set.

### GetType

`func (o *MicrosoftTeamsWorkflowsWebhookHandleResponseData) GetType() MicrosoftTeamsWorkflowsWebhookHandleType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *MicrosoftTeamsWorkflowsWebhookHandleResponseData) GetTypeOk() (*MicrosoftTeamsWorkflowsWebhookHandleType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *MicrosoftTeamsWorkflowsWebhookHandleResponseData) SetType(v MicrosoftTeamsWorkflowsWebhookHandleType)`

SetType sets Type field to given value.

### HasType

`func (o *MicrosoftTeamsWorkflowsWebhookHandleResponseData) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


