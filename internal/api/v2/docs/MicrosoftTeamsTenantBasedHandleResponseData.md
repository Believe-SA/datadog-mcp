# MicrosoftTeamsTenantBasedHandleResponseData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**MicrosoftTeamsTenantBasedHandleAttributes**](MicrosoftTeamsTenantBasedHandleAttributes.md) |  | [optional] 
**Id** | Pointer to **string** | The ID of the tenant-based handle. | [optional] 
**Type** | Pointer to [**MicrosoftTeamsTenantBasedHandleType**](MicrosoftTeamsTenantBasedHandleType.md) |  | [optional] [default to TENANT_BASED_HANDLE]

## Methods

### NewMicrosoftTeamsTenantBasedHandleResponseData

`func NewMicrosoftTeamsTenantBasedHandleResponseData() *MicrosoftTeamsTenantBasedHandleResponseData`

NewMicrosoftTeamsTenantBasedHandleResponseData instantiates a new MicrosoftTeamsTenantBasedHandleResponseData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMicrosoftTeamsTenantBasedHandleResponseDataWithDefaults

`func NewMicrosoftTeamsTenantBasedHandleResponseDataWithDefaults() *MicrosoftTeamsTenantBasedHandleResponseData`

NewMicrosoftTeamsTenantBasedHandleResponseDataWithDefaults instantiates a new MicrosoftTeamsTenantBasedHandleResponseData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *MicrosoftTeamsTenantBasedHandleResponseData) GetAttributes() MicrosoftTeamsTenantBasedHandleAttributes`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *MicrosoftTeamsTenantBasedHandleResponseData) GetAttributesOk() (*MicrosoftTeamsTenantBasedHandleAttributes, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *MicrosoftTeamsTenantBasedHandleResponseData) SetAttributes(v MicrosoftTeamsTenantBasedHandleAttributes)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *MicrosoftTeamsTenantBasedHandleResponseData) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### GetId

`func (o *MicrosoftTeamsTenantBasedHandleResponseData) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *MicrosoftTeamsTenantBasedHandleResponseData) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *MicrosoftTeamsTenantBasedHandleResponseData) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *MicrosoftTeamsTenantBasedHandleResponseData) HasId() bool`

HasId returns a boolean if a field has been set.

### GetType

`func (o *MicrosoftTeamsTenantBasedHandleResponseData) GetType() MicrosoftTeamsTenantBasedHandleType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *MicrosoftTeamsTenantBasedHandleResponseData) GetTypeOk() (*MicrosoftTeamsTenantBasedHandleType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *MicrosoftTeamsTenantBasedHandleResponseData) SetType(v MicrosoftTeamsTenantBasedHandleType)`

SetType sets Type field to given value.

### HasType

`func (o *MicrosoftTeamsTenantBasedHandleResponseData) HasType() bool`

HasType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


